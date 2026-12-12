package stats

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
)

// The outer page is keyed by the finalized usage event: `usage_request_events`
// holds exactly one row per ingress, so a page is a keyset walk along
// (profile_id, created_at) that reads only the rows it returns. Deriving the
// same order from `request_logs` instead means grouping the whole window by
// ingress and re-deriving MIN(created_at) on every page, which costs the same
// on page 500 as on page 1 and grows with the retention window rather than
// with the page.
//
// Chains without a usage event are still retained history and must stay
// visible (Requests SPEC §6.5). They are resolved by a second statement
// bounded by the time span this page actually covers, then merged into the
// ordered page. That keeps the anti-join proportional to one page instead of
// to the window.

// selectChainIngressSet resolves one ordered outer page of ingresses. With
// finalized cohort selectors the authoritative finalized usage events are the
// whole ingress set (Requests SPEC §6.4): a chain with no usage event cannot
// satisfy a finalized selector, so no merge is needed. In ordinary mode the
// page is the merge of the finalized walk and the retained-only chains.
func selectChainIngressSet(ctx context.Context, exec queryExecutor, params ChainQueryParams, cursor chainCursorPayload, hasCursor bool, sortOrder string) ([]chainIngressRef, error) {
	pageSize := params.ChainLimit + 1
	finalized, err := selectFinalizedChainIngressPage(ctx, exec, params, cursor, hasCursor, sortOrder, pageSize)
	if err != nil {
		return nil, err
	}
	if usesFinalizedChainCohort(params) {
		return finalized, nil
	}
	// An exact ingress selector resolves to at most one chain. Once the
	// finalized walk has it, there is nothing for the retained-only lookup to
	// add, and that lookup carries no window to prune on.
	if len(finalized) > 0 && params.IngressRequestID != nil && strings.TrimSpace(*params.IngressRequestID) != "" {
		return finalized, nil
	}
	var cursorAt time.Time
	if hasCursor {
		parsed, parseErr := time.Parse(time.RFC3339Nano, cursor.OrderAt)
		if parseErr != nil {
			return nil, fmt.Errorf("parse chain cursor timestamp: %w", parseErr)
		}
		cursorAt = parsed.UTC()
	}
	spanFrom, spanTo := orphanChainSpan(params, cursorAt, hasCursor, sortOrder, finalized, pageSize)
	orphans, err := selectOrphanChainIngressPage(ctx, exec, params, cursor, hasCursor, sortOrder, pageSize, spanFrom, spanTo)
	if err != nil {
		return nil, err
	}
	if len(orphans) == 0 {
		return finalized, nil
	}
	return mergeChainIngressPages(finalized, orphans, sortOrder, pageSize), nil
}

// selectFinalizedChainIngressPage walks the finalized usage events in page
// order. The retained-rows EXISTS keeps a usage event out of the page once its
// request logs have been purged: the chain view only shows retained history.
func selectFinalizedChainIngressPage(ctx context.Context, exec queryExecutor, params ChainQueryParams, cursor chainCursorPayload, hasCursor bool, sortOrder string, pageSize int) ([]chainIngressRef, error) {
	query := `SELECT ingress_request_id, id, created_at FROM usage_request_events ue
		WHERE profile_id = $1`
	queryArgs := []any{params.ProfileID}
	appendArg := func(value any) int {
		queryArgs = append(queryArgs, value)
		return len(queryArgs)
	}
	if params.IngressRequestID != nil && strings.TrimSpace(*params.IngressRequestID) != "" {
		query = fmt.Sprintf("%s AND ingress_request_id = $%d", query, appendArg(strings.TrimSpace(*params.IngressRequestID)))
	}
	if params.Q != nil && strings.TrimSpace(*params.Q) != "" {
		query = fmt.Sprintf("%s AND ingress_request_id ILIKE $%d", query, appendArg("%"+strings.TrimSpace(*params.Q)+"%"))
	}
	query = appendRetainedKeyFilter(query, &queryArgs, params, "ue")
	if selectors := finalizedChainClauses(&queryArgs, params); len(selectors) > 0 {
		query += " AND " + strings.Join(selectors, " AND ")
	}
	if hasChainRowFilter(params) {
		query = appendChainRowCohortExists(query, &queryArgs, params, "ue")
	} else if !usesFinalizedChainCohort(params) {
		// The usage window may reach earlier than retained request evidence.
		// Keep the same request-side membership as totals and CSV.
		query = appendChainWindowCohortExists(query, &queryArgs, params, "ue")
	} else {
		from, to := chainRetainedRowBounds(params)
		window := chainRowBoundFragments(&queryArgs, from, to, "retained_rows")[0]
		query += ` AND EXISTS (SELECT 1 FROM request_logs retained_rows
			WHERE retained_rows.profile_id = ue.profile_id
			AND retained_rows.ingress_request_id = ue.ingress_request_id` + window + `)`
	}
	if hasCursor {
		queryArgs = append(queryArgs, cursor.OrderAt, cursor.IngressID)
		query += fmt.Sprintf(" AND (created_at, ingress_request_id) %s ($%d, $%d)",
			chainKeysetOperator(sortOrder), len(queryArgs)-1, len(queryArgs))
	}
	query += fmt.Sprintf(" ORDER BY created_at %s, ingress_request_id %s LIMIT $%d",
		strings.ToUpper(sortOrder), strings.ToUpper(sortOrder), appendArg(pageSize))

	rows, err := exec.Query(ctx, query, queryArgs...)
	if err != nil {
		return nil, fmt.Errorf("query chain ingress set for profile %d: %w", params.ProfileID, err)
	}
	defer rows.Close()
	ingresses := make([]chainIngressRef, 0, pageSize)
	for rows.Next() {
		var ref chainIngressRef
		if err := rows.Scan(&ref.IngressRequestID, &ref.UsageEventID, &ref.OrderAt); err != nil {
			return nil, fmt.Errorf("scan chain ingress set: %w", err)
		}
		ref.OrderAt = ref.OrderAt.UTC()
		ingresses = append(ingresses, ref)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate chain ingress set: %w", err)
	}
	return ingresses, nil
}

// orphanChainSpan is the created_at range the retained-only lookup has to
// cover for this page: from the cursor (or the window edge) down to the last
// finalized row the page walked. A short page means the finalized walk reached
// the end of the window, so the span runs to the window edge instead.
// Inclusive timestamps need one PostgreSQL microsecond before becoming an
// exclusive upper bound; pgx truncates sub-microsecond increments.
func orphanChainSpan(params ChainQueryParams, cursorAt time.Time, hasCursor bool, sortOrder string, finalized []chainIngressRef, pageSize int) (*time.Time, *time.Time) {
	from, to := params.FromTime, params.ToTime
	pageComplete := len(finalized) == pageSize
	var edge *time.Time
	if pageComplete {
		last := finalized[len(finalized)-1].OrderAt
		edge = &last
	}
	if sortOrder == "desc" {
		if hasCursor {
			upper := cursorAt.Add(time.Microsecond)
			to = &upper
		}
		if edge != nil {
			from = edge
		}
		return from, to
	}
	if hasCursor {
		lower := cursorAt
		from = &lower
	}
	if edge != nil {
		upper := edge.Add(time.Microsecond)
		to = &upper
	}
	return from, to
}

// selectOrphanChainIngressPage resolves the chains that have retained rows but
// no usage event. Candidates come from the page's own time span; their order
// key is then re-derived over the whole cohort window so a chain that straddles
// a page boundary sorts identically on both pages and the keyset excludes it
// exactly once.
func selectOrphanChainIngressPage(ctx context.Context, exec queryExecutor, params ChainQueryParams, cursor chainCursorPayload, hasCursor bool, sortOrder string, pageSize int, spanFrom, spanTo *time.Time) ([]chainIngressRef, error) {
	queryArgs := []any{params.ProfileID}
	appendArg := func(value any) int {
		queryArgs = append(queryArgs, value)
		return len(queryArgs)
	}
	candidates := `SELECT DISTINCT rl.ingress_request_id
			FROM request_logs rl
			WHERE rl.profile_id = $1 AND rl.ingress_request_id IS NOT NULL`
	candidates += chainRowBoundFragments(&queryArgs, visibleWindowStart(spanFrom, params.requestFloor), spanTo, "rl")[0]
	if params.IngressRequestID != nil && strings.TrimSpace(*params.IngressRequestID) != "" {
		candidates = fmt.Sprintf("%s AND rl.ingress_request_id = $%d", candidates, appendArg(strings.TrimSpace(*params.IngressRequestID)))
	}
	if params.Q != nil && strings.TrimSpace(*params.Q) != "" {
		candidates = fmt.Sprintf("%s AND rl.ingress_request_id ILIKE $%d", candidates, appendArg("%"+strings.TrimSpace(*params.Q)+"%"))
	}
	candidates = appendRetainedKeyFilter(candidates, &queryArgs, params, "rl")
	if hasChainRowFilter(params) {
		candidates = appendChainRowCohortExists(candidates, &queryArgs, params, "rl")
	}

	windowClause := chainRowBoundFragments(&queryArgs, visibleWindowStart(params.FromTime, params.requestFloor), params.ToTime, "chain_rows")[0]
	// Only retention removes the usage event's authority. A completion
	// outside the requested time range must still exclude an orphan.
	usageClause := chainRowBoundFragments(&queryArgs, params.usageFloor, nil, "ue")[0]
	query := `SELECT candidates.ingress_request_id, MIN(chain_rows.created_at) AS order_at
		FROM (` + candidates + `) AS candidates
		JOIN request_logs chain_rows
			ON chain_rows.profile_id = $1
			AND chain_rows.ingress_request_id = candidates.ingress_request_id` + windowClause + `
		WHERE NOT EXISTS (SELECT 1 FROM usage_request_events ue
			WHERE ue.profile_id = $1 AND ue.ingress_request_id = candidates.ingress_request_id` + usageClause + `)
		GROUP BY candidates.ingress_request_id`
	if hasCursor {
		queryArgs = append(queryArgs, cursor.OrderAt, cursor.IngressID)
		query += fmt.Sprintf(" HAVING (MIN(chain_rows.created_at), candidates.ingress_request_id) %s ($%d, $%d)",
			chainKeysetOperator(sortOrder), len(queryArgs)-1, len(queryArgs))
	}
	query += fmt.Sprintf(" ORDER BY order_at %s, candidates.ingress_request_id %s LIMIT $%d",
		strings.ToUpper(sortOrder), strings.ToUpper(sortOrder), appendArg(pageSize))

	rows, err := exec.Query(ctx, query, queryArgs...)
	if err != nil {
		return nil, fmt.Errorf("query retained-only chain ingress set for profile %d: %w", params.ProfileID, err)
	}
	defer rows.Close()
	ingresses := make([]chainIngressRef, 0)
	for rows.Next() {
		var ref chainIngressRef
		if err := rows.Scan(&ref.IngressRequestID, &ref.OrderAt); err != nil {
			return nil, fmt.Errorf("scan retained-only chain ingress set: %w", err)
		}
		ref.OrderAt = ref.OrderAt.UTC()
		ingresses = append(ingresses, ref)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate retained-only chain ingress set: %w", err)
	}
	return ingresses, nil
}

// mergeChainIngressPages merges two already-ordered pages into one page of at
// most pageSize refs. Both sources carry the same (order_at, ingress) key, so
// the merged page and its cursor stay on the single outer order.
func mergeChainIngressPages(finalized, orphans []chainIngressRef, sortOrder string, pageSize int) []chainIngressRef {
	merged := make([]chainIngressRef, 0, len(finalized)+len(orphans))
	merged = append(merged, finalized...)
	merged = append(merged, orphans...)
	descending := sortOrder == "desc"
	sort.SliceStable(merged, func(left, right int) bool {
		if !merged[left].OrderAt.Equal(merged[right].OrderAt) {
			if descending {
				return merged[left].OrderAt.After(merged[right].OrderAt)
			}
			return merged[left].OrderAt.Before(merged[right].OrderAt)
		}
		if descending {
			return merged[left].IngressRequestID > merged[right].IngressRequestID
		}
		return merged[left].IngressRequestID < merged[right].IngressRequestID
	})
	if len(merged) > pageSize {
		merged = merged[:pageSize]
	}
	return merged
}

func chainKeysetOperator(sortOrder string) string {
	if sortOrder == "desc" {
		return "<"
	}
	return ">"
}

package stats

import (
	"fmt"
	"strings"
)

func buildChainCohortWhere(params ChainQueryParams, outerAlias string) (string, []any) {
	clauses := []string{
		outerAlias + ".profile_id = $1",
		outerAlias + ".ingress_request_id IS NOT NULL",
	}
	args := []any{params.ProfileID}
	// The scanned relation carries the window itself so the totals read only
	// the partitions the window covers. Every cohort branch below expresses
	// the window again through an EXISTS, which selects the chains; this
	// bound decides which of their rows are in reach. See chainWindowSlack.
	cohortFrom, cohortTo := chainRetainedRowBounds(params)
	clauses = append(clauses, chainRowBoundClauses(&args, outerAlias, cohortFrom, cohortTo)...)
	if params.IngressRequestID != nil && strings.TrimSpace(*params.IngressRequestID) != "" {
		args = append(args, strings.TrimSpace(*params.IngressRequestID))
		clauses = append(clauses, fmt.Sprintf("%s.ingress_request_id = $%d", outerAlias, len(args)))
	}
	if params.Q != nil && strings.TrimSpace(*params.Q) != "" {
		args = append(args, "%"+strings.TrimSpace(*params.Q)+"%")
		clauses = append(clauses, fmt.Sprintf("%s.ingress_request_id ILIKE $%d", outerAlias, len(args)))
	}
	query := appendRetainedKeyFilter(strings.Join(clauses, " AND "), &args, params, outerAlias)
	if hasChainRowFilter(params) {
		query = appendChainRowCohortExists(query, &args, params, outerAlias)
	} else if !usesFinalizedChainCohort(params) {
		query = appendChainWindowCohortExists(query, &args, params, outerAlias)
	}
	if usesFinalizedChainCohort(params) {
		query = appendChainFinalizedCohortExists(query, &args, params, outerAlias)
	}
	return query, args
}

// Never infer a chain's key from a sibling already outside request retention.
func appendRetainedKeyFilter(query string, args *[]any, params ChainQueryParams, outerAlias string) string {
	if params.ProxyAPIKeyID == nil || usesFinalizedChainCohort(params) {
		return query
	}
	*args = append(*args, *params.ProxyAPIKeyID)
	key := len(*args)
	floor := chainRowBoundFragments(args, params.requestFloor, nil, "key_rows")[0]
	return query + fmt.Sprintf(" AND EXISTS (SELECT 1 FROM request_logs key_rows WHERE key_rows.profile_id = %s.profile_id AND key_rows.ingress_request_id = %s.ingress_request_id AND key_rows.proxy_api_key_id_snapshot = $%d%s)", outerAlias, outerAlias, key, floor)
}

func hasChainRowFilter(params ChainQueryParams) bool {
	return params.ModelID != nil || params.ResolvedTargetModelID != nil || params.EndpointID != nil ||
		params.TerminalTargetID != nil || params.StatusFamily != nil || params.StatusCode != nil ||
		params.ErrorText != nil || len(params.StreamOutcomes) > 0 || len(params.StreamErrorKinds) > 0 ||
		len(params.UpstreamStatusCodes) > 0 || len(params.GatewayStatusCodes) > 0 ||
		len(params.LegacyStatusCodes) > 0 || params.RowResult != nil || params.ClientRulePattern != nil || params.PricingCardRole != nil || params.PricingSelectionState != nil
}

// appendChainRowCohortExists adds the Requests row-filter grammar as an
// ingress-level EXISTS. The outer query still returns the full retained chain
// for a matching ingress; this predicate only decides which ingresses enter
// the page and totals.
func appendChainRowCohortExists(query string, args *[]any, params ChainQueryParams, outerAlias string) string {
	clauses := []string{
		"match_rows.profile_id = " + outerAlias + ".profile_id",
		"match_rows.ingress_request_id = " + outerAlias + ".ingress_request_id",
	}
	clauses = append(clauses, buildChainRowMatchClauses(args, params, "match_rows")...)
	return query + " AND EXISTS (SELECT 1 FROM request_logs match_rows WHERE " + strings.Join(clauses, " AND ") + ")"
}

func appendChainWindowCohortExists(query string, args *[]any, params ChainQueryParams, outerAlias string) string {
	clauses := []string{
		"window_rows.profile_id = " + outerAlias + ".profile_id",
		"window_rows.ingress_request_id = " + outerAlias + ".ingress_request_id",
	}
	if from := visibleWindowStart(params.FromTime, params.requestFloor); from != nil {
		*args = append(*args, from.UTC())
		clauses = append(clauses, fmt.Sprintf("window_rows.created_at >= $%d", len(*args)))
	}
	if params.ToTime != nil {
		*args = append(*args, params.ToTime.UTC())
		clauses = append(clauses, fmt.Sprintf("window_rows.created_at < $%d", len(*args)))
	}
	return query + " AND EXISTS (SELECT 1 FROM request_logs window_rows WHERE " + strings.Join(clauses, " AND ") + ")"
}

func buildChainRowMatchClauses(args *[]any, params ChainQueryParams, alias string) []string {
	clauses := make([]string, 0)
	add := func(value any, clause string) {
		*args = append(*args, value)
		clauses = append(clauses, fmt.Sprintf(clause, len(*args)))
	}
	if from := visibleWindowStart(params.FromTime, params.requestFloor); from != nil {
		add(from.UTC(), alias+".created_at >= $%d")
	}
	if params.ToTime != nil {
		add(params.ToTime.UTC(), alias+".created_at < $%d")
	}
	if params.ModelID != nil && strings.TrimSpace(*params.ModelID) != "" {
		add(strings.TrimSpace(*params.ModelID), alias+".model_id = $%d")
	}
	if params.ResolvedTargetModelID != nil && strings.TrimSpace(*params.ResolvedTargetModelID) != "" {
		add(strings.TrimSpace(*params.ResolvedTargetModelID), alias+".resolved_target_model_id = $%d")
	}
	if params.EndpointID != nil {
		add(*params.EndpointID, alias+".endpoint_id = $%d")
	}
	if params.TerminalTargetID != nil {
		add(*params.TerminalTargetID, alias+".connection_id = $%d")
	}
	statusExpr := scopedChainRowStatusSQL(alias)
	if params.StatusFamily != nil {
		switch strings.ToLower(strings.TrimSpace(*params.StatusFamily)) {
		case "2xx":
			clauses = append(clauses, "("+statusExpr+") BETWEEN 200 AND 299")
		case "4xx":
			clauses = append(clauses, "("+statusExpr+") BETWEEN 400 AND 499")
		case "5xx":
			clauses = append(clauses, "("+statusExpr+") BETWEEN 500 AND 599")
		}
	}
	if params.StatusCode != nil {
		add(*params.StatusCode, "("+statusExpr+") = $%d")
	}
	if params.ErrorText != nil && strings.TrimSpace(*params.ErrorText) != "" {
		value := "%" + strings.TrimSpace(*params.ErrorText) + "%"
		*args = append(*args, value)
		index := len(*args)
		clauses = append(clauses, fmt.Sprintf("(%s.error_detail ILIKE $%d OR %s.error_code ILIKE $%d OR %s.stream_error_detail ILIKE $%d OR %s.stream_error_kind ILIKE $%d)", alias, index, alias, index, alias, index, alias, index))
	}
	appendValues := func(values []string, column string) {
		if len(values) == 0 {
			return
		}
		placeholders := make([]string, 0, len(values))
		for _, value := range values {
			*args = append(*args, strings.TrimSpace(value))
			placeholders = append(placeholders, fmt.Sprintf("$%d", len(*args)))
		}
		clauses = append(clauses, column+" IN ("+strings.Join(placeholders, ",")+")")
	}
	appendValues(params.StreamOutcomes, alias+".stream_outcome")
	appendValues(params.StreamErrorKinds, alias+".stream_error_kind")
	if params.PricingCardRole != nil && strings.TrimSpace(*params.PricingCardRole) != "" {
		add(strings.TrimSpace(*params.PricingCardRole), alias+".pricing_card_role = $%d")
	}
	if params.PricingSelectionState != nil && strings.TrimSpace(*params.PricingSelectionState) != "" {
		add(strings.TrimSpace(*params.PricingSelectionState), alias+".pricing_selection_state = $%d")
	}
	if len(params.UpstreamStatusCodes) > 0 {
		values := make([]string, 0, len(params.UpstreamStatusCodes))
		for _, value := range params.UpstreamStatusCodes {
			*args = append(*args, value)
			values = append(values, fmt.Sprintf("$%d", len(*args)))
		}
		clauses = append(clauses, alias+".upstream_status_code IN ("+strings.Join(values, ",")+")")
	}
	if len(params.GatewayStatusCodes) > 0 {
		values := make([]string, 0, len(params.GatewayStatusCodes))
		for _, value := range params.GatewayStatusCodes {
			*args = append(*args, value)
			values = append(values, fmt.Sprintf("$%d", len(*args)))
		}
		clauses = append(clauses, alias+".gateway_status_code IN ("+strings.Join(values, ",")+")")
	}
	if len(params.LegacyStatusCodes) > 0 {
		values := make([]string, 0, len(params.LegacyStatusCodes))
		for _, value := range params.LegacyStatusCodes {
			*args = append(*args, value)
			values = append(values, fmt.Sprintf("$%d", len(*args)))
		}
		clauses = append(clauses, alias+".legacy_status_code IN ("+strings.Join(values, ",")+")")
	}
	if params.RowResult != nil {
		switch strings.TrimSpace(*params.RowResult) {
		case "failed":
			clauses = append(clauses, "("+statusExpr+") IS NOT NULL AND NOT (("+statusExpr+") BETWEEN 200 AND 299)")
		case "client_disconnected", "cancelled":
			add(strings.TrimSpace(*params.RowResult), alias+".attempt_result = $%d")
		}
	}
	if params.ClientRulePattern != nil && strings.TrimSpace(*params.ClientRulePattern) != "" {
		add(strings.TrimSpace(*params.ClientRulePattern), alias+".caller_user_agent IS NOT NULL AND btrim("+alias+".caller_user_agent) <> '' AND "+alias+".caller_user_agent ~* $%d")
	}
	return clauses
}

func buildChainRowMatchPredicate(args *[]any, params ChainQueryParams, alias string) string {
	if !hasChainRowFilter(params) && params.ProxyAPIKeyID == nil {
		return "FALSE"
	}
	clauses := buildChainRowMatchClauses(args, params, alias)
	if params.ProxyAPIKeyID != nil {
		*args = append(*args, *params.ProxyAPIKeyID)
		clauses = append(clauses, fmt.Sprintf("%s.proxy_api_key_id_snapshot = $%d", alias, len(*args)))
	}
	if len(clauses) == 0 {
		return "FALSE"
	}
	// A nonmatching sibling can lack the value which selected this chain.
	// SQL UNKNOWN is not a match and cannot be scanned into a Go bool.
	return "(" + strings.Join(clauses, " AND ") + ") IS TRUE"
}

func scopedChainRowStatusSQL(alias string) string {
	return fmt.Sprintf(`CASE %s.row_kind
	WHEN 'upstream' THEN %s.upstream_status_code
	WHEN 'planning' THEN %s.gateway_status_code
	WHEN 'admission' THEN %s.gateway_status_code
	ELSE %s.legacy_status_code
END`, alias, alias, alias, alias, alias)
}

func usesFinalizedChainCohort(params ChainQueryParams) bool {
	return params.IngressFinalResult != nil || params.ConfirmedFailover != nil ||
		params.PricingStatus != nil || len(params.UnpricedReasons) > 0 ||
		params.ReportingCurrencyEpoch != nil ||
		len(params.IngressFinalStatusCodes) > 0 || params.FinalTargetModelID != nil ||
		params.CostSegmentKey != nil || len(params.FinalStreamOutcomes) > 0 || params.FinalStreamOutcomeIsNull ||
		len(params.FinalStreamErrorKinds) > 0 || params.FinalStreamErrorKindIsNull
}

// Final selectors have exactly one owner: the usage event (ue). Use the same
// predicates when walking events in page order and when selecting retained
// chains for totals, ranking and CSV. Row selectors stay on request_logs.
func finalizedChainClauses(args *[]any, params ChainQueryParams) []string {
	var clauses []string
	add := func(value any, clause string) {
		*args = append(*args, value)
		clauses = append(clauses, fmt.Sprintf(clause, len(*args)))
	}
	from, to, requireWinner := params.finalSelection()
	// Attribution belongs to the event for a finalized cohort, but to
	// retained rows for ordinary browsing. Legacy snapshots may differ.
	if params.ProxyAPIKeyID != nil && usesFinalizedChainCohort(params) {
		add(*params.ProxyAPIKeyID, "ue.proxy_api_key_id_snapshot = $%d")
	}
	if requireWinner {
		clauses = append(clauses, "ue.resolved_target_model_id IS NOT NULL", "ue.final_attempt_number IS NOT NULL")
	}
	if from != nil {
		add(from.UTC(), "ue.created_at >= $%d")
	}
	if to != nil {
		add(to.UTC(), "ue.created_at < $%d")
	}
	if params.IngressFinalResult != nil {
		add(*params.IngressFinalResult, "("+finalizedUsageResultClassifierSQL+") = $%d")
	}
	if params.ConfirmedFailover != nil {
		add(*params.ConfirmedFailover, "ue.failover_occurred = $%d")
	}
	if params.FinalTargetModelID != nil && strings.TrimSpace(*params.FinalTargetModelID) != "" {
		add(strings.TrimSpace(*params.FinalTargetModelID), "ue.resolved_target_model_id = $%d")
	}
	if params.PricingStatus != nil {
		add(*params.PricingStatus, "ue.pricing_status = $%d")
	}
	appendStringSelector(&clauses, args, "ue.unpriced_reason", params.UnpricedReasons, false)
	appendStringSelector(&clauses, args, "ue.stream_outcome", params.FinalStreamOutcomes, params.FinalStreamOutcomeIsNull)
	appendStringSelector(&clauses, args, "NULLIF(ue.stream_error_kind, '')", params.FinalStreamErrorKinds, params.FinalStreamErrorKindIsNull)
	appendIntSelector(&clauses, args, "ue.status_code", params.IngressFinalStatusCodes, false)
	if params.ReportingCurrencyEpoch != nil && strings.TrimSpace(*params.ReportingCurrencyEpoch) != "" {
		if *params.ReportingCurrencyEpoch == "__legacy_unknown__" {
			clauses = append(clauses, "ue.reporting_currency_epoch IS NULL")
		} else {
			add(*params.ReportingCurrencyEpoch, "ue.reporting_currency_epoch = $%d")
		}
	}
	if params.CostSegmentKey != nil && strings.TrimSpace(*params.CostSegmentKey) != "" {
		add(strings.TrimSpace(*params.CostSegmentKey), canonicalCostSegmentKeySQLFor("ue")+" = $%d")
	}
	return clauses
}

func appendChainFinalizedCohortExists(query string, args *[]any, params ChainQueryParams, outerAlias string) string {
	clauses := []string{
		"ue.profile_id = " + outerAlias + ".profile_id",
		"ue.ingress_request_id = " + outerAlias + ".ingress_request_id",
	}
	clauses = append(clauses, finalizedChainClauses(args, params)...)
	return query + " AND EXISTS (SELECT 1 FROM usage_request_events ue WHERE " + strings.Join(clauses, " AND ") + ")"
}

package stats

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// ResolveChainQueryBounds is the shared Requests/export entry point for the
// owner-resolved window. The export path must consume the same actual bounds
// as the interactive chain list rather than reintroducing a floor-only clip.
func ResolveChainQueryBounds(ctx context.Context, exec queryExecutor, params ChainQueryParams, referenceNow time.Time) (ChainQueryParams, error) {
	return resolveChainQueryBoundsWithCustomLimit(ctx, exec, params, referenceNow, 30*24*time.Hour)
}

func resolveChainQueryBoundsWithCustomLimit(ctx context.Context, exec queryExecutor, params ChainQueryParams, referenceNow time.Time, maxCustomRange time.Duration) (ChainQueryParams, error) {
	source, err := LoadRetentionSourceProjection(ctx, exec, "request_logs", referenceNow.UTC())
	if err != nil {
		return ChainQueryParams{}, err
	}
	if source.PurgeState == "running" || source.PurgeState == "recovery_required" {
		return ChainQueryParams{}, &HTTPError{StatusCode: 503, Code: "request_log_purge_in_progress", Detail: "request logs are temporarily unavailable while retention cleanup is publishing"}
	}
	actual, err := LoadActualCoverageProjection(ctx, exec, source)
	if err != nil {
		return ChainQueryParams{}, err
	}
	params, err = resolveChainQueryBoundsFromActualWithCustomLimit(params, referenceNow.UTC(), source, actual, maxCustomRange)
	return params, err
}

// resolveChainQueryBoundsWithOwnerReads loads the request-domain actual
// coverage owner projection exactly once and reuses it for both the query
// bounds and the envelope coverage block.
func resolveChainQueryBoundsWithOwnerReads(ctx context.Context, exec queryExecutor, params ChainQueryParams, referenceNow time.Time, source RetentionFloorEpochSource) (ChainQueryParams, ActualCoverageProjection, error) {
	actual, err := LoadActualCoverageProjection(ctx, exec, source)
	if err != nil {
		return ChainQueryParams{}, ActualCoverageProjection{}, err
	}
	params, err = resolveChainQueryBoundsFromActual(params, referenceNow, source, actual)
	if err != nil {
		return ChainQueryParams{}, ActualCoverageProjection{}, err
	}
	return params, actual, nil
}

func resolveChainQueryBoundsFromActual(params ChainQueryParams, referenceNow time.Time, source RetentionFloorEpochSource, actual ActualCoverageProjection) (ChainQueryParams, error) {
	return resolveChainQueryBoundsFromActualWithCustomLimit(params, referenceNow, source, actual, 30*24*time.Hour)
}

func resolveChainQueryBoundsFromActualWithCustomLimit(params ChainQueryParams, referenceNow time.Time, source RetentionFloorEpochSource, actual ActualCoverageProjection, maxCustomRange time.Duration) (ChainQueryParams, error) {
	params.requestFloor = effectiveCoverageFloor(source)
	if replay := params.Replay; replay != nil {
		if source.SourceRevision != replay.RequestSourceRevision {
			return ChainQueryParams{}, &HTTPError{StatusCode: 410, Code: "dataset_snapshot_revoked", Detail: "query_context snapshot has been revoked"}
		}
		// The sealed interval may be empty or longer than a custom range.
		// Neither a new wall clock nor later appends can change it.
		params.FromTime, params.ToTime = &replay.Requests.UsageFrom, &replay.Requests.UsageTo
		return params, nil
	}
	// An exact ingress selector is already index-bounded. Without an explicit
	// window, resolve it against the retained owner domain instead of silently
	// applying the interactive 24-hour browse default.
	if params.IngressRequestID != nil && strings.TrimSpace(*params.IngressRequestID) != "" && params.CoveragePreset == "" && params.FromTime == nil && params.ToTime == nil {
		params.CoveragePreset = "all"
		params.CoverageRequestedFrom = nil
		params.CoverageRequestedTo = nil
		return params, nil
	}
	preset, fromTime, toTime, err := normalizeActualCoveragePreset(params.CoveragePreset, params.FromTime, params.ToTime, referenceNow)
	if err != nil {
		return ChainQueryParams{}, err
	}
	bounds, err := resolveQueryBoundsFromActualCoverageWithCustomLimit(preset, fromTime, toTime, referenceNow, source, actual, maxCustomRange)
	if err != nil {
		return ChainQueryParams{}, err
	}
	params.CoveragePreset = bounds.RequestedPreset
	params.CoverageRequestedFrom = bounds.RequestedFrom
	params.CoverageRequestedTo = bounds.RequestedTo
	from := bounds.UsageFrom.UTC()
	to := bounds.UsageTo.UTC()
	params.FromTime = &from
	params.ToTime = &to
	return params, nil
}

type chainUsageCoverage struct {
	source RetentionFloorEpochSource
	actual ActualCoverageProjection
	bounds QueryBounds
}

// Resolve once before selecting the page. A usage event and its first
// retained attempt can have different timestamps, so clipping both at the
// request owner would hide the first qualifying ingress in a fresh window.
func bindChainUsageCoverage(ctx context.Context, exec queryExecutor, params *ChainQueryParams, now time.Time, maxRange time.Duration) (chainUsageCoverage, error) {
	source, err := loadReadableUsageSource(ctx, exec, now)
	if err != nil {
		return chainUsageCoverage{}, err
	}
	params.usageFloor = effectiveCoverageFloor(source)
	actual, err := LoadActualCoverageProjection(ctx, exec, source)
	if err != nil {
		return chainUsageCoverage{}, err
	}
	bounds, err := chainCoverageBounds(*params, now, source, actual, "usage_request_events", maxRange)
	if err != nil {
		return chainUsageCoverage{}, err
	}
	if params.Replay == nil && params.FromTime != nil {
		if frozen := params.usageWindow; frozen != nil {
			if frozen.SourceRevision != source.SourceRevision {
				return chainUsageCoverage{}, &HTTPError{StatusCode: 410, Code: "request_snapshot_stale", Detail: "The ingress-chain snapshot is stale; reload the first page."}
			}
			bindChainCoverageStart(&bounds, frozen.From.UTC())
		} else {
			params.usageWindow = &chainUsageWindow{From: bounds.UsageFrom, SourceRevision: source.SourceRevision}
		}
	}
	return chainUsageCoverage{source: source, actual: actual, bounds: bounds}, nil
}

func populateChainCoverage(params ChainQueryParams, now time.Time, requestSource RetentionFloorEpochSource, requestActual ActualCoverageProjection, usage chainUsageCoverage, response *ChainResponse) error {
	bounds, err := chainCoverageBounds(params, now, requestSource, requestActual, "request_logs", 30*24*time.Hour)
	if err != nil {
		return err
	}
	requestCoverage, err := chainCoverageProjectionFromOwner(bounds, requestSource, requestActual, "request_logs")
	if err != nil {
		return err
	}
	usageCoverage, err := chainCoverageProjectionFromOwner(usage.bounds, usage.source, usage.actual, "usage_request_events")
	if err != nil {
		return err
	}
	response.SourceCoverage = &requestCoverage
	response.AttemptCoverage = &requestCoverage
	response.DrilldownCoverage = &requestCoverage
	response.RawFinalizedCoverage = &usageCoverage
	return nil
}

func chainCoverageBounds(params ChainQueryParams, now time.Time, source RetentionFloorEpochSource, actual ActualCoverageProjection, domain string, maxRange time.Duration) (QueryBounds, error) {
	if replay := params.Replay; replay != nil {
		if domain == "usage_request_events" {
			return replay.Usage, nil
		}
		return replay.Requests, nil
	}
	// Relative windows use the original page's reference instant on continuation.
	if params.ToTime != nil {
		now = params.ToTime.UTC()
	}
	preset, fromTime, toTime, err := normalizeActualCoveragePreset(params.CoveragePreset, params.CoverageRequestedFrom, params.CoverageRequestedTo, now)
	if err != nil {
		return QueryBounds{}, err
	}
	bounds, err := resolveQueryBoundsFromActualCoverageWithCustomLimit(preset, fromTime, toTime, now, source, actual, maxRange)
	if err != nil {
		return QueryBounds{}, err
	}
	if domain == "request_logs" && params.FromTime != nil && (params.ChainCursor != nil || params.RowCursor != nil) {
		bindChainCoverageStart(&bounds, params.FromTime.UTC())
	}
	return bounds, nil
}

func chainCoverageProjectionFromOwner(bounds QueryBounds, source RetentionFloorEpochSource, actual ActualCoverageProjection, domain string) (json.RawMessage, error) {
	requestedFrom := bounds.RequestedFrom
	if requestedFrom == nil {
		resolved := bounds.UsageFrom.UTC()
		requestedFrom = &resolved
	}
	requestedTo := bounds.RequestedTo
	if requestedTo == nil {
		resolved := bounds.UsageTo.UTC()
		requestedTo = &resolved
	}
	gaps := make([]map[string]any, 0, len(bounds.Gaps))
	for _, gap := range bounds.Gaps {
		gaps = append(gaps, map[string]any{
			"from_time": gap.FromTime.UTC().Format(time.RFC3339),
			"to_time":   gap.ToTime.UTC().Format(time.RFC3339),
			"reason":    gap.Reason,
		})
	}
	state := "known"
	if !bounds.Complete || actual.Freshness != "fresh" {
		state = "legacy_unknown"
	}
	payload := map[string]any{
		"domain":               domain,
		"requested_from_time":  requestedFrom.UTC().Format(time.RFC3339),
		"requested_to_time":    requestedTo.UTC().Format(time.RFC3339),
		"effective_from_time":  bounds.UsageFrom.UTC().Format(time.RFC3339),
		"effective_to_time":    bounds.UsageTo.UTC().Format(time.RFC3339),
		"retention_from_time":  formatChainTime(bounds.UsageRetentionFrom),
		"complete":             bounds.Complete,
		"gaps":                 gaps,
		"state":                state,
		"source_revision":      source.SourceRevision,
		"retention_epoch":      source.RetentionEpoch,
		"retention_generation": source.RetentionGeneration,
		"purge_state":          source.PurgeState,
		"actual_coverage": map[string]any{
			"from_time":           formatChainTime(actual.Earliest),
			"to_time":             formatChainTime(actual.Latest),
			"source":              actual.Source,
			"precision":           actual.Precision,
			"complete":            actual.Complete,
			"freshness":           actual.Freshness,
			"gap_reason":          actual.GapReason,
			"coverage_revision":   actual.Revision,
			"coverage_hash":       actual.Hash,
			"generated_at":        formatChainTime(actual.GeneratedAt),
			"materialization_cut": actual.MaterializationCut,
		},
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal %s chain coverage: %w", domain, err)
	}
	return json.RawMessage(raw), nil
}

// A backfill or a dirty projection may change the live bounds without
// revoking the cursor. The signed SQL window, not the current watermark,
// determines what the page could have covered.
func bindChainCoverageStart(bounds *QueryBounds, frozen time.Time) {
	live := bounds.UsageFrom
	bounds.UsageFrom = frozen
	if bounds.RequestedPreset == "all" || !live.Before(frozen) {
		return
	}
	bounds.Complete = false
	for i := range bounds.Gaps {
		gap := &bounds.Gaps[i]
		if gap.Reason == "actual_coverage_unavailable" && gap.ToTime.Equal(live) {
			gap.ToTime = frozen
			return
		}
	}
	bounds.Gaps = append(bounds.Gaps, CoverageGap{FromTime: live, ToTime: frozen, Reason: "actual_coverage_unavailable"})
}

func formatChainTime(value *time.Time) any {
	if value == nil {
		return nil
	}
	return value.UTC().Format(time.RFC3339)
}

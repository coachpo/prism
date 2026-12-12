package stats

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// TerminalTargetStatisticsParams scopes the bounded Terminal Target drill-down
// for one endpoint (SPEC: expanding an Endpoint row lazily loads Terminal
// Target detail; unexpanded rows never run high-cardinality queries).
type TerminalTargetStatisticsParams struct {
	ProfileID      int
	EndpointID     int
	Preset         string
	FromTime       *time.Time
	ToTime         *time.Time
	CostSegmentKey string
	Limit          int
	Offset         int
	ReferenceNow   time.Time
	Scope          string
}

// TerminalTargetStatistic is one connection (Terminal Target) row of the
// bounded endpoint drill-down. HTTP failure, final failure, client
// disconnects, TTFT, output rate, segment spend, the pricing four states and
// four reasons, coverage, and recorded ban/admission events all use the same
// definitions as the model/endpoint tables (OB-28..33).
type TerminalTargetStatistic struct {
	ConnectionID            int                  `json:"connection_id"`
	ConnectionLabel         string               `json:"connection_label"`
	RequestCount            int                  `json:"request_count"`
	HTTPSuccessCount        int                  `json:"http_success_count"`
	HTTPFailedCount         int                  `json:"http_failed_count"`
	FinalFailedCount        int                  `json:"final_failed_count"`
	ClientDisconnectedCount int                  `json:"client_disconnected_count"`
	P50LatencyMS            *int                 `json:"p50_latency_ms"`
	P95LatencyMS            *int                 `json:"p95_latency_ms"`
	AvgOutputRateTPS        *float64             `json:"avg_output_rate_tps"`
	TotalTokens             int                  `json:"total_tokens"`
	KnownCostMicros         *int64               `json:"known_cost_micros"`
	PricingStatusCounts     PricingStatusCounts  `json:"pricing_status_counts"`
	UnpricedReasonCounts    UnpricedReasonCounts `json:"unpriced_reason_counts"`
	Coverage                QueryCoverage        `json:"coverage"`
	BanEventCount           int                  `json:"ban_event_count"`
	AdmissionRejectionCount int                  `json:"admission_rejection_count"`
	EventCoverageComplete   bool                 `json:"event_coverage_complete"`
	Samples                 ScopeSampleCounts    `json:"samples"`
}

type PricingStatusCounts struct {
	Priced     int `json:"priced"`
	Unpriced   int `json:"unpriced"`
	Ineligible int `json:"ineligible"`
	Unknown    int `json:"unknown"`
}

type TerminalTargetStatisticsResponse struct {
	Items           []TerminalTargetStatistic     `json:"items"`
	Total           int                           `json:"total"`
	Limit           int                           `json:"limit"`
	Offset          int                           `json:"offset"`
	Coverage        QueryCoverage                 `json:"coverage"`
	GeneratedAt     time.Time                     `json:"generated_at"`
	Scope           string                        `json:"scope"`
	Caliber         ScopeCaliber                  `json:"caliber"`
	DatasetCoverage DatasetCoverage               `json:"dataset_coverage"`
	Summary         TerminalTargetEndpointSummary `json:"summary"`
}

type terminalTargetAggregate struct {
	connectionID            int
	connectionLabel         string
	requestCount            int
	httpSuccess             int
	httpFailed              int
	finalFailed             int
	clientDisconnect        int
	ttftValues              []int
	outputRateSum           float64
	eligibleRates           int
	totalTokens             int
	totalCostMicros         int64
	costSamples             int
	pricingStatus           map[string]int
	unpricedReasons         map[string]int
	minCreatedAt            *time.Time
	maxCreatedAt            *time.Time
	banEventCount           int
	admissionRejectionCount int
}

type terminalTargetCoverageWindow struct {
	bounds   QueryBounds
	coverage QueryCoverage
}

// GetEndpointTerminalTargetStatistics loads the bounded Terminal Target
// drill-down for one endpoint in a single read snapshot: the usage-event
// aggregation and loadbalance event counts use their respective retained
// windows from that snapshot.
func GetEndpointTerminalTargetStatistics(ctx context.Context, exec queryExecutor, params TerminalTargetStatisticsParams) (TerminalTargetStatisticsResponse, error) {
	scope, err := NormalizeScope(params.Scope)
	if err != nil {
		return TerminalTargetStatisticsResponse{}, err
	}
	if scope == ScopeIngress {
		return TerminalTargetStatisticsResponse{}, &HTTPError{StatusCode: 422, Code: "scope_invalid", Detail: "terminal-target statistics support final_execution or route_attempt"}
	}
	if _, err := NormalizeCostSegmentKey(params.CostSegmentKey); err != nil {
		return TerminalTargetStatisticsResponse{}, err
	}
	endpointExists, historicalExists, err := endpointOrHistoricalUsageExists(ctx, exec, params.ProfileID, params.EndpointID)
	if err != nil {
		return TerminalTargetStatisticsResponse{}, err
	}
	if !endpointExists && !historicalExists {
		return TerminalTargetStatisticsResponse{}, &HTTPError{StatusCode: 404, Detail: "Endpoint not found"}
	}
	referenceNow := params.ReferenceNow.UTC()
	preset, fromTime, toTime, err := normalizeTerminalTargetCoverageRequest(params, referenceNow)
	if err != nil {
		return TerminalTargetStatisticsResponse{}, err
	}
	usageWindow, err := resolveTerminalTargetCoverageWindow(ctx, exec, "usage_request_events", preset, fromTime, toTime, referenceNow)
	if err != nil {
		return TerminalTargetStatisticsResponse{}, err
	}
	eventWindow, err := resolveTerminalTargetCoverageWindow(ctx, exec, "loadbalance_events", preset, fromTime, toTime, referenceNow)
	if err != nil {
		return TerminalTargetStatisticsResponse{}, err
	}
	limit := params.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	offset := params.Offset
	if offset < 0 {
		offset = 0
	}

	requestWindow, err := resolveTerminalTargetCoverageWindow(ctx, exec, "request_logs", preset, fromTime, toTime, referenceNow)
	if err != nil {
		return TerminalTargetStatisticsResponse{}, err
	}
	var aggregates []*terminalTargetAggregate
	if scope == ScopeRouteAttempt {
		aggregates, err = loadTerminalTargetAttemptAggregates(ctx, exec, params.ProfileID, params.EndpointID, requestWindow.bounds.UsageFrom, requestWindow.bounds.UsageTo)
		if err == nil {
			byID := make(map[int]*terminalTargetAggregate, len(aggregates))
			for _, aggregate := range aggregates {
				byID[aggregate.connectionID] = aggregate
			}
			err = attachTerminalTargetEventCounts(ctx, exec, params.ProfileID, params.EndpointID, eventWindow.bounds.UsageFrom, eventWindow.bounds.UsageTo, byID)
		}
	} else {
		aggregates, err = loadTerminalTargetAggregates(ctx, exec, params.ProfileID, params.EndpointID,
			usageWindow.bounds.UsageFrom, usageWindow.bounds.UsageTo,
			eventWindow.bounds.UsageFrom, eventWindow.bounds.UsageTo,
			params.CostSegmentKey)
	}
	if err != nil {
		return TerminalTargetStatisticsResponse{}, err
	}
	sort.Slice(aggregates, func(i, j int) bool {
		if aggregates[i].requestCount != aggregates[j].requestCount {
			return aggregates[i].requestCount > aggregates[j].requestCount
		}
		return aggregates[i].connectionID < aggregates[j].connectionID
	})
	primaryCoverage := usageWindow.coverage
	if scope == ScopeRouteAttempt {
		primaryCoverage = requestWindow.coverage
	}
	eventCoverageComplete := eventWindow.coverage.State == "known" && eventWindow.coverage.Complete && len(eventWindow.coverage.Gaps) == 0
	all := make([]TerminalTargetStatistic, 0, len(aggregates))
	for _, aggregate := range aggregates {
		all = append(all, terminalTargetStatisticFromAggregate(scope, aggregate, primaryCoverage, eventCoverageComplete))
	}
	items := all[min(offset, len(all)):]
	if len(items) > limit {
		items = items[:limit]
	}
	return TerminalTargetStatisticsResponse{
		Items:           items,
		Total:           len(all),
		Limit:           limit,
		Offset:          offset,
		Coverage:        primaryCoverage,
		GeneratedAt:     referenceNow,
		Scope:           scope,
		Caliber:         CaliberForScope(scope),
		DatasetCoverage: DatasetCoverage{UsageRequestEvents: queryCoverageToCoveragePointer(usageWindow.coverage), RequestLogs: queryCoverageToCoveragePointer(requestWindow.coverage), LoadbalanceEvents: queryCoverageToCoveragePointer(eventWindow.coverage)},
		Summary:         summarizeTerminalTargets(all),
	}, nil
}

func loadTerminalTargetAttemptAggregates(ctx context.Context, exec queryExecutor, profileID int, endpointID int, fromTime time.Time, toTime time.Time) ([]*terminalTargetAggregate, error) {
	rows, err := exec.Query(ctx, `SELECT request_logs.connection_id,
		COALESCE(NULLIF(connections.name, ''), endpoints.name, 'Terminal Target'),
		request_logs.attempt_result, request_logs.attempt_duration_ms, request_logs.created_at
		FROM request_logs
		LEFT JOIN connections ON connections.id = request_logs.connection_id AND connections.profile_id = request_logs.profile_id
		LEFT JOIN endpoints ON endpoints.id = request_logs.endpoint_id AND endpoints.profile_id = request_logs.profile_id
		WHERE request_logs.profile_id = $1 AND request_logs.endpoint_id = $2
		  AND request_logs.row_kind = 'upstream' AND request_logs.connection_id > 0
		  AND request_logs.created_at >= $3 AND request_logs.created_at < $4
		ORDER BY request_logs.created_at ASC, request_logs.id ASC`, profileID, endpointID, fromTime.UTC(), toTime.UTC())
	if err != nil {
		return nil, fmt.Errorf("query terminal-target attempts: %w", err)
	}
	defer rows.Close()
	byID := map[int]*terminalTargetAggregate{}
	order := []int{}
	for rows.Next() {
		var connectionID int
		var label string
		var result sql.NullString
		var duration sql.NullInt32
		var createdAt time.Time
		if err := rows.Scan(&connectionID, &label, &result, &duration, &createdAt); err != nil {
			return nil, err
		}
		aggregate := byID[connectionID]
		if aggregate == nil {
			aggregate = &terminalTargetAggregate{connectionID: connectionID, connectionLabel: label, pricingStatus: map[string]int{}, unpricedReasons: map[string]int{}}
			byID[connectionID] = aggregate
			order = append(order, connectionID)
		}
		aggregate.countAttemptOutcome(result)
		if duration.Valid && duration.Int32 >= 0 {
			aggregate.ttftValues = append(aggregate.ttftValues, int(duration.Int32))
		}
		aggregate.minCreatedAt = minTimePointer(aggregate.minCreatedAt, createdAt)
		aggregate.maxCreatedAt = maxTimePointer(aggregate.maxCreatedAt, createdAt)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	result := make([]*terminalTargetAggregate, 0, len(order))
	for _, id := range order {
		result = append(result, byID[id])
	}
	return result, nil
}

// countAttemptOutcome applies the route-attempt outcome definitions of the
// scoped usage summary: a 2xx that later broke or lost its client still counts
// as an HTTP success, and a cancelled hedge loser is neither success nor failure.
func (aggregate *terminalTargetAggregate) countAttemptOutcome(result sql.NullString) {
	aggregate.requestCount++
	switch classifyAttemptResult(result) {
	case attemptClassCompleted:
		aggregate.httpSuccess++
	case attemptClassStreamError:
		aggregate.httpSuccess++
		aggregate.finalFailed++
	case attemptClassClientDisconnected:
		aggregate.httpSuccess++
		aggregate.clientDisconnect++
	case attemptClassHTTPError:
		aggregate.httpFailed++
		aggregate.finalFailed++
	case attemptClassTransportError, attemptClassUnknown:
		aggregate.finalFailed++
	}
}

func normalizeTerminalTargetCoverageRequest(params TerminalTargetStatisticsParams, referenceNow time.Time) (string, *time.Time, *time.Time, error) {
	preset := strings.TrimSpace(params.Preset)
	fromTime := params.FromTime
	toTime := params.ToTime
	if fromTime != nil || toTime != nil {
		preset = ""
		if fromTime == nil {
			resolved := toTime.UTC().Add(-time.Hour)
			fromTime = &resolved
		}
	}
	return normalizeActualCoveragePreset(preset, fromTime, toTime, referenceNow)
}

func resolveTerminalTargetCoverageWindow(ctx context.Context, exec queryExecutor, domain string, preset string, fromTime *time.Time, toTime *time.Time, referenceNow time.Time) (terminalTargetCoverageWindow, error) {
	source, err := LoadRetentionSourceProjection(ctx, exec, domain, referenceNow)
	if err != nil {
		return terminalTargetCoverageWindow{}, err
	}
	if source.PurgeState == "running" || source.PurgeState == "recovery_required" {
		code := "usage_purge_in_progress"
		detail := "usage data is temporarily unavailable while retention cleanup is publishing"
		if domain == "loadbalance_events" {
			code = "loadbalance_purge_in_progress"
			detail = "load-balance events are temporarily unavailable while retention cleanup is publishing"
		}
		return terminalTargetCoverageWindow{}, &HTTPError{StatusCode: 503, Code: code, Detail: detail}
	}
	actual, err := LoadActualCoverageProjection(ctx, exec, source)
	if err != nil {
		return terminalTargetCoverageWindow{}, err
	}
	bounds, err := ResolveQueryBoundsFromActualCoverage(preset, fromTime, toTime, referenceNow, source, actual)
	if err != nil {
		return terminalTargetCoverageWindow{}, err
	}
	return terminalTargetCoverageWindow{bounds: bounds, coverage: QueryCoverageFromActualBounds(bounds, source, actual)}, nil
}

func terminalTargetStatisticFromAggregate(scope string, aggregate *terminalTargetAggregate, coverage QueryCoverage, eventCoverageComplete bool) TerminalTargetStatistic {
	p50, p95 := percentileContInt(aggregate.ttftValues, 0.50), percentileContInt(aggregate.ttftValues, 0.95)
	var avgOutputRate *float64
	if aggregate.eligibleRates > 0 {
		resolved := aggregate.outputRateSum / float64(aggregate.eligibleRates)
		avgOutputRate = &resolved
	}
	item := TerminalTargetStatistic{
		ConnectionID:            aggregate.connectionID,
		ConnectionLabel:         aggregate.connectionLabel,
		RequestCount:            aggregate.requestCount,
		HTTPSuccessCount:        aggregate.httpSuccess,
		HTTPFailedCount:         aggregate.httpFailed,
		FinalFailedCount:        aggregate.finalFailed,
		ClientDisconnectedCount: aggregate.clientDisconnect,
		P50LatencyMS:            p50,
		P95LatencyMS:            p95,
		AvgOutputRateTPS:        avgOutputRate,
		TotalTokens:             aggregate.totalTokens,
		PricingStatusCounts: PricingStatusCounts{
			Priced:     aggregate.pricingStatus["priced"],
			Unpriced:   aggregate.pricingStatus["unpriced"],
			Ineligible: aggregate.pricingStatus["ineligible"],
			Unknown:    aggregate.pricingStatus["unknown"],
		},
		UnpricedReasonCounts: UnpricedReasonCounts{
			PRICING_DISABLED:         aggregate.unpricedReasons[UnpricedReasonPricingDisabled],
			MISSING_TOKEN_USAGE:      aggregate.unpricedReasons[UnpricedReasonMissingTokenUsage],
			STREAM_USAGE_UNAVAILABLE: aggregate.unpricedReasons[UnpricedReasonStreamUsageUnavailable],
			MISSING_PRICE_DATA:       aggregate.unpricedReasons[UnpricedReasonMissingPriceData],
		},
		Coverage:                coverage,
		BanEventCount:           aggregate.banEventCount,
		AdmissionRejectionCount: aggregate.admissionRejectionCount,
		EventCoverageComplete:   eventCoverageComplete,
		Samples:                 ScopeSampleCounts{ObservationCount: aggregate.requestCount, LatencySampleCount: len(aggregate.ttftValues), LatencyMissingCount: aggregate.requestCount - len(aggregate.ttftValues), CostSampleCount: aggregate.costSamples},
	}
	item.Samples.CostMissingCount = aggregate.pricingStatus["unpriced"] + aggregate.pricingStatus["unknown"]
	if scope == ScopeFinal && aggregate.costSamples > 0 {
		cost := aggregate.totalCostMicros
		item.KnownCostMicros = &cost
	}
	return item
}

func loadTerminalTargetAggregates(ctx context.Context, exec queryExecutor, profileID int, endpointID int, usageFrom time.Time, usageTo time.Time, eventFrom time.Time, eventTo time.Time, costSegmentKey string) ([]*terminalTargetAggregate, error) {
	costSegmentKey = strings.TrimSpace(costSegmentKey)
	// Reuse the catalogue classifier so epoch precedence and legacy fallback
	// cannot drift between aggregate and drill-down surfaces.
	rows, err := exec.Query(ctx, costSegmentClassifiedEventsCTE+`SELECT
		COALESCE(usage_request_events.connection_id, 0),
		COALESCE(NULLIF(connections.name, ''), endpoints.name, usage_request_events.endpoint_label_snapshot, 'Terminal Target'),
		usage_request_events.status_code,
		usage_request_events.success_flag,
		usage_request_events.stream_outcome,
		COALESCE(usage_request_events.pricing_status, 'unknown'),
		COALESCE(usage_request_events.unpriced_reason, ''),
		final_attempt.attempt_duration_ms,
		usage_request_events.output_tokens,
		COALESCE(usage_request_events.total_tokens, 0),
		COALESCE(usage_request_events.total_cost_user_currency_micros, 0),
		usage_request_events.pricing_status,
		usage_request_events.pricing_evidence_trust,
		usage_request_events.output_rate_state,
		usage_request_events.output_delivery_span_ms,
		usage_request_events.created_at,
		usage_request_events.endpoint_id
		FROM classified AS usage_request_events
		LEFT JOIN connections ON connections.id = usage_request_events.connection_id AND connections.profile_id = usage_request_events.profile_id
		LEFT JOIN endpoints ON endpoints.id = usage_request_events.endpoint_id AND endpoints.profile_id = usage_request_events.profile_id
		LEFT JOIN LATERAL (
			SELECT request_logs.attempt_duration_ms
			FROM request_logs
			WHERE request_logs.profile_id = usage_request_events.profile_id
			  AND request_logs.ingress_request_id = usage_request_events.ingress_request_id
			  AND request_logs.row_kind = 'upstream'
			  AND request_logs.attempt_number = usage_request_events.final_attempt_number
			ORDER BY request_logs.created_at DESC, request_logs.id DESC LIMIT 1
		) AS final_attempt ON TRUE
		WHERE usage_request_events.profile_id = $1 AND usage_request_events.endpoint_id = $2 AND usage_request_events.created_at >= $3 AND usage_request_events.created_at < $4
		AND usage_request_events.connection_id > 0 AND usage_request_events.resolved_target_model_id IS NOT NULL AND usage_request_events.final_attempt_number IS NOT NULL
		AND ($5 = '' OR usage_request_events.canonical_segment_key = $5)`,
		profileID, endpointID, usageFrom, usageTo, costSegmentKey)
	if err != nil {
		return nil, fmt.Errorf("query terminal-target usage events: %w", err)
	}
	defer rows.Close()
	aggregates := map[int]*terminalTargetAggregate{}
	var order []int
	for rows.Next() {
		var connectionID int
		var connectionLabel string
		var statusCode int
		var successFlag bool
		var streamOutcome string
		var pricingStatus string
		var unpricedReason string
		var ttftMS sql.NullInt32
		var outputTokens sql.NullInt32
		var totalTokens int
		var totalCostMicros int64
		var rawPricingStatus sql.NullString
		var pricingEvidenceTrust sql.NullString
		var outputRateState sql.NullString
		var outputDeliverySpanMS sql.NullInt32
		var createdAt time.Time
		var rowEndpointID sql.NullInt32
		if err := rows.Scan(&connectionID, &connectionLabel, &statusCode, &successFlag, &streamOutcome, &pricingStatus, &unpricedReason, &ttftMS, &outputTokens, &totalTokens, &totalCostMicros, &rawPricingStatus, &pricingEvidenceTrust, &outputRateState, &outputDeliverySpanMS, &createdAt, &rowEndpointID); err != nil {
			return nil, fmt.Errorf("scan terminal-target usage event: %w", err)
		}
		aggregate, ok := aggregates[connectionID]
		if !ok {
			aggregates[connectionID] = &terminalTargetAggregate{
				connectionID:    connectionID,
				connectionLabel: connectionLabel,
				pricingStatus:   map[string]int{},
				unpricedReasons: map[string]int{},
			}
			aggregate = aggregates[connectionID]
			order = append(order, connectionID)
		}
		aggregate.requestCount++
		if successFlag {
			aggregate.httpSuccess++
		} else {
			aggregate.httpFailed++
		}
		switch classifyOutcomeDetail(statusCode, streamOutcome) {
		case "http_error", "stream_error":
			aggregate.finalFailed++
		case "client_disconnected":
			aggregate.clientDisconnect++
		}
		if ttftMS.Valid {
			aggregate.ttftValues = append(aggregate.ttftValues, int(ttftMS.Int32))
		}
		// The rate reads only persisted measured evidence (state + delivery
		// span), never a TTFT/completion derivation and never a cross-source
		// mix of attempt duration with usage-event duration.
		if outputRate := requestOutputRateTPS(intValue(nullableInt32(outputTokens)), outputTokens.Valid, NormalizeOutputRateState(stringValue(nullableString(outputRateState))), nullableInt32(outputDeliverySpanMS)); outputRate != nil {
			aggregate.outputRateSum += *outputRate
			aggregate.eligibleRates++
		}
		aggregate.totalTokens += totalTokens
		// Canonical money: only priced+trusted (trusted zero distinct from no trusted sample).
		if rawPricingStatus.Valid && pricingEvidenceTrust.Valid && strings.TrimSpace(rawPricingStatus.String) == "priced" && strings.TrimSpace(pricingEvidenceTrust.String) == "trusted" {
			aggregate.totalCostMicros += totalCostMicros
			aggregate.costSamples++
		}
		status := "unknown"
		if pricingStatus != "" {
			status = pricingStatus
		}
		aggregate.pricingStatus[status]++
		if unpricedReason != "" {
			aggregate.unpricedReasons[unpricedReason]++
		}
		aggregate.minCreatedAt = minTimePointer(aggregate.minCreatedAt, createdAt)
		aggregate.maxCreatedAt = maxTimePointer(aggregate.maxCreatedAt, createdAt)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate terminal-target usage events: %w", err)
	}
	resolved := make([]*terminalTargetAggregate, 0, len(aggregates))
	for _, id := range order {
		resolved = append(resolved, aggregates[id])
	}
	// Loadbalance ban/admission events use the independently retained event
	// window from the same read snapshot as the usage aggregates.
	if err := attachTerminalTargetEventCounts(ctx, exec, profileID, endpointID, eventFrom, eventTo, aggregates); err != nil {
		return nil, err
	}
	return resolved, nil
}

func attachTerminalTargetEventCounts(ctx context.Context, exec queryExecutor, profileID int, endpointID int, eventFrom time.Time, eventTo time.Time, aggregates map[int]*terminalTargetAggregate) error {
	rows, err := exec.Query(ctx, `SELECT connection_id, event_type, COUNT(*) FROM loadbalance_events WHERE profile_id = $1 AND endpoint_id = $2 AND created_at >= $3 AND created_at < $4 GROUP BY connection_id, event_type`, profileID, endpointID, eventFrom, eventTo)
	if err != nil {
		return fmt.Errorf("query terminal-target loadbalance events: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var connectionID sql.NullInt32
		var eventType string
		var count int
		if err := rows.Scan(&connectionID, &eventType, &count); err != nil {
			return fmt.Errorf("scan terminal-target event count: %w", err)
		}
		if !connectionID.Valid {
			continue
		}
		aggregate, ok := aggregates[int(connectionID.Int32)]
		if !ok {
			continue
		}
		switch strings.TrimSpace(eventType) {
		case "banned":
			aggregate.banEventCount += count
		case "admission_rejected":
			aggregate.admissionRejectionCount += count
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate terminal-target event counts: %w", err)
	}
	return nil
}

func nullableIntPointer(value sql.NullInt32) *int {
	if !value.Valid {
		return nil
	}
	resolved := int(value.Int32)
	return &resolved
}

func classifyOutcomeDetail(statusCode int, streamOutcome string) string {
	if statusCode < 200 || statusCode > 299 {
		return "http_error"
	}
	switch streamOutcome {
	case "client_disconnected":
		return "client_disconnected"
	case "", "not_streaming", "completed":
		return "completed"
	default:
		return "stream_error"
	}
}

func minTimePointer(current *time.Time, candidate time.Time) *time.Time {
	if current == nil || candidate.Before(*current) {
		resolved := candidate
		return &resolved
	}
	return current
}

func maxTimePointer(current *time.Time, candidate time.Time) *time.Time {
	if current == nil || candidate.After(*current) {
		resolved := candidate
		return &resolved
	}
	return current
}

var _ = pgx.ErrNoRows

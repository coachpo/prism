package stats

import (
	"database/sql"
	"testing"
)

func TestTerminalTargetRouteAttemptRowMatchesUsageSummary(t *testing.T) {
	aggregate := &terminalTargetAggregate{ttftValues: []int{100, 100, 100, 100, 5000}}
	for _, result := range []string{"completed", "cancelled", "http_error", "stream_error", "transport_error", "client_disconnected", "unknown"} {
		aggregate.countAttemptOutcome(sql.NullString{String: result, Valid: true})
	}
	aggregate.countAttemptOutcome(sql.NullString{})

	item := terminalTargetStatisticFromAggregate(ScopeRouteAttempt, aggregate, QueryCoverage{}, true)
	counts := [5]int{item.RequestCount, item.HTTPSuccessCount, item.HTTPFailedCount, item.FinalFailedCount, item.ClientDisconnectedCount}
	if want := [5]int{8, 3, 1, 5, 1}; counts != want {
		t.Fatalf("expected request/http success/http failed/final failed/client disconnected %v, got %v", want, counts)
	}
	if item.P50LatencyMS == nil || *item.P50LatencyMS != 100 || item.P95LatencyMS == nil || *item.P95LatencyMS != 4020 {
		t.Fatalf("expected interpolated p50=100 p95=4020, got p50=%v p95=%v", item.P50LatencyMS, item.P95LatencyMS)
	}
}

package contracttest

import (
	"net/http"
	"net/url"
	"testing"
	"time"
)

// A bucketed Observe projection over more hours of traffic than it may hold
// widens its buckets instead of dropping its newest hours.

func TestObserveUsageErrorsTimelineKeepsNewestBuckets(t *testing.T) {
	harness := newS15ContractHarness(t)
	profileID := modelLoadDefaultProfileID(t, harness)
	const hours = 480
	newest := fixedS15Now.Add(-30 * time.Minute)
	for hour := range hours {
		createdAt := newest.Add(-time.Duration(hour) * time.Hour)
		ensureContractTestLogPartitions(t, harness, contractTestLogPartitionFor("usage_request_events", createdAt), contractTestLogPartitionFor("request_logs", createdAt))
		seedObserveUsageRows(t, harness, profileID, []map[string]any{{"seq": hour, "status_code": 503, "pricing_status": "ineligible", "created_at": createdAt}})
		insertObserveAttemptRow(t, harness, profileID, hour, createdAt, 900, stringPtr("http_error"), intPtr(503), "")
	}

	for _, scope := range []string{"ingress", "route_attempt"} {
		t.Run(scope, func(t *testing.T) {
			contextPayload := modelJSON[map[string]any](t, harness, profileID, http.MethodGet, "/api/stats/query-context?preset=30d&scope="+scope, nil, http.StatusOK)
			payload := modelJSON[map[string]any](t, harness, profileID, http.MethodGet,
				"/api/stats/usage-errors?query_context="+url.QueryEscape(contextPayload["query_context"].(string)), nil, http.StatusOK)
			assertThirtyDayBucketsKeepNewest(t, payload["timeline"].([]any), "failed_count", hours, payload["timeline_interval"], newest)
		})
	}
}

func TestObserveUsageSummaryCostSparklineKeepsNewestBuckets(t *testing.T) {
	harness := newS15ContractHarness(t)
	profileID := modelLoadDefaultProfileID(t, harness)
	const hours = 150
	newest := fixedS15Now.Add(-30 * time.Minute)
	for hour := range hours {
		createdAt := newest.Add(-time.Duration(hour) * time.Hour)
		ensureContractTestLogPartitions(t, harness, contractTestLogPartitionFor("usage_request_events", createdAt))
		seedObserveUsageRows(t, harness, profileID, []map[string]any{{"seq": hour, "created_at": createdAt}})
	}

	contextPayload := modelJSON[map[string]any](t, harness, profileID, http.MethodGet, "/api/stats/query-context?preset=30d", nil, http.StatusOK)
	summary := modelJSON[map[string]any](t, harness, profileID, http.MethodGet,
		"/api/stats/usage-summary?query_context="+url.QueryEscape(contextPayload["query_context"].(string)), nil, http.StatusOK)
	sparkline := asMap(t, asMap(t, summary["cost_segments"].([]any)[0])["sparkline"])
	assertThirtyDayBucketsKeepNewest(t, sparkline["points"].([]any), "request_count", hours, sparkline["interval"], newest)
}

// assertThirtyDayBucketsKeepNewest requires a 30-day projection to count every
// seeded request, report 6-hour buckets and end with the bucket holding newest.
func assertThirtyDayBucketsKeepNewest(t *testing.T, points []any, countField string, want int, interval any, newest time.Time) {
	t.Helper()
	total := 0
	for _, raw := range points {
		total += jsonInt(t, asMap(t, raw)[countField])
	}
	if total != want {
		t.Fatalf("%d buckets hold %d of %d requests", len(points), total, want)
	}
	if interval != "6h" {
		t.Fatalf("30-day bucket interval = %v, want 6h", interval)
	}
	start, err := time.Parse(time.RFC3339, asMap(t, points[len(points)-1])["bucket_start"].(string))
	if err != nil || newest.Before(start) || !newest.Before(start.Add(6*time.Hour)) {
		t.Fatalf("newest bucket %v does not hold the newest request at %v: %v", start, newest, err)
	}
}

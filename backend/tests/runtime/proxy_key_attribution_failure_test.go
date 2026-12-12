package runtimetest

import (
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"
)

// unroutableUpstreamBaseURL points at a loopback port this process bound and
// released, so a connection there is refused immediately. A fixed low port
// such as 9 looks closed on a normal host but silently drops SYNs behind the
// WSL2 localhost relay, where the transport then blocks for the full TCP
// connect timeout. A request here must fail at the transport layer instead of
// returning an HTTP status, which is what forces the gateway-side
// total-failure path rather than a relayed upstream 4xx.
var unroutableUpstreamBaseURL = func() string {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(fmt.Sprintf("reserve unroutable upstream port: %v", err))
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		panic(fmt.Sprintf("release unroutable upstream port: %v", err))
	}
	return "http://" + address
}()

// TestRuntimeAttributionIdentifiedOnAllConnectionsFailed covers the gap that
// let a wedged telemetry pipeline ship: every existing attribution test drives
// a 200 upstream, so the failure envelope builders were never exercised. A
// keyed request whose only target is unreachable must still produce a usage
// event the database accepts, and the outbox must drain — otherwise one such
// request silently stops all recording for the whole instance.
func TestRuntimeAttributionIdentifiedOnAllConnectionsFailed(t *testing.T) {
	harness := newRuntimeHarnessWithConfig(t, runtimeHarnessConfig{})
	profileID := harness.activeProfileID(t)
	proxyAPIKey := harness.insertProxyAPIKey(t, "failure-identified")
	route := harness.seedProxyRoute(t, runtimeRouteSeed{
		ProfileID:       profileID,
		APIFamily:       "openai",
		PublicModelID:   "failure-id-public-" + randomSuffix(),
		TargetModelID:   "failure-id-target-" + randomSuffix(),
		EndpointBaseURL: unroutableUpstreamBaseURL,
		EndpointAPIKey:  "failure-upstream-key",
	})

	response := harness.requestJSON(t, http.MethodPost, "/v1/chat/completions", map[string]any{
		"messages": []map[string]any{{"role": "user", "content": "all connections failed attribution"}},
		"model":    route.PublicModelID,
	}, map[string]string{"Authorization": "Bearer " + proxyAPIKey.RawKey})
	assertStatus(t, response, http.StatusBadGateway)

	// OutboxRows: 0 is the assertion that matters most. A usage event the
	// database rejects leaves its row pending forever and head-of-line blocks
	// every later row.
	waitForRuntimeTelemetryCounts(t, harness.conn, profileID, runtimeTelemetryCounts{RequestLogs: 1, UsageEvents: 1, OutboxRows: 0}, 15*time.Second)
	assertLatestRuntimeAttemptCounts(t, harness.conn, profileID, 1, 1)
	assertLatestRuntimeAttribution(t, harness.conn, profileID, runtimeAttributionExpectation{
		State:        "identified",
		AuthEnforced: false,
		KeyID:        proxyAPIKey.ID,
		Name:         proxyAPIKey.Name,
	})
}

// TestRuntimeAttributionNoneOnAllConnectionsFailed guards the other legal
// branch of the attribution constraint: the same failure path without a key
// must record none with both snapshot columns null.
func TestRuntimeAttributionNoneOnAllConnectionsFailed(t *testing.T) {
	harness := newRuntimeHarnessWithConfig(t, runtimeHarnessConfig{})
	profileID := harness.activeProfileID(t)
	seedRuntimeAuditFamilySetting(t, harness, profileID, "openai", true, false)
	route := seedSelectorRoute(t, harness, selectorRouteSeed{
		profileID: profileID, prefix: "failure-none", strategyType: "fill-first",
		endpoints: []selectorEndpointSeed{
			{label: "first", baseURL: unroutableUpstreamBaseURL + "/first", priority: 0},
			{label: "second", baseURL: unroutableUpstreamBaseURL + "/second", priority: 1},
		},
	})

	response := harness.requestJSON(t, http.MethodPost, "/v1/chat/completions", map[string]any{
		"messages": []map[string]any{{"role": "user", "content": "all connections failed without a key"}},
		"model":    route.publicModelID,
	}, nil)
	assertStatus(t, response, http.StatusBadGateway)

	waitForRuntimeTelemetryCounts(t, harness.conn, profileID, runtimeTelemetryCounts{RequestLogs: 2, UsageEvents: 1, OutboxRows: 0}, 15*time.Second)
	assertLatestRuntimeAttemptCounts(t, harness.conn, profileID, 2, 2)
	assertLatestRerouteEvidence(t, harness, profileID, []string{"initial:0", "failover:0"}, "")
	var metadataOnly int
	err := harness.conn.QueryRow(t.Context(), `SELECT count(*) FROM audit_logs WHERE profile_id = $1 AND model_id = $2
		AND request_body IS NULL AND response_body IS NULL AND upstream_status_code IS NULL
		AND request_body_capture_status = 'not_requested' AND response_body_capture_status = 'not_requested'`,
		profileID, route.publicModelID).Scan(&metadataOnly)
	if err != nil || metadataOnly != 2 {
		t.Fatalf("expected two metadata-only audits without upstream responses, got %d: %v", metadataOnly, err)
	}
	assertLatestRuntimeAttribution(t, harness.conn, profileID, runtimeAttributionExpectation{
		State:        "none",
		AuthEnforced: false,
	})
}

package runtimetest

import (
	"net/http"
	"testing"
	"time"

	loadbalancedomain "github.com/coachpo/prism/backend/internal/domain/loadbalance"
)

func TestRuntimeAdmissionUsesLocalStateOnly(t *testing.T) {
	harness := newRuntimePhase0Harness(t)
	profileID := harness.activeProfileID(t)
	suffix := randomSuffix()
	publicModelID := "phase2-admission-public-" + suffix
	targetModelID := "phase2-admission-target-" + suffix
	strategyID := harness.seedLegacyStrategy(t, profileID, "phase2-admission-"+suffix, "round-robin")
	targetModelConfigID := harness.seedModel(t, profileID, "openai", targetModelID, "native", &strategyID)
	publicModelConfigID := harness.seedModel(t, profileID, "openai", publicModelID, "proxy", nil)
	harness.seedProxyTarget(t, publicModelConfigID, targetModelConfigID)
	rejectedEndpointID := harness.seedEndpoint(t, profileID, "phase2-admission-rejected-"+suffix, harness.upstream.baseURL("/phase2/admission/rejected"), "phase2-admission-rejected-key")
	eligibleEndpointID := harness.seedEndpoint(t, profileID, "phase2-admission-eligible-"+suffix, harness.upstream.baseURL("/phase2/admission/eligible"), "phase2-admission-eligible-key")
	rejectedConnectionID := harness.seedConnection(t, profileID, targetModelConfigID, rejectedEndpointID, "phase2-admission-rejected-connection-"+suffix, nil, nil, 0)
	_ = harness.seedConnection(t, profileID, targetModelConfigID, eligibleEndpointID, "phase2-admission-eligible-connection-"+suffix, nil, nil, 1)
	qpsLimit := 1
	harness.updateConnectionAdmissionLimits(t, rejectedConnectionID, &qpsLimit, nil, nil)
	windowStartedAt := time.Now().UTC()
	harness.runtimeService.RuntimeState().SeedConnectionState(profileID, targetModelConfigID, rejectedConnectionID, loadbalancedomain.RuntimeConnectionState{
		ConnectionID:       rejectedConnectionID,
		BanMode:            "off",
		WindowStartedAt:    &windowStartedAt,
		WindowRequestCount: 1,
	}, windowStartedAt, windowStartedAt)

	response, snapshot := harness.captureJSONRequest(t, http.MethodPost, "/v1/chat/completions", map[string]any{
		"messages": []map[string]any{{"role": "user", "content": "phase-2 local admission"}},
		"model":    publicModelID,
	}, nil)
	assertStatus(t, response, http.StatusOK)
	snapshot.assertExcludesCategory(t, runtimeSQLCategoryRuntimeStateTables)
	if upstreamRequest := harness.upstream.lastRequest(t); upstreamRequest.Path != "/phase2/admission/eligible/v1/chat/completions" {
		t.Fatalf("expected runtime to skip the qps-exhausted connection via local state, got %s", upstreamRequest.Path)
	}
}

func TestRuntimeRoundRobinUsesLocalCursorOnly(t *testing.T) {
	harness := newRuntimePhase0Harness(t)
	route := seedSelectorRoute(t, harness.runtimeHarness, selectorRouteSeed{
		profileID: harness.activeProfileID(t), apiFamily: "gemini", prefix: "phase2-rotation", strategyType: "round-robin",
		endpoints: []selectorEndpointSeed{
			{label: "first", baseURL: harness.upstream.baseURL("/first"), priority: 0},
			{label: "second", baseURL: harness.upstream.baseURL("/second"), priority: 1},
		},
	})
	requestBody := runtimePhase0GeminiRequest("phase-2 local round robin")
	for _, action := range []string{"generateContent", "streamGenerateContent", "countTokens"} {
		t.Run(action, func(t *testing.T) {
			path := "/v1beta/models/" + route.publicModelID + ":" + action
			for _, prefix := range []string{"/first", "/second"} {
				response, snapshot := harness.captureJSONRequest(t, http.MethodPost, path, requestBody, nil)
				assertStatus(t, response, http.StatusOK)
				snapshot.assertExcludesCategory(t, runtimeSQLCategoryRoundRobinState)
				want := prefix + "/v1beta/models/" + route.targetModelID + ":" + action
				if got := harness.upstream.lastRequest(t).Path; got != want {
					t.Errorf("upstream path = %q, want %q", got, want)
				}
			}
		})
	}
}

func TestRuntimeCircuitRecoveryUsesLocalStateOnly(t *testing.T) {
	harness := newRuntimePhase0Harness(t)
	profileID := harness.activeProfileID(t)
	suffix := randomSuffix()
	publicModelID := "phase2-circuit-public-" + suffix
	targetModelID := "phase2-circuit-target-" + suffix
	strategyID := harness.seedLegacyStrategy(t, profileID, "phase2-circuit-"+suffix, "fill-first")
	targetModelConfigID := harness.seedModel(t, profileID, "openai", targetModelID, "native", &strategyID)
	publicModelConfigID := harness.seedModel(t, profileID, "openai", publicModelID, "proxy", nil)
	harness.seedProxyTarget(t, publicModelConfigID, targetModelConfigID)
	endpointID := harness.seedEndpoint(t, profileID, "phase2-circuit-endpoint-"+suffix, harness.upstream.baseURL("/phase2/circuit/recovery"), "phase2-circuit-key")
	connectionID := harness.seedConnection(t, profileID, targetModelConfigID, endpointID, "phase2-circuit-connection-"+suffix, nil, nil, 0)
	probeEligibleAt := time.Now().UTC().Add(-1 * time.Minute)
	priorFailureKind := "transient_http"
	harness.runtimeService.RuntimeState().SeedConnectionState(profileID, targetModelConfigID, connectionID, loadbalancedomain.RuntimeConnectionState{
		ConnectionID:            connectionID,
		CycleRetryAttempts:      1,
		CumulativeRetryAttempts: 1,
		LastFailureKind:         &priorFailureKind,
		LastRetryDelayMS:        60_000,
		BanMode:                 "off",
		NextRetryAt:             &probeEligibleAt,
	}, probeEligibleAt, probeEligibleAt)

	response, snapshot := harness.captureJSONRequest(t, http.MethodPost, "/v1/chat/completions", map[string]any{
		"messages": []map[string]any{{"role": "user", "content": "phase-2 local circuit recovery"}},
		"model":    publicModelID,
	}, nil)
	assertStatus(t, response, http.StatusOK)
	snapshot.assertExcludesCategory(t, runtimeSQLCategoryRuntimeStateTables)
	state, ok := harness.runtimeService.RuntimeState().SnapshotConnectionState(profileID, connectionID)
	if !ok || state.CycleRetryAttempts != 0 || state.CumulativeRetryAttempts != 0 || state.NextRetryAt != nil {
		t.Fatalf("expected success to recover local retry state, got %+v ok=%t", state, ok)
	}
}

package runtimetest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestProxyExecutionParity(t *testing.T) {
	harness := newRuntimeHarness(t)
	activeProfileID := harness.activeProfileID(t)
	suffix := randomSuffix()
	openAIRoute := harness.seedProxyRoute(t, runtimeRouteSeed{
		ProfileID:       activeProfileID,
		APIFamily:       "openai",
		PublicModelID:   "proxy-openai-" + suffix,
		TargetModelID:   "native-openai-" + suffix,
		EndpointBaseURL: harness.upstream.baseURL("/parity/openai"),
		EndpointAPIKey:  "openai-upstream-key",
	})
	geminiRoute := harness.seedProxyRoute(t, runtimeRouteSeed{
		ProfileID:       activeProfileID,
		APIFamily:       "gemini",
		PublicModelID:   "proxy-gemini-" + suffix,
		TargetModelID:   "native-gemini-" + suffix,
		EndpointBaseURL: harness.upstream.baseURL("/parity/gemini"),
		EndpointAPIKey:  "gemini-upstream-key",
	})

	harness.upstream.clear()
	// Schema property order steers OpenAI Structured Outputs, so the model
	// rewrite must forward every other member verbatim.
	responseFormat := `{"type":"json_schema","json_schema":{"name":"r","schema":{"type":"object","properties":{"reasoning":{"type":"string"},"answer":{"type":"string"}}}}}`
	openAIResponse := harness.requestJSON(
		t,
		http.MethodPost,
		"/v1/chat/completions?trace=1",
		json.RawMessage(`{"model":"`+openAIRoute.PublicModelID+`","messages":[{"role":"user","content":"proxy parity"}],"seed":9007199254740993,"response_format":`+responseFormat+`}`),
		nil,
	)
	assertStatus(t, openAIResponse, http.StatusOK)
	assertResponseField(t, openAIResponse, "id", "chatcmpl-smoke")

	geminiResponse := harness.requestJSON(
		t,
		http.MethodPost,
		fmt.Sprintf("/v1beta/models/%s:generateContent?alt=sse", geminiRoute.PublicModelID),
		map[string]any{
			"contents": []map[string]any{{
				"role":  "user",
				"parts": []map[string]any{{"text": "proxy parity"}},
			}},
		},
		nil,
	)
	assertStatus(t, geminiResponse, http.StatusOK)
	assertResponseField(t, geminiResponse, "responseId", "gemini-smoke")

	requests := harness.upstream.requestsSnapshot()
	if len(requests) != 2 {
		t.Fatalf("expected 2 upstream requests, got %d", len(requests))
	}
	if requests[0].Path != "/parity/openai/v1/chat/completions" || requests[0].Query != "trace=1" {
		t.Fatalf("unexpected OpenAI upstream target: %+v", requests[0])
	}
	if requestModelID(t, requests[0].Body) != openAIRoute.TargetModelID {
		t.Fatalf("expected OpenAI upstream model rewrite to %q, got %q", openAIRoute.TargetModelID, requestModelID(t, requests[0].Body))
	}
	for _, verbatim := range []string{`"response_format":` + responseFormat, `"seed":9007199254740993`} {
		if !strings.Contains(string(requests[0].Body), verbatim) {
			t.Fatalf("expected the upstream body to keep %s verbatim, got %s", verbatim, requests[0].Body)
		}
	}
	if requests[0].Headers.Get("Authorization") != "Bearer "+openAIRoute.EndpointAPIKey {
		t.Fatalf("expected OpenAI auth header, got %q", requests[0].Headers.Get("Authorization"))
	}
	wantGeminiPath := fmt.Sprintf("/parity/gemini/v1beta/models/%s:generateContent", geminiRoute.TargetModelID)
	if requests[1].Path != wantGeminiPath || requests[1].Query != "alt=sse" {
		t.Fatalf("unexpected Gemini upstream target: %+v", requests[1])
	}
	if requests[1].Headers.Get("Authorization") != "Bearer "+geminiRoute.EndpointAPIKey {
		t.Fatalf("expected Gemini auth header, got %q", requests[1].Headers.Get("Authorization"))
	}
}

func TestGeminiConnectionAuthFollowsManagementWrites(t *testing.T) {
	h := newRuntimeHarness(t)
	profileID := h.activeProfileID(t)
	strategyID := h.seedLegacyStrategy(t, profileID, "native-gemini", "fill-first")
	key := testEndpointCredential("gemini")
	endpointID := h.seedEndpoint(t, profileID, "Gemini", h.upstream.baseURL("/native"), key)
	created := h.requestJSON(t, http.MethodPost, "/api/models", map[string]any{
		"api_family": "gemini", "model_id": "entry", "loadbalance_strategy_id": strategyID, "direct_request_enabled": true,
		"initial_terminal_target": map[string]any{"endpoint_id": endpointID, "auth_type": "gemini_api_key", "upstream_model_id": "provider-model"},
	}, runtimeModelHeader(profileID))
	assertStatus(t, created, http.StatusCreated)
	var payload struct {
		Model struct {
			ID      int `json:"id"`
			Targets []struct {
				Connection struct {
					ID int `json:"id"`
				} `json:"connection"`
			} `json:"access_targets"`
		} `json:"model"`
	}
	decodeJSONResponse(t, created, &payload)
	if len(payload.Model.Targets) != 1 {
		t.Fatal("expected exactly one initial target")
	}
	path := fmt.Sprintf("/api/models/%d/connections/%d", payload.Model.ID, payload.Model.Targets[0].Connection.ID)
	check := func(auth, apiKey string) {
		t.Helper()
		r := h.requestJSON(t, http.MethodPost, "/v1beta/models/entry:generateContent", runtimePhase0GeminiRequest("check"), nil)
		assertStatus(t, r, http.StatusOK)
		assertResponseField(t, r, "responseId", "gemini-smoke")
		req := h.upstream.lastRequest(t)
		if req.Path != "/native/v1beta/models/provider-model:generateContent" || req.Headers.Get("Authorization") != auth || req.Headers.Get("X-Goog-Api-Key") != apiKey {
			t.Fatal("published Gemini connection did not use the selected authentication and provider model")
		}
	}
	check("", key)
	assertStatus(t, h.requestJSON(t, http.MethodPatch, path, map[string]string{"auth_type": "unknown"}, runtimeModelHeader(profileID)), http.StatusUnprocessableEntity)
	check("", key)
	assertStatus(t, h.requestJSON(t, http.MethodPatch, path, map[string]string{"auth_type": "gemini"}, runtimeModelHeader(profileID)), http.StatusOK)
	check("Bearer "+key, "")
}

func TestRuntimeHeaderBlocklistMerge(t *testing.T) {
	harness := newRuntimeHarness(t)
	activeProfileID := harness.activeProfileID(t)
	suffix := randomSuffix()
	allowedHeaderValue := "allowed-custom-header"
	anthropicRoute := harness.seedProxyRoute(t, runtimeRouteSeed{
		ProfileID:       activeProfileID,
		APIFamily:       "anthropic",
		PublicModelID:   "proxy-anthropic-" + suffix,
		TargetModelID:   "native-anthropic-" + suffix,
		EndpointBaseURL: harness.upstream.baseURL("/headers/anthropic"),
		EndpointAPIKey:  "anthropic-upstream-key",
		CustomHeaders: map[string]any{
			"anthropic-version": "bad-version",
			"x-api-key":         "bad-upstream-key",
			"x-request-id":      "blocked-after-merge",
			"x-allow-smoke":     allowedHeaderValue,
			"user-agent":        "declared-by-connection/1.0",
		},
	})
	harness.seedProfileHeaderBlocklistRule(t, activeProfileID, "Block anthropic version", "exact", "anthropic-version")
	harness.seedProfileHeaderBlocklistRule(t, activeProfileID, "Block anthropic auth", "exact", "x-api-key")

	harness.upstream.clear()
	response := harness.requestJSON(
		t,
		http.MethodPost,
		"/v1/messages",
		anthropicMessagesBody(anthropicRoute.PublicModelID, "header merge", 1),
		map[string]string{
			"User-Agent":    "claude-cli/2.1.109 (external, cli)",
			"X-Client-Kept": "runtime-ok",
			"X-Request-Id":  "blocked-before-merge",
		},
	)
	assertStatus(t, response, http.StatusOK)
	upstreamRequest := harness.upstream.lastRequest(t)
	if upstreamRequest.Path != "/headers/anthropic/v1/messages" {
		t.Fatalf("expected anthropic upstream path, got %s", upstreamRequest.Path)
	}
	if upstreamRequest.Headers.Get("x-api-key") != anthropicRoute.EndpointAPIKey {
		t.Fatalf("expected protected upstream x-api-key header, got %q", upstreamRequest.Headers.Get("x-api-key"))
	}
	if upstreamRequest.Headers.Get("anthropic-version") != "2023-06-01" {
		t.Fatalf("expected protected upstream anthropic-version header, got %q", upstreamRequest.Headers.Get("anthropic-version"))
	}
	if upstreamRequest.Headers.Get("X-Allow-Smoke") != allowedHeaderValue {
		t.Fatalf("expected allowed custom header, got %q", upstreamRequest.Headers.Get("X-Allow-Smoke"))
	}
	// A client header nobody blocked reaches the upstream as sent. Forwarding is
	// a blocklist: the upstream should see the request the caller actually made,
	// because a request pared down to a few protocol headers is itself the
	// signal that a gateway is in the path. What an operator does not want
	// forwarded is named in the Header Blocklist — X-Request-Id below.
	if upstreamRequest.Headers.Get("X-Client-Kept") != "runtime-ok" {
		t.Fatalf("expected an unblocked client header to be forwarded, got %q", upstreamRequest.Headers.Get("X-Client-Kept"))
	}
	// custom_headers still wins over the forwarded value: this connection pinned
	// a User-Agent, so every caller reaches this upstream under that one string
	// regardless of what they sent.
	if got := upstreamRequest.Headers.Get("User-Agent"); got != "declared-by-connection/1.0" {
		t.Fatalf("expected the connection-declared User-Agent to override the caller's, got %q", got)
	}
	if upstreamRequest.Headers.Get("X-Request-Id") != "" {
		t.Fatalf("expected blocked request id header to be removed, got %q", upstreamRequest.Headers.Get("X-Request-Id"))
	}
}

func TestRuntimeUserAgentRuleMerge(t *testing.T) {
	harness := newRuntimeHarness(t)
	activeProfileID := harness.activeProfileID(t)
	suffix := randomSuffix()
	callerUserAgent := "claude-cli/2.1.109 (external, cli)"
	route := harness.seedProxyRoute(t, runtimeRouteSeed{
		ProfileID:       activeProfileID,
		APIFamily:       "openai",
		PublicModelID:   "proxy-ua-" + suffix,
		TargetModelID:   "native-ua-" + suffix,
		EndpointBaseURL: harness.upstream.baseURL("/user-agent/openai"),
		EndpointAPIKey:  "user-agent-upstream-key",
	})

	harness.upstream.clear()
	firstResponse := harness.requestJSON(
		t,
		http.MethodPost,
		"/v1/chat/completions",
		chatCompletionsBody(route.PublicModelID, "caller user agent"),
		map[string]string{"User-Agent": callerUserAgent},
	)
	assertStatus(t, firstResponse, http.StatusOK)
	// With nothing declared on the connection the caller's own User-Agent goes
	// through untouched. Withholding it used to be the rule and was a negative
	// trade: an empty User-Agent announces a proxy more loudly than any real
	// client string does.
	if firstUpstreamUA := harness.upstream.lastRequest(t).Headers.Get("User-Agent"); firstUpstreamUA != callerUserAgent {
		t.Fatalf("expected the caller user-agent to be forwarded, got %q", firstUpstreamUA)
	}

	harness.updateConnectionCustomHeaders(t, route.ConnectionID, map[string]any{"User-Agent": "Prism Custom Agent/1.0"})
	harness.upstream.clear()
	secondResponse := harness.requestJSON(
		t,
		http.MethodPost,
		"/v1/chat/completions",
		chatCompletionsBody(route.PublicModelID, "custom user agent"),
		map[string]string{"User-Agent": callerUserAgent},
	)
	assertStatus(t, secondResponse, http.StatusOK)
	if secondUpstreamUA := harness.upstream.lastRequest(t).Headers.Get("User-Agent"); secondUpstreamUA != "Prism Custom Agent/1.0" {
		t.Fatalf("expected custom user-agent override, got %q", secondUpstreamUA)
	}

	harness.seedProfileHeaderBlocklistRule(t, activeProfileID, "Block user agent", "exact", "user-agent")
	harness.upstream.clear()
	thirdResponse := harness.requestJSON(
		t,
		http.MethodPost,
		"/v1/chat/completions",
		chatCompletionsBody(route.PublicModelID, "blocked user agent"),
		map[string]string{"User-Agent": callerUserAgent},
	)
	assertStatus(t, thirdResponse, http.StatusOK)
	// A blocklist rule outranks both the caller's header and the connection's
	// custom_headers override, and the empty-User-Agent fallback then applies
	// so net/http cannot substitute its Go-http-client default.
	if blockedUA := harness.upstream.lastRequest(t).Headers.Get("User-Agent"); blockedUA != "" {
		t.Fatalf("expected blocklisted user-agent to be removed, got %q", blockedUA)
	}
	waitForRuntimeTelemetryCounts(t, harness.conn, activeProfileID, runtimeTelemetryCounts{RequestLogs: 3, UsageEvents: 3}, 5*time.Second)
	for response, want := range map[*http.Response]string{firstResponse: callerUserAgent, secondResponse: "Prism Custom Agent/1.0", thirdResponse: ""} {
		var caller string
		var upstream *string
		err := harness.conn.QueryRow(t.Context(), `SELECT caller_user_agent, upstream_user_agent FROM request_logs WHERE profile_id = $1 AND ingress_request_id = $2`,
			activeProfileID, response.Header.Get("X-Prism-Ingress-Request-Id")).Scan(&caller, &upstream)
		if err != nil || caller != callerUserAgent || (want == "") != (upstream == nil) || (upstream != nil && *upstream != want) {
			t.Fatalf("caller or upstream user-agent attribution disagrees with forwarded request (expected upstream %q, err %v)", want, err)
		}
	}
}

package runtimetest

import (
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coachpo/prism/backend/internal/platform/bodylimits"
)

func TestAuditGeminiInterruptedUploadLimit(t *testing.T) {
	h := newRuntimeHarness(t)
	profileID := h.activeProfileID(t)
	seedRuntimeAuditFamilySetting(t, h, profileID, "gemini", true, true)
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
	}))
	defer server.Close()
	route := h.seedProxyRoute(t, runtimeRouteSeed{ProfileID: profileID, APIFamily: "gemini", PublicModelID: "entry",
		TargetModelID: "target", EndpointBaseURL: server.URL, EndpointAPIKey: "audit-test"})
	const limit = bodylimits.RuntimeJSONRequestBodyLimitBytes
	req, err := http.NewRequest(http.MethodPost, h.url+"/v1beta/models/entry:streamGenerateContent", &oversizedRuntimeBodyReader{remaining: limit + 1})
	if err != nil {
		t.Fatal(err)
	}
	response, err := h.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	assertOversizedRuntimeResponse(t, response, limit)
	waitForRuntimeTelemetryCounts(t, h.conn, profileID, runtimeTelemetryCounts{RequestLogs: 1, UsageEvents: 1}, 5*time.Second)
	_, detail := readRuntimeAuditDetail(t, h, profileID, route.ConnectionID)
	if detail["upstream_status_code"] != nil || detail["response_body_stored"] != false || detail["request_body_capture_end_state"] != "read_error" {
		t.Error("the interrupted upload must not acquire an upstream status or response")
	}
	var status int
	var code string
	if err := h.conn.QueryRow(t.Context(), `SELECT status_code, final_error_code FROM usage_request_events WHERE profile_id = $1`, profileID).Scan(&status, &code); err != nil || status != 413 || code != "request_body_too_large" {
		t.Errorf("unexpected final usage status=%d code=%q err=%v", status, code, err)
	}
}

func TestAuditBinaryBodiesRoundTripVerbatim(t *testing.T) {
	for _, test := range []struct{ name, request, response, encoding string }{
		{"NUL", "request\x00body", "response\x00body", "utf8"},
		{"non-UTF8", "request\xff", "response\xe4\xb8", "binary"},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := newRuntimeHarness(t)
			profileID := h.activeProfileID(t)
			seedRuntimeAuditFamilySetting(t, h, profileID, "gemini", true, true)
			upstream := newRouteMatrixUpstream(t, "application/octet-stream", []byte(test.response))
			route := h.seedProxyRoute(t, runtimeRouteSeed{
				ProfileID: profileID, APIFamily: "gemini", PublicModelID: "entry", TargetModelID: "target",
				EndpointBaseURL: upstream.baseURL("/audit"), EndpointAPIKey: "audit-test",
			})
			result := performRuntimeRawRequest(t, h, http.MethodPost, "/v1beta/models/"+route.PublicModelID+":streamGenerateContent", []byte(test.request), "application/octet-stream")
			assertStatus(t, result, http.StatusOK)
			reply, err := io.ReadAll(result.Body)
			if err != nil || string(reply) != test.response || string(upstream.lastRequest(t).Body) != test.request {
				t.Fatalf("audit changed passthrough bytes: %v", err)
			}
			waitForRuntimeTelemetryCounts(t, h.conn, profileID, runtimeTelemetryCounts{RequestLogs: 1, UsageEvents: 1}, 5*time.Second)
			path, detail := readRuntimeAuditDetail(t, h, profileID, route.ConnectionID)
			for direction, want := range map[string]string{"request": test.request, "response": test.response} {
				if got := detail[direction+"_body_encoding"]; got != test.encoding {
					t.Errorf("%s encoding = %v, want %s", direction, got, test.encoding)
				}
				if detail[direction+"_body_base64"] != base64.StdEncoding.EncodeToString([]byte(want)) {
					t.Errorf("audit detail changed %s bytes", direction)
				}
				raw := h.requestJSON(t, http.MethodGet, path+"/body/"+direction, nil, nil)
				assertStatus(t, raw, http.StatusOK)
				body, err := io.ReadAll(raw.Body)
				if err != nil || string(body) != want {
					t.Errorf("raw %s download changed after materialization: bytes=%d err=%v", direction, len(body), err)
				}
			}
		})
	}
}

func TestAuditImageCountersDescribeCaptureBeforeRedaction(t *testing.T) {
	for _, test := range []struct{ name, response string }{
		{"small", `{"data":[{"b64_json":"AA=="}]}`},
		{"large", `{"data":[{"b64_json":"` + strings.Repeat("QUJD", 128) + `"}]}`},
		{"whitespace", "  "},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := newRuntimeHarness(t)
			profileID := h.activeProfileID(t)
			seedRuntimeAuditFamilySetting(t, h, profileID, "openai", true, true)
			upstream := newRouteMatrixUpstream(t, "application/json", []byte(test.response))
			route := h.seedProxyRoute(t, runtimeRouteSeed{
				ProfileID: profileID, APIFamily: "openai", PublicModelID: "entry", TargetModelID: "target",
				EndpointBaseURL: upstream.baseURL("/audit"), EndpointAPIKey: "audit-test", OpenAIImageOperations: runtimeStringPtr("edits"),
			})
			result := h.requestJSON(t, http.MethodPost, "/v1/images/edits", map[string]string{
				"model": route.PublicModelID, "image": strings.Repeat("UVdF", 128),
			}, nil)
			assertStatus(t, result, http.StatusOK)
			if raw, err := io.ReadAll(result.Body); err != nil || string(raw) != test.response {
				t.Fatalf("image response changed: %v", err)
			}
			waitForRuntimeTelemetryCounts(t, h.conn, profileID, runtimeTelemetryCounts{RequestLogs: 1, UsageEvents: 1}, 5*time.Second)
			_, detail := readRuntimeAuditDetail(t, h, profileID, route.ConnectionID)
			for direction, size := range map[string]int{"request": len(upstream.lastRequest(t).Body), "response": len(test.response)} {
				key := direction + "_body_"
				if direction == "response" && strings.TrimSpace(test.response) == "" {
					if detail[key+"bytes_observed"] != float64(size) || detail[key+"bytes_stored"] != float64(0) ||
						detail[key+"capture_status"] != "metadata_only" || detail[key+"base64"] != nil || detail[key+"truncated"] != false {
						t.Error("empty redaction must retain only capture metadata")
					}
					continue
				}
				if detail[key+"bytes_observed"] != float64(size) || detail[key+"bytes_stored"] != float64(size) || detail[key+"truncated"] != false {
					t.Errorf("%s bytes observed=%v stored=%v truncated=%v; wire length=%d", direction, detail[key+"bytes_observed"], detail[key+"bytes_stored"], detail[key+"truncated"], size)
				}
				encoded, _ := detail[key+"base64"].(string)
				body, err := base64.StdEncoding.DecodeString(encoded)
				if err != nil || !bytes.Contains(body, []byte("[redacted image bytes]")) ||
					bytes.Contains(body, []byte("UVdF")) || bytes.Contains(body, []byte("QUJD")) || bytes.Contains(body, []byte("AA==")) {
					t.Errorf("unsafe or malformed %s image audit", direction)
				}
			}
		})
	}
}

func readRuntimeAuditDetail(t *testing.T, h *runtimeHarness, profileID, connectionID int) (string, map[string]any) {
	t.Helper()
	var id string
	if err := h.conn.QueryRow(t.Context(), `SELECT id::text FROM audit_logs WHERE profile_id = $1 AND connection_id = $2`, profileID, connectionID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	path := "/api/audit/logs/" + id
	response := h.requestJSON(t, http.MethodGet, path, nil, nil)
	assertStatus(t, response, http.StatusOK)
	var detail map[string]any
	decodeJSONResponse(t, response, &detail)
	return path, detail
}

// Audit bodies land in bytea columns, so they must be bound as raw bytes.
// Binding them as text makes PostgreSQL parse the body as a bytea input
// literal: a backslash starts an escape sequence, so any JSON carrying \n,
// \" or \uXXXX fails with 22P02 and head-of-line blocks the telemetry outbox,
// while a body that happens to contain no backslash is stored
// escape-interpreted rather than verbatim.
func TestAuditBodiesWithBackslashesRoundTripVerbatim(t *testing.T) {
	// Every backslash form a real upstream emits: an escaped quote, a newline
	// escape, a unicode escape, and a literal backslash pair.
	upstreamBody := []byte(`{"created":1713833628,"choices":[{"message":{"role":"assistant",` +
		`"content":"line one\nline two \"quoted\" \u4e2d\u6587 path C:\\tmp\\file"}}],` +
		`"usage":{"prompt_tokens":11,"completion_tokens":41,"total_tokens":52}}`)

	harness := newRuntimeHarness(t)
	profileID := harness.activeProfileID(t)
	seedRuntimeAuditFamilySetting(t, harness, profileID, "openai", true, true)

	upstream := newRouteMatrixUpstream(t, "application/json", upstreamBody)
	route := harness.seedProxyRoute(t, runtimeRouteSeed{
		ProfileID:       profileID,
		APIFamily:       "openai",
		PublicModelID:   "audit-bytea-public-" + randomSuffix(),
		TargetModelID:   "audit-bytea-target-" + randomSuffix(),
		EndpointBaseURL: upstream.baseURL("/audit-bytea"),
		EndpointAPIKey:  "audit-bytea-key",
	})

	requestPayload := map[string]any{
		"model":    route.PublicModelID,
		"messages": []map[string]any{{"role": "user", "content": "tab\tand \"quotes\" and \\ backslash"}},
	}
	response := harness.requestJSON(t, http.MethodPost, "/v1/chat/completions", requestPayload, nil)
	assertStatus(t, response, http.StatusOK)

	// The audit row only exists once materialization succeeded. Before the
	// fix the outbox retries forever, so this is where the bug surfaces.
	waitForRuntimeTelemetryCounts(t, harness.conn, profileID, runtimeTelemetryCounts{
		RequestLogs: 1,
		UsageEvents: 1,
		OutboxRows:  0,
	}, 15*time.Second)

	var storedRequestBody, storedResponseBody []byte
	if err := harness.conn.QueryRow(
		context.Background(),
		`SELECT COALESCE(request_body, ''::bytea), COALESCE(response_body, ''::bytea)
		   FROM audit_logs WHERE profile_id = $1 ORDER BY id DESC LIMIT 1`,
		profileID,
	).Scan(&storedRequestBody, &storedResponseBody); err != nil {
		t.Fatalf("read audited bodies: %v", err)
	}

	if !bytes.Equal(storedResponseBody, upstreamBody) {
		t.Fatalf("audited response body was not stored verbatim\n want: %s\n  got: %s", upstreamBody, storedResponseBody)
	}

	// The request body is re-serialized on the way out, so assert the escape
	// that actually distinguishes verbatim bytes from escape-interpreted ones.
	if !bytes.Contains(storedRequestBody, []byte(`\\`)) {
		t.Fatalf("audited request body lost its literal backslash escape, got: %s", storedRequestBody)
	}
	if !bytes.Contains(storedRequestBody, []byte(`\"quotes\"`)) {
		t.Fatalf("audited request body lost its escaped quotes, got: %s", storedRequestBody)
	}
}

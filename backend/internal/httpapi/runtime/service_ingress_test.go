package runtime

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coachpo/prism/backend/internal/domain/loadbalance"
	"github.com/coachpo/prism/backend/internal/platform/bodylimits"
	"github.com/coachpo/prism/backend/internal/profiledomain"
)

type ingressTrackingBody struct {
	reader     *strings.Reader
	readCount  int
	closeCount int
	onRead     func()
}

func newIngressTrackingBody(payload string) *ingressTrackingBody {
	return &ingressTrackingBody{reader: strings.NewReader(payload)}
}

func (body *ingressTrackingBody) Read(payload []byte) (int, error) {
	body.readCount++
	if body.readCount == 1 && body.onRead != nil {
		body.onRead()
	}
	return body.reader.Read(payload)
}

func (body *ingressTrackingBody) Close() error {
	body.closeCount++
	return nil
}

type ingressRoundTripRecorder struct {
	calls atomic.Int32
}

func (recorder *ingressRoundTripRecorder) RoundTrip(_ *http.Request) (*http.Response, error) {
	recorder.calls.Add(1)
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(`{"ok":true}`)),
	}, nil
}

func newIngressTestService(transport *ingressRoundTripRecorder, sideEffectSubmits *atomic.Int32) *Service {
	return &Service{
		staticRuntimeProxyConfig: RuntimeProxyConfigSnapshot{HTTPClient: &http.Client{Transport: transport}},
		now: func() time.Time {
			return time.Unix(1_700_000_000, 0).UTC()
		},
		runtimeSideEffects: NewRuntimeSideEffectManager(nil, RuntimeSideEffectOptions{Hooks: &RuntimeSideEffectHooks{
			AfterSubmit: func(RuntimeSideEffectSubmitResult) {
				sideEffectSubmits.Add(1)
			},
		}}),
	}
}

func TestHandleStreamingProxyRejectsUnsupportedRoutes(t *testing.T) {
	t.Run("supported route continues into planning path", func(t *testing.T) {
		transport := &ingressRoundTripRecorder{}
		sideEffectSubmits := &atomic.Int32{}
		service := newIngressTestService(transport, sideEffectSubmits)
		body := newIngressTrackingBody(`{"model":"gpt-4o","messages":[]}`)
		request := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
		request.Body = body

		response := performIngressRequest(service, request)

		assertRuntimeJSONError(t, response, http.StatusServiceUnavailable, "Runtime snapshot is unavailable. Retry later.")
		if body.readCount == 0 {
			t.Fatal("expected supported body-bound route to read the body before planning")
		}
		assertIngressNoProviderOrSideEffects(t, transport, sideEffectSubmits)
	})

	t.Run("OpenAI models list loads runtime snapshot without reading body", func(t *testing.T) {
		transport := &ingressRoundTripRecorder{}
		sideEffectSubmits := &atomic.Int32{}
		service := newIngressTestService(transport, sideEffectSubmits)
		body := newIngressTrackingBody(`{"ignored":true}`)
		request := httptest.NewRequest(http.MethodGet, "/v1/models", nil)
		request.Body = body

		response := performIngressRequest(service, request)

		assertRuntimeJSONError(t, response, http.StatusServiceUnavailable, "Runtime snapshot is unavailable. Retry later.")
		assertIngressRejectedBeforeBodyRead(t, body)
		assertIngressNoProviderOrSideEffects(t, transport, sideEffectSubmits)
	})

	tests := []struct {
		name string
		path string
	}{
		{name: "unknown OpenAI path", path: "/v1/files"},
		{name: "unsupported Gemini action", path: "/v1beta/models/gemini-2.5-pro:embedContent"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			transport := &ingressRoundTripRecorder{}
			sideEffectSubmits := &atomic.Int32{}
			service := newIngressTestService(transport, sideEffectSubmits)
			body := newIngressTrackingBody(`{"model":"gpt-4o"}`)
			request := httptest.NewRequest(http.MethodPost, test.path, nil)
			request.Body = body

			response := performIngressRequest(service, request)

			assertRuntimeJSONError(t, response, http.StatusNotFound, runtimeOperationNotFoundDetail)
			assertIngressRejectedBeforeBodyRead(t, body)
			assertIngressNoProviderOrSideEffects(t, transport, sideEffectSubmits)
		})
	}
}

func TestHandleStreamingProxyRejectsWrongMethod(t *testing.T) {
	tests := []struct {
		name      string
		method    string
		path      string
		wantAllow string
	}{
		{name: "OpenAI chat completions GET", method: http.MethodGet, path: "/v1/chat/completions", wantAllow: http.MethodPost},
		{name: "OpenAI models POST", method: http.MethodPost, path: "/v1/models", wantAllow: http.MethodGet},
		{name: "Gemini generateContent GET", method: http.MethodGet, path: "/v1beta/models/gemini-2.5-pro:generateContent", wantAllow: http.MethodPost},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			transport := &ingressRoundTripRecorder{}
			sideEffectSubmits := &atomic.Int32{}
			service := newIngressTestService(transport, sideEffectSubmits)
			body := newIngressTrackingBody(`{"model":"gpt-4o"}`)
			request := httptest.NewRequest(test.method, test.path, nil)
			request.Body = body

			response := performIngressRequest(service, request)

			assertRuntimeJSONError(t, response, http.StatusMethodNotAllowed, runtimeOperationMethodNotAllowedDetail)
			if allow := response.Header.Get("Allow"); allow != test.wantAllow {
				t.Fatalf("expected Allow header %q, got %q", test.wantAllow, allow)
			}
			assertIngressRejectedBeforeBodyRead(t, body)
			assertIngressNoProviderOrSideEffects(t, transport, sideEffectSubmits)
		})
	}
}

func TestHandleStreamingProxyRejectsOversizedRuntimeBodiesBeforePlanning(t *testing.T) {
	tests := []struct {
		name        string
		path        string
		contentType string
		limitBytes  int64
	}{
		{name: "OpenAI chat completions JSON", path: "/v1/chat/completions", contentType: "application/json", limitBytes: bodylimits.RuntimeJSONRequestBodyLimitBytes},
		{name: "OpenAI responses JSON", path: "/v1/responses", contentType: "application/json", limitBytes: bodylimits.RuntimeJSONRequestBodyLimitBytes},
		{name: "Gemini generateContent JSON", path: "/v1beta/models/gemini-2.5-pro:generateContent", contentType: "application/json", limitBytes: bodylimits.RuntimeJSONRequestBodyLimitBytes},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			transport := &ingressRoundTripRecorder{}
			sideEffectSubmits := &atomic.Int32{}
			service := newIngressTestService(transport, sideEffectSubmits)
			body := newIngressTrackingBody(`{"model":"gpt-4o"}`)
			request := httptest.NewRequest(http.MethodPost, test.path, nil)
			request.Header.Set("Content-Type", test.contentType)
			request.ContentLength = test.limitBytes + 1
			request.Body = body

			response := performIngressRequest(service, request)

			assertRuntimeBodyTooLarge(t, response, test.limitBytes)
			assertIngressRejectedBeforeBodyRead(t, body)
			assertIngressNoProviderOrSideEffects(t, transport, sideEffectSubmits)
		})
	}
}

func newGeminiIngressService(transport http.RoundTripper) *Service {
	service := newRequestPlanUnitService()
	service.staticRuntimeProxyConfig.HTTPClient = &http.Client{Transport: transport}
	service.cache = NewSharedCache()
	snapshot := newRequestPlanSnapshot(runtimeModelRecord{ID: 1, APIFamily: "gemini", ModelID: "entry"})
	terminal := snapshot.TerminalTargetsByID[1001]
	terminal.UpstreamAuth = &runtimeConnectionUpstreamAuthSnapshot{AuthHeader: "Authorization"}
	snapshot.TerminalTargetsByID[1001] = terminal
	service.cache.published.Store(&publishedRuntimeSnapshot{
		ActiveProfile:       profiledomain.Profile{ID: requestPlanTestProfileID},
		PlanningByProfileID: map[int]*planningSnapshot{requestPlanTestProfileID: snapshot},
	})
	return service
}

type uploadReaderTransport struct{}

func (uploadReaderTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	defer r.Body.Close()
	if _, err := io.Copy(io.Discard, r.Body); err != nil {
		return nil, err
	}
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: http.NoBody}, nil
}

func TestGeminiStreamOversizedChunkedUpload(t *testing.T) {
	service := newGeminiIngressService(uploadReaderTransport{})
	const limit = bodylimits.RuntimeJSONRequestBodyLimitBytes
	body := newIngressTrackingBody(strings.Repeat("x", int(limit)+1))
	request := httptest.NewRequest(http.MethodPost, "/v1beta/models/entry:streamGenerateContent", body)
	assertRuntimeBodyTooLarge(t, performIngressRequest(service, request), limit)
	state, ok := service.runtimeState.SnapshotConnectionState(requestPlanTestProfileID, 1001)
	if !ok || state.InFlightStream != 0 || state.LastFailureKind != nil || state.CumulativeRetryAttempts != 0 {
		t.Fatal("an oversized upload must release admission without penalizing the provider")
	}
}

func TestPathBoundRequestFreezesRouteBeforeReadingBody(t *testing.T) {
	transport := &ingressRoundTripRecorder{}
	service := newGeminiIngressService(transport)
	const path = "/v1beta/models/entry:generateContent"
	body := newIngressTrackingBody(`{"contents":[]}`)
	body.onRead = func() {
		service.cache.published.Store(&publishedRuntimeSnapshot{
			ActiveProfile:       profiledomain.Profile{ID: requestPlanTestProfileID},
			PlanningByProfileID: map[int]*planningSnapshot{requestPlanTestProfileID: newRequestPlanSnapshot()},
		})
	}
	response := performIngressRequest(service, httptest.NewRequest(http.MethodPost, path, body))
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK || transport.calls.Load() != 1 {
		t.Fatalf("in-flight request lost its snapshot: HTTP %d, launches %d", response.StatusCode, transport.calls.Load())
	}
	next := performIngressRequest(service, httptest.NewRequest(http.MethodPost, path, nil))
	assertRuntimeJSONError(t, next, http.StatusNotFound, "Model 'entry' not configured or disabled")
	if transport.calls.Load() != 1 {
		t.Fatal("new request did not use the refreshed snapshot")
	}
}

func TestPlannedTargetBannedBeforeLaunch(t *testing.T) {
	service := newRequestPlanUnitService()
	transport := &ingressRoundTripRecorder{}
	snapshot := newRequestPlanSnapshot(runtimeModelRecord{ID: 1, APIFamily: "openai", ModelID: "entry"})
	plan := mustBuildRequestPlanForTest(t, service, snapshot, "/v1/chat/completions", []byte(`{"model":"entry"}`), RuntimeProxyConfigSnapshot{HTTPClient: &http.Client{Transport: transport}})
	plan.TerminalAttempts[0].Connection.UpstreamAuth = &runtimeConnectionUpstreamAuthSnapshot{AuthHeader: "Authorization"}
	service.runtimeState.SeedConnectionState(plan.ProfileID, 1, 1001, loadbalance.RuntimeConnectionState{ConnectionID: 1001, BanMode: "until_reset"}, service.nowUTC(), service.nowUTC())
	recorder := httptest.NewRecorder()
	service.handlePlannedProxy(recorder, httptest.NewRequest(http.MethodPost, plan.EffectiveRequestPath, nil), plan, newBufferedRuntimeRequestBodySource(plan.UpstreamBody))
	assertRuntimeJSONError(t, recorder.Result(), http.StatusServiceUnavailable, "No eligible targets available for model 'entry'.")
	if transport.calls.Load() != 0 {
		t.Fatal("banned target received a request")
	}
}

func performIngressRequest(service *Service, request *http.Request) *http.Response {
	responseRecorder := httptest.NewRecorder()
	service.handleStreamingProxy(responseRecorder, request)
	return responseRecorder.Result()
}

func assertRuntimeJSONError(t *testing.T, response *http.Response, wantStatus int, wantDetail string) {
	t.Helper()
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != wantStatus {
		body, _ := io.ReadAll(response.Body)
		t.Fatalf("expected status %d, got %d with body %s", wantStatus, response.StatusCode, string(body))
	}
	if contentType := response.Header.Get("Content-Type"); contentType != "application/json; charset=utf-8" {
		t.Fatalf("expected JSON content type, got %q", contentType)
	}
	var payload struct {
		Detail string `json:"detail"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode runtime JSON error: %v", err)
	}
	if payload.Detail != wantDetail {
		t.Fatalf("expected detail %q, got %q", wantDetail, payload.Detail)
	}
}

func assertRuntimeBodyTooLarge(t *testing.T, response *http.Response, wantLimitBytes int64) {
	t.Helper()
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusRequestEntityTooLarge {
		body, _ := io.ReadAll(response.Body)
		t.Fatalf("expected status %d, got %d with body %s", http.StatusRequestEntityTooLarge, response.StatusCode, string(body))
	}
	if contentType := response.Header.Get("Content-Type"); contentType != "application/json; charset=utf-8" {
		t.Fatalf("expected JSON content type, got %q", contentType)
	}
	var payload struct {
		Error      string `json:"error"`
		LimitBytes int64  `json:"limit_bytes"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode body-too-large response: %v", err)
	}
	if payload.Error != bodylimits.RequestBodyTooLargeCode || payload.LimitBytes != wantLimitBytes {
		t.Fatalf("expected request_body_too_large limit %d, got %+v", wantLimitBytes, payload)
	}
}

func assertIngressRejectedBeforeBodyRead(t *testing.T, body *ingressTrackingBody) {
	t.Helper()
	if body.readCount != 0 {
		t.Fatalf("expected rejected ingress not to read request body, got %d reads", body.readCount)
	}
}

func assertIngressNoProviderOrSideEffects(t *testing.T, transport *ingressRoundTripRecorder, sideEffectSubmits *atomic.Int32) {
	t.Helper()
	if got := transport.calls.Load(); got != 0 {
		t.Fatalf("expected ingress not to call provider transport, got %d calls", got)
	}
	if got := sideEffectSubmits.Load(); got != 0 {
		t.Fatalf("expected ingress not to submit runtime side effects, got %d submissions", got)
	}
}

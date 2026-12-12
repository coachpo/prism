package runtime

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/coachpo/prism/backend/internal/profiledomain"
)

func TestRequestGenerationParamsObservingReadCloserFinishesOnEOF(t *testing.T) {
	observer := newGeminiGenerationParamsStreamingObserver()
	reader := &observedRequestBody{ReadCloser: io.NopCloser(strings.NewReader(`{"generationConfig":{"maxOutputTokens":42}}`)), generation: observer}
	_, err := io.Copy(io.Discard, reader)
	if err != nil {
		t.Fatalf("copy observed body: %v", err)
	}
	snapshot := observer.Snapshot()
	if snapshot.Status != requestGenerationParamsStatusComplete || snapshot.Params == nil || snapshot.Params.MaxOutputTokens == nil || *snapshot.Params.MaxOutputTokens != 42 {
		t.Fatalf("expected EOF to finalize observed generation params, got %+v", snapshot)
	}
}

func TestGeminiStreamAuditSnapshotsConsumedPrefix(t *testing.T) {
	service := newRequestPlanUnitService()
	service.cache = NewSharedCache()
	model := runtimeModelRecord{APIFamily: "gemini", ModelID: "entry", AuditEnabled: true, AuditCaptureBodies: true}
	service.cache.published.Store(&publishedRuntimeSnapshot{
		ActiveProfile:       profiledomain.Profile{ID: requestPlanTestProfileID},
		PlanningByProfileID: map[int]*planningSnapshot{requestPlanTestProfileID: newRequestPlanSnapshot(model)},
	})
	payload := `{"text":"` + strings.Repeat("x", auditBodyCapBytes) + `"}`
	request := httptest.NewRequest(http.MethodPost, "/v1beta/models/entry:streamGenerateContent", strings.NewReader(payload))
	request = request.WithContext(withRuntimeIngressContext(request.Context(), newRuntimeIngressContext(service.nowUTC())))
	plan, source, err := service.prepareProxyRequest(request, mustResolveRuntimeOperation(t, request.Method, request.URL.Path))
	if err != nil {
		t.Fatal(err)
	}
	reader, _, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	attempt := executionAttempt{LaunchOrdinal: 1, AuditEnabledAtRequest: true, AuditCaptureBodiesAtRequest: true}
	telemetry := runtimeTelemetryEnvelopeContext{attempts: []executionAttempt{attempt}}
	if _, err := io.CopyN(io.Discard, reader, 32); err != nil {
		t.Fatal(err)
	}
	early := buildRuntimeAuditLogRows(plan, request, telemetry)[0]
	if _, err := io.Copy(io.Discard, reader); err != nil {
		t.Fatal(err)
	}
	final := buildRuntimeAuditLogRows(plan, request, telemetry)[0]
	if early.RequestBody == nil || *early.RequestBody != payload[:32] || dereferenceString(early.RequestBodyCaptureEndState) != "unknown" {
		t.Error("an early response must not claim the upload has completed")
	}
	if final.RequestBody == nil || *final.RequestBody != payload[:auditBodyCapBytes] || *final.RequestBodyBytesObserved != int64(len(payload)) ||
		!final.RequestBodyTruncated || final.RequestBodyCaptureLimitReason != "body_cap" || dereferenceString(final.RequestBodyCaptureEndState) != "complete" {
		t.Error("the final audit must retain the bounded prefix and count the full request")
	}
}

func TestGeminiStreamAuditKeepsPartialReadError(t *testing.T) {
	audit := newBoundedAuditBuffer(true)
	partial := io.NopCloser(&errorAfterReader{payload: []byte("partial"), err: io.ErrUnexpectedEOF})
	source := newStreamingRuntimeRequestBodySource(partial, -1, newGeminiGenerationParamsStreamingObserver(), audit)
	reader, _, err := source.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	sent, err := io.ReadAll(reader)
	body, observed, end := audit.requestSnapshot(-1)
	if err != io.ErrUnexpectedEOF || string(sent) != "partial" || string(body) != "partial" || observed != 7 || end != "read_error" {
		t.Fatalf("interrupted upload: observed=%d end=%s err=%v", observed, end, err)
	}
	if _, _, err := source.Open(); err == nil {
		t.Fatal("an observed upload cannot be replayed")
	}
}

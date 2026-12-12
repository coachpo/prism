package runtime

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

var rejectedResponseTestAttempts = []runtimeTerminalAttempt{{Connection: runtimeConnection{ID: 1}}, {Connection: runtimeConnection{ID: 2}}}

func TestLaunchAfterRequestScopedRejectionIsReroute(t *testing.T) {
	cases := []struct {
		name    string
		outcome executionOutcome
		want    string
	}{
		{name: "request-scoped rejection", outcome: executionOutcome{Launched: true, RerouteEligible: true}, want: attemptTriggerReroute},
		{name: "target failure", outcome: executionOutcome{Launched: true, FailoverEligible: true}, want: attemptTriggerFailover},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			plan := requestPlan{TerminalAttempts: rejectedResponseTestAttempts}
			state := newRequestExecutionState(plan)
			test.outcome.Attempt = executionAttempt{Connection: rejectedResponseTestAttempts[0].Connection, LaunchOrdinal: 1, AttemptTrigger: attemptTriggerInitial}
			state.recordLaunchedAttempt(test.outcome)
			if got := state.nextLaunchTrigger(rejectedResponseTestAttempts[1]); got != test.want {
				t.Fatalf("next launch trigger = %q, want %q", got, test.want)
			}
		})
	}
}

func TestExhaustedIngressReturnsKeptRejection(t *testing.T) {
	plan := c1TelemetryPlan("reroute-model", 1)
	plan.TerminalAttempts = rejectedResponseTestAttempts
	service := &Service{now: func() time.Time { return plan.ReferenceNow.Add(2 * time.Second) }}
	request := httptest.NewRequest(http.MethodPost, plan.RuntimeOperation.PathTemplate, nil)
	envelope := `{"error":{"message":"image input is not supported","type":"invalid_request_error"}}`
	cases := []struct {
		name     string
		body     string
		wantKept bool
	}{
		{name: "complete rejection is returned", body: envelope, wantKept: true},
		{name: "oversized rejection falls back to the gateway failure", body: strings.Repeat("x", int(FailedResponseSampleBytes)+1)},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			state := newRequestExecutionState(plan)
			first := c1HTTPFailureAttempt(1, attemptTriggerInitial, "reject", 1, 11, http.StatusBadRequest, plan.ReferenceNow)
			first.AuditEnabledAtRequest, first.AuditCaptureBodiesAtRequest = true, true
			first.RequestBody = []byte(`{"model":"reject"}`)
			outcome := executionOutcome{
				TerminalAttempt: runtimeTerminalAttempt{Connection: first.Connection, AuditEnabledAtRequest: true, AuditCaptureBodiesRequest: true},
				Connection:      first.Connection, Launched: true, RerouteEligible: true,
				Response: &http.Response{StatusCode: http.StatusBadRequest, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(test.body))},
				Attempt:  first,
			}
			state.recordLaunchedAttempt(outcome)
			state.keepRejectedResponse(plan, outcome)
			second := c1TransportAttempt(2, attemptTriggerReroute, "unreachable", 2, 22, plan.ReferenceNow.Add(time.Second))
			second.AuditEnabledAtRequest, second.AuditCaptureBodiesAtRequest = true, true
			second.RequestBody = []byte(`{"model":"unreachable"}`)
			state.recordLaunchedAttempt(executionOutcome{Launched: true, Attempt: second})

			result, err := state.exhaustedResult(plan)
			if !test.wantKept {
				runtimeErr, ok := err.(*domainError)
				if !ok || runtimeErr.StatusCode != http.StatusBadGateway {
					t.Fatalf("expected the synthesized gateway failure, got result=%+v err=%v", result, err)
				}
				failure := service.buildRuntimeBudgetExhaustionTelemetryEnvelope(plan, result, request, plan.ReferenceNow, runtimeErr)
				if len(failure.AuditLogs) != 2 || dereferenceString(failure.AuditLogs[0].RequestBody) != string(first.RequestBody) ||
					dereferenceString(failure.AuditLogs[1].RequestBody) != string(second.RequestBody) {
					t.Fatal("both launched attempts must retain their own audited request")
				}
				if failure.AccountingEvent.AttemptNumber != 0 || failure.AuditLogs[1].UpstreamStatusCode != nil ||
					failure.AuditLogs[0].ResponseBodyStored || failure.AuditLogs[1].ResponseBodyStored {
					t.Fatal("a gateway failure must not invent a selected response")
				}
				return
			}
			if err != nil || result.Response.StatusCode != http.StatusBadRequest || result.WinnerOrdinal != 1 {
				t.Fatalf("expected the kept 400 as the ingress result, got result=%+v err=%v", result, err)
			}
			var body strings.Builder
			capture, err := proxyNonEventResponseAndCaptureByOperation(plan.RuntimeOperation, &body, result.Response.Body,
				result.Response.Header.Get("Content-Type"), service.nowUTC, result.AuditEnabledAtRequest && result.AuditCaptureBodiesAtRequest)
			if err != nil || body.String() != test.body || state.attempts[0].Diagnostics == nil {
				t.Fatalf("expected the upstream body and a safe diagnostic, got body=%q diagnostics=%+v err=%v", body.String(), state.attempts[0].Diagnostics, err)
			}
			kept := normalizeRuntimeTelemetryEnvelopeTimestamps(service.buildRuntimeTelemetryEnvelope(plan, result, request, plan.ReferenceNow, capture))
			if len(kept.AuditLogs) != 2 || dereferenceString(kept.AuditLogs[0].ResponseBody) != test.body || kept.AuditLogs[1].ResponseBodyStored {
				t.Error("only the retained rejection should own the response body")
			}
			if len(kept.RequestLogs) != 2 || kept.RequestLogs[0].CompletionDurationMS == nil || kept.RequestLogs[1].CompletionDurationMS != nil ||
				kept.RequestLogs[0].OutputRateState != "not_applicable" || kept.RequestLogs[1].OutputRateState != "" {
				t.Error("completion and delivery evidence must follow the retained rejection")
			}
			if len(kept.AccountingAttempts) != 2 || kept.AccountingEvent.AttemptNumber != 1 || !kept.AccountingAttempts[0].Final || kept.AccountingAttempts[1].Final {
				t.Error("accounting must identify the retained rejection as final")
			}
		})
	}
}

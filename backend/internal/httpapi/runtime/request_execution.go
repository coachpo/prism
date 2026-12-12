package runtime

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	gatewaycore "github.com/coachpo/prism/backend/internal/gateway/core"
)

const runtimeAdmissionExhaustedErrorCode = "admission_exhausted"

type executionAttempt struct {
	Connection                  runtimeConnection
	ResolvedTargetModelID       string
	RequestURL                  string
	RequestHeaders              map[string]string
	RequestBody                 []byte
	ResponseHeaders             http.Header
	StatusCode                  int
	ResponseTimeMS              int
	ResponseHeadersLatencyMS    int
	CompletedAt                 time.Time
	AuditEnabledAtRequest       bool
	AuditCaptureBodiesAtRequest bool
	UpstreamOperationName       string
	UpstreamRequestPath         string
	OperationTranslationMode    TranslationMode
	RequestGenerationParams     *requestGenerationParamsSnapshot

	// Attempt lifecycle (Observe SPEC §3.5): frozen at the launch site.
	LaunchOrdinal              int
	AttemptTrigger             string
	AttemptResult              string
	IsWinner                   bool
	AttemptDurationMS          int
	UpstreamRequestStarted     bool
	ResponseHeadersReceived    bool
	FirstBodyOrStreamEventSeen bool
	StreamOutcome              string
	StreamErrorKind            *string
	StreamErrorDetail          *string

	// Failure diagnostics: safe bounded projection. For intermediate
	// failover-eligible non-2xx responses, the sampler fills this asynchronously;
	// the telemetry sealer uses a generic fallback when the sampler has not
	// completed by sealing time.
	Diagnostics *attemptFailureDiagnostics
	Sampler     *failedResponseSampler
}

func (attempt executionAttempt) diagnosticsOrFallback(statusCode int) attemptFailureDiagnostics {
	if attempt.Diagnostics != nil {
		return *attempt.Diagnostics
	}
	if attempt.Sampler != nil && attempt.Sampler.result != nil {
		if diagnostic, ok := attempt.Sampler.result.result(); ok {
			return diagnostic
		}
	}
	return attemptFailureDiagnostics{
		Source: errorSourceUpstream,
		Stage:  failureStageUpstreamResponse,
		Code:   stableHTTPErrorCode(statusCode, ""),
		Detail: fmt.Sprintf("upstream returned HTTP %d", statusCode),
	}
}

type executionResult struct {
	Response                    *http.Response
	Connection                  runtimeConnection
	RequestHeaders              map[string]string
	ResolvedTargetModelID       *string
	AuditEnabledAtRequest       bool
	AuditCaptureBodiesAtRequest bool
	AttemptCount                int
	Attempts                    []executionAttempt
	RouteReason                 gatewaycore.RouteReason
	// WinnerOrdinal is the launch ordinal of the selected response, or 0 when
	// no attempt produced a selectable response (all failed / zero launched).
	WinnerOrdinal int
}

type requestExecutionState struct {
	launchedAttempts int
	attempts         []executionAttempt
	// lastError is the normalized failure classification label; it never
	// contains an upstream address.
	lastError                string
	lastAdmissionReason      string
	routeReason              gatewaycore.RouteReason
	admissionRejections      int
	lastLaunchedConnectionID int
	// lastLaunchRerouted marks that the previous launch was rejected for this
	// request only, so the next launch is a reroute rather than a failover.
	lastLaunchRerouted bool
	// rejected is the latest request-scoped rejection kept with its body, still
	// returnable when no later candidate produces a response.
	rejected *executionOutcome
}

const canceledAttemptStatusCode = 499

func newRequestExecutionState(plan requestPlan) requestExecutionState {
	return requestExecutionState{
		attempts:    make([]executionAttempt, 0, len(plan.orderedTerminalAttempts())),
		routeReason: gatewaycore.RouteReasonDirectMatch,
	}
}

// Only a real launch advances the trigger history. Skips, admission rejections
// and candidates deferred until the end of the plan do not count.
func (state *requestExecutionState) nextLaunchTrigger(terminalAttempt runtimeTerminalAttempt) string {
	switch {
	case state.launchedAttempts == 0:
		return attemptTriggerInitial
	case state.lastLaunchedConnectionID == terminalAttempt.Connection.ID:
		return attemptTriggerRetrySameTarget
	case state.lastLaunchRerouted:
		return attemptTriggerReroute
	default:
		return attemptTriggerFailover
	}
}

func runtimeAdmissionRouteReason(reason string) gatewaycore.RouteReason {
	switch strings.TrimSpace(reason) {
	case "qps_limit":
		return gatewaycore.RouteReasonQPSOverflow
	case "max_in_flight_stream", "max_in_flight_non_stream":
		return gatewaycore.RouteReasonConcurrencyOverflow
	default:
		return gatewaycore.RouteReasonPolicyReject
	}
}

func runtimeExecutionRouteReason(reason gatewaycore.RouteReason) gatewaycore.RouteReason {
	switch reason {
	case gatewaycore.RouteReasonModelRedirect,
		gatewaycore.RouteReasonUpstreamRedirect,
		gatewaycore.RouteReasonQPSOverflow,
		gatewaycore.RouteReasonRPMOverflow,
		gatewaycore.RouteReasonTPMOverflow,
		gatewaycore.RouteReasonIPMOverflow,
		gatewaycore.RouteReasonConcurrencyOverflow,
		gatewaycore.RouteReasonRetry429,
		gatewaycore.RouteReasonRetry5xx,
		gatewaycore.RouteReasonRetryHTTP,
		gatewaycore.RouteReasonRetryConnectTimeout,
		gatewaycore.RouteReasonRetryTransport,
		gatewaycore.RouteReasonRerouteHTTP,
		gatewaycore.RouteReasonCircuitOpenSkip,
		gatewaycore.RouteReasonNoHealthyUpstream,
		gatewaycore.RouteReasonPolicyReject:
		return reason
	default:
		return gatewaycore.RouteReasonDirectMatch
	}
}

func (state *requestExecutionState) recordAdmissionRejection(reason string) {
	state.admissionRejections++
	state.lastAdmissionReason = reason
	state.routeReason = runtimeAdmissionRouteReason(reason)
}

func (state *requestExecutionState) recordRetry(reason gatewaycore.RouteReason) {
	state.routeReason = runtimeExecutionRouteReason(reason)
}

func (state *requestExecutionState) recordLaunchedAttempt(outcome executionOutcome) {
	state.launchedAttempts++
	state.lastLaunchRerouted = outcome.RerouteEligible
	state.lastLaunchedConnectionID = outcome.Attempt.Connection.ID
	state.attempts = append(state.attempts, outcome.Attempt)
}

func (state *requestExecutionState) result(plan requestPlan, outcome executionOutcome) executionResult {
	result := executionResult{
		Response:                    outcome.Response,
		Connection:                  outcome.Connection,
		RequestHeaders:              outcome.RequestHeaders,
		ResolvedTargetModelID:       stringPointerIfNotEmpty(outcome.TerminalAttempt.TargetModel.ModelID),
		AuditEnabledAtRequest:       outcome.TerminalAttempt.AuditEnabledAtRequest,
		AuditCaptureBodiesAtRequest: outcome.TerminalAttempt.AuditCaptureBodiesRequest,
		AttemptCount:                state.launchedAttempts,
		Attempts:                    state.attempts,
		RouteReason:                 runtimeExecutionRouteReason(state.routeReason),
	}
	if outcome.Launched {
		result.WinnerOrdinal = outcome.Attempt.LaunchOrdinal
	}
	return result
}

func (state *requestExecutionState) failureResult(plan requestPlan) (executionResult, error) {
	if state.launchedAttempts == 0 && state.admissionRejections > 0 {
		routeReason := runtimeExecutionRouteReason(state.routeReason)
		detail := fmt.Sprintf("All connections rejected for model '%s' because admission limits are exhausted.", plan.RequestedModelID)
		if strings.TrimSpace(state.lastAdmissionReason) != "" {
			detail = fmt.Sprintf("All connections rejected for model '%s' because admission limit '%s' is exhausted.", plan.RequestedModelID, state.lastAdmissionReason)
		}
		result := executionResult{AttemptCount: state.launchedAttempts, Attempts: state.attempts, RouteReason: routeReason}
		return result, &domainError{
			StatusCode:               http.StatusServiceUnavailable,
			ErrorCode:                runtimeAdmissionExhaustedErrorCode,
			Detail:                   detail,
			Fields:                   map[string]any{"route_reason": string(routeReason)},
			ResolvedTargetModelID:    cloneRuntimeStringPointer(plan.ResolvedTargetModelID),
			SelectedTerminalTargetID: plan.selectedTerminalTargetID(),
		}
	}
	// All planned targets can become banned between planning and admission.
	if state.launchedAttempts == 0 && state.lastError == "" {
		return executionResult{RouteReason: gatewaycore.RouteReasonNoHealthyUpstream}, &domainError{
			StatusCode:               http.StatusServiceUnavailable,
			Detail:                   noEligibleTargetsErrorDetail(plan.RequestedModelID),
			SelectedTerminalTargetID: plan.selectedTerminalTargetID(),
		}
	}
	lastFailure := strings.TrimSpace(state.lastError)
	if lastFailure == "" {
		lastFailure = "unknown_upstream_failure"
	}
	// All launched transport attempts failed: the executor preserves every
	// launched upstream row (trigger, target identity, duration, safe
	// transport detail) and materializes a finalized usage/event summary with
	// gateway 502 (Requests SPEC §4.6). Skipped candidates are never turned
	// into attempts; no synthetic "final 502 attempt" row is constructed.
	result := executionResult{
		AttemptCount: state.launchedAttempts,
		Attempts:     state.attempts,
		RouteReason:  runtimeExecutionRouteReason(state.routeReason),
	}
	return result, &domainError{
		StatusCode:               http.StatusBadGateway,
		ErrorCode:                "transport_error",
		Detail:                   fmt.Sprintf("All connections failed for model '%s'. Last failure: %s.", plan.RequestedModelID, lastFailure),
		Fields:                   map[string]any{"route_reason": string(result.RouteReason), "last_failure": lastFailure},
		ResolvedTargetModelID:    cloneRuntimeStringPointer(plan.ResolvedTargetModelID),
		SelectedTerminalTargetID: plan.selectedTerminalTargetID(),
	}
}

// budgetExhaustedResult terminates the ingress when the 64-attempt launch
// safety bound is reached: gateway 503 + typed attempt_budget_exhausted with
// every already-launched attempt preserved. The finalized usage summary
// carries the terminal code; no 65th upstream row is ever constructed.
func (state *requestExecutionState) budgetExhaustedResult(plan requestPlan) (executionResult, error) {
	result := executionResult{
		AttemptCount: state.launchedAttempts,
		Attempts:     state.attempts,
		RouteReason:  runtimeExecutionRouteReason(state.routeReason),
	}
	return result, formatAttemptBudgetError(plan.RequestedModelID)
}

package runtime

import (
	"context"

	"github.com/coachpo/prism/backend/internal/domain/safediag"
	"github.com/coachpo/prism/backend/internal/platform/bodylimits"
)

// plannedLaunch is one pass over a terminal attempt. A target that is only
// waiting out a retry delay is deferred behind every other candidate and then
// tried as a last resort, the same rule the planner applies when it keeps such
// targets (loadbalance.FilterEligibleConnectionIDs): a retry delay lowers a
// target's priority, while a ban excludes it.
type plannedLaunch struct {
	index      int
	lastResort bool
}

func (s *Service) executeRequest(ctx context.Context, method string, plan requestPlan, requestQuery string, bodySource *runtimeRequestBodySource) (executionResult, error) {
	state := newRequestExecutionState(plan)
	terminalAttempts := plan.orderedTerminalAttempts()
	launches := make([]plannedLaunch, len(terminalAttempts), 2*len(terminalAttempts))
	for index := range terminalAttempts {
		launches[index] = plannedLaunch{index: index}
	}

	for cursor := 0; cursor < len(launches); cursor++ {
		index := launches[cursor].index
		// Launch safety bound (Requests SPEC §4.6): at most 64 launched
		// upstream attempts per ingress. The executor checks before the next
		// launch and terminates with gateway 503 + typed
		// attempt_budget_exhausted; it never constructs a 65th upstream row.
		if state.launchedAttempts >= MaxLaunchedUpstreamAttempts {
			return state.budgetExhaustedResult(plan)
		}

		lifecycle := runtimeAttemptLifecycle{LaunchOrdinal: state.launchedAttempts + 1, AttemptTrigger: state.nextLaunchTrigger(terminalAttempts[index])}
		outcome := s.executeSingleAttempt(ctx, method, plan, requestQuery, terminalAttempts[index], bodySource, lifecycle, launches[cursor].lastResort)
		if outcome.RetryWaitDeferred {
			// A deferred attempt can still report a ban expiry before the fallback pass.
			launches = append(launches, plannedLaunch{index: index, lastResort: true})
		}
		hasLaterCandidate := cursor < len(launches)-1
		result, done, err := s.handleSingleExecutionOutcome(ctx, plan, &state, outcome, hasLaterCandidate)
		if done || err != nil {
			// A terminal error can still carry every launch made before exhaustion.
			return result, err
		}
	}
	return state.exhaustedResult(plan)
}

func (s *Service) handleSingleExecutionOutcome(ctx context.Context, plan requestPlan, state *requestExecutionState, outcome executionOutcome, hasNextCandidate bool) (executionResult, bool, error) {
	if outcome.FatalError != nil {
		return executionResult{}, false, outcome.FatalError
	}
	if outcome.UnbannedRecord != nil {
		s.recordRuntimeUnbanned(ctx, plan, outcome.Connection, *outcome.UnbannedRecord, s.nowUTC())
	}
	if outcome.Skipped {
		return executionResult{}, false, nil
	}
	if outcome.AdmissionReason != "" {
		state.recordAdmissionRejection(outcome.AdmissionReason)
		if outcome.AdmissionState != nil {
			s.recordRuntimeAdmissionRejected(ctx, plan, outcome.Connection, *outcome.AdmissionState, s.nowUTC())
		}
		return executionResult{}, false, nil
	}
	if outcome.Launched {
		state.recordLaunchedAttempt(outcome)
	}
	if outcome.Err != nil {
		if bodylimits.IsRequestBodyTooLarge(outcome.Err) {
			return executionResult{AttemptCount: state.launchedAttempts, Attempts: state.attempts}, true, outcome.Err
		}
		state.lastError = upstreamFailureClass(outcome.Err)
		if outcome.Launched && !outcome.SuppressTransportFeedback {
			s.recordRuntimeTransportFailure(ctx, plan, outcome.Connection, outcome.TerminalAttempt.Strategy, outcome.Attempt.CompletedAt)
		}
		if outcome.FailoverEligible && hasNextCandidate {
			state.recordRetry(outcome.RetryDecision.Reason)
			return executionResult{}, false, nil
		}
		result, err := state.exhaustedResult(plan)
		return result, true, err
	}
	if outcome.FailoverEligible && outcome.Launched {
		s.recordRuntimeFailoverHTTPFailure(ctx, plan, outcome.Connection, outcome.TerminalAttempt.Strategy, outcome.Attempt.CompletedAt)
	}
	if (outcome.FailoverEligible || outcome.RerouteEligible) && hasNextCandidate {
		state.lastError = safediag.HTTPFallbackCode(outcome.Response.StatusCode)
		state.recordRetry(outcome.RetryDecision.Reason)
		if outcome.RerouteEligible {
			// A request-scoped rejection moves on without runtime feedback; the
			// target's retry window and ban state stay as they were.
			state.keepRejectedResponse(plan, outcome)
			return executionResult{}, false, nil
		}
		// Intermediate retry/failover: the bounded sampler owns the failed
		// response body; the next launch never waits for it.
		s.startFailedResponseSampler(ctx, plan, &outcome)
		if len(state.attempts) > 0 {
			state.attempts[len(state.attempts)-1].Sampler = outcome.Attempt.Sampler
		}
		if outcome.Attempt.Sampler == nil && outcome.Response != nil {
			// No sampler owns this body (sampler-cap hit or non-sampled path);
			// close it here so the next launch is not blocked by an open body.
			_ = outcome.Response.Body.Close()
		}
		return executionResult{}, false, nil
	}
	if outcome.Response.StatusCode >= 200 && outcome.Response.StatusCode <= 299 && outcome.Launched {
		if hasNextCandidate && s.rerouteStreamStartError(plan, state, &outcome) {
			return executionResult{}, false, nil
		}
		s.recordRuntimeSuccess(ctx, plan, outcome.Connection, outcome.TerminalAttempt.Strategy, outcome.Attempt.ResponseHeadersLatencyMS, outcome.Attempt.CompletedAt)
	}
	return state.result(plan, outcome), true, nil
}

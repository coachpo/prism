package runtime

import (
	"net/http"
	"testing"
)

const runtimeAttemptBudgetExhaustedErrorCode = "attempt_budget_exhausted"

func TestAttemptBudgetExhaustedResultTypedCode(t *testing.T) {
	state := requestExecutionState{launchedAttempts: MaxLaunchedUpstreamAttempts}
	plan := requestPlan{RequestedModelID: "budget-model"}
	_, err := state.budgetExhaustedResult(plan)
	domainErr, ok := err.(*domainError)
	if !ok {
		t.Fatalf("expected domainError, got %#v", err)
	}
	if domainErr.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", domainErr.StatusCode)
	}
	if domainErr.ErrorCode != runtimeAttemptBudgetExhaustedErrorCode {
		t.Fatalf("expected typed attempt_budget_exhausted, got %q", domainErr.ErrorCode)
	}
	fields, ok := domainErr.Fields["max_launched_upstream_attempts"].(int)
	if !ok || fields != 64 {
		t.Fatalf("expected max_launched_upstream_attempts 64 in fields, got %#v", domainErr.Fields)
	}
	if state.launchedAttempts != 64 {
		t.Fatalf("budget result must not construct a 65th attempt, launched=%d", state.launchedAttempts)
	}
}

func TestMaxLaunchedUpstreamAttemptsValue(t *testing.T) {
	if MaxLaunchedUpstreamAttempts != 64 {
		t.Fatalf("expected fixed 64-attempt safety cap, got %d", MaxLaunchedUpstreamAttempts)
	}
}

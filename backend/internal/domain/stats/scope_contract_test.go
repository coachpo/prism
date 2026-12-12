package stats

import "testing"

func TestFinalExecutionAndRouteAttemptCalibersAreDisjoint(t *testing.T) {
	final := CaliberForScope(ScopeFinal)
	if final.Grain != "finalized_execution" || final.IdentityBasis != "final_target_model_id" || final.CostBasis != "served_final_trusted_cost" || len(final.Datasets) != 2 {
		t.Fatalf("final_execution caliber = %#v", final)
	}
	attempt := CaliberForScope(ScopeRouteAttempt)
	if attempt.Grain != "upstream_attempt" || attempt.IdentityBasis != "attempt_target_model_id" || attempt.CostBasis != "none" || len(attempt.Datasets) != 1 || attempt.Datasets[0] != "request_logs" {
		t.Fatalf("route_attempt caliber = %#v", attempt)
	}
}

func TestScopeGroupAndFilterGrammarRejectsAmbiguousModelKeys(t *testing.T) {
	for _, scope := range []string{ScopeIngress, ScopeFinal, ScopeRouteAttempt} {
		if _, err := ValidateGroupBy(scope, "model"); err == nil {
			t.Fatalf("scope %s accepted retired group_by=model", scope)
		}
	}
	valid := map[string]string{ScopeIngress: GroupIngressModel, ScopeFinal: GroupFinalTargetModel, ScopeRouteAttempt: GroupAttemptTargetModel}
	for scope, group := range valid {
		if got, err := ValidateGroupBy(scope, group); err != nil || got != group {
			t.Fatalf("ValidateGroupBy(%s, %s) = %q, %v", scope, group, got, err)
		}
	}
	if err := ValidateScopeQueryKeys(ScopeFinal, []string{"model_id"}); err == nil {
		t.Fatal("final_execution accepted retired model_id filter")
	}
	if err := ValidateScopeQueryKeys(ScopeRouteAttempt, []string{"pricing_status"}); err == nil {
		t.Fatal("route_attempt accepted a cost-cohort filter")
	}
}

func TestScopeMetricMatrixDefaultsAndRejectsCrossScopeMetrics(t *testing.T) {
	wantDefaults := map[string]string{
		ScopeIngress: MetricRequests, ScopeFinal: MetricRequests, ScopeRouteAttempt: MetricAttempts,
	}
	for scope, want := range wantDefaults {
		if got, err := NormalizeMetric(scope, ""); err != nil || got != want {
			t.Fatalf("NormalizeMetric(%q, empty) = %q, %v; want %q", scope, got, err, want)
		}
	}
	for _, item := range []struct{ scope, metric string }{
		{ScopeIngress, MetricOutputRate}, {ScopeFinal, MetricFinalAttemptLatency}, {ScopeRouteAttempt, MetricAttemptLatency},
	} {
		if got, err := NormalizeMetric(item.scope, item.metric); err != nil || got != item.metric {
			t.Fatalf("NormalizeMetric(%q, %q) = %q, %v", item.scope, item.metric, got, err)
		}
	}
	for _, item := range []struct{ scope, metric string }{
		{ScopeIngress, MetricAttempts}, {ScopeFinal, MetricTTFT}, {ScopeRouteAttempt, MetricRequests},
	} {
		if _, err := NormalizeMetric(item.scope, item.metric); err == nil {
			t.Fatalf("scope %q accepted cross-scope metric %q", item.scope, item.metric)
		}
	}
}

func TestModelMetricsCountTrustedAndMissingCostSamples(t *testing.T) {
	var acc modelMetricAccumulator
	acc.countCostSamples(usageEventRecord{PricingStatus: "priced", PricingEvidenceTrust: "trusted", HasTotalCostUserCurrencyMicros: true}, 2)
	acc.countCostSamples(usageEventRecord{PricingStatus: "unpriced", PricingEvidenceTrust: "trusted"}, 3)
	acc.countCostSamples(usageEventRecord{PricingStatus: "priced", PricingEvidenceTrust: "legacy_untrusted", HasTotalCostUserCurrencyMicros: true}, 1)
	acc.countCostSamples(usageEventRecord{PricingStatus: "ineligible"}, 1)
	samples := metricBlockFromAccumulator(ScopeFinal, &acc).Samples
	if samples.CostSampleCount != 2 || samples.CostMissingCount != 4 {
		t.Fatalf("final execution samples = %#v", samples)
	}
}

func TestRouteAttemptSummaryUsesAttemptDurationAndMissingCounts(t *testing.T) {
	duration := 25
	observations := []scopedStatObservation{
		{TargetModelID: stringPointer("B"), AttemptResult: stringPointer("http_error"), LatencyMS: &duration},
		{TargetModelID: stringPointer("C"), AttemptResult: stringPointer("completed"), Success: true},
	}
	result := buildScopedStatsSummary(observations, ScopeRouteAttempt, GroupAttemptTargetModel)
	if result.TotalRequests != 2 || result.SuccessCount != 1 || result.Samples.LatencySampleCount != 1 || result.Samples.LatencyMissingCount != 1 {
		t.Fatalf("route_attempt summary = %#v", result)
	}
}

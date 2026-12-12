package stats

// TerminalTargetEndpointSummary covers every Terminal Target of the endpoint in
// the window, not only the returned page, so a client can state the endpoint's
// totals without adding up a page that may be truncated.
type TerminalTargetEndpointSummary struct {
	KnownCostMicros *int64            `json:"known_cost_micros"`
	Samples         ScopeSampleCounts `json:"samples"`
}

func summarizeTerminalTargets(items []TerminalTargetStatistic) TerminalTargetEndpointSummary {
	var summary TerminalTargetEndpointSummary
	for _, item := range items {
		summary.Samples.ObservationCount += item.Samples.ObservationCount
		summary.Samples.LatencySampleCount += item.Samples.LatencySampleCount
		summary.Samples.LatencyMissingCount += item.Samples.LatencyMissingCount
		summary.Samples.CostSampleCount += item.Samples.CostSampleCount
		summary.Samples.CostMissingCount += item.Samples.CostMissingCount
		if item.KnownCostMicros != nil {
			total := *item.KnownCostMicros
			if summary.KnownCostMicros != nil {
				total += *summary.KnownCostMicros
			}
			summary.KnownCostMicros = &total
		}
	}
	return summary
}

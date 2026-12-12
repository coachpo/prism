# Usage Snapshot

The [usage snapshot](../../backend/internal/domain/stats/snapshot.go) uses persisted events and endpoint labels, preserving history after rename or deletion. Choose its [preset](../../backend/internal/httpapi/management/stats/usage_aggregate_handlers.go) independently of signed [Observe fragments](../statistics.md#dashboard-and-analytics-rest-polling).

Keep empty hourly and daily latency buckets with null percentiles.

`cost_overview` contains only pricing counts for successful requests: `priced_request_count` counts those marked `priced`, and `unpriced_request_count` counts the rest. The same counts are available per model. The window's cost sample and missing counts measure trusted cost evidence separately.

Use [disjoint components](../runtime-api.md#token-usage-extraction), counting derived cached totals only once. Uncategorized tokens are the nonnegative remainder of the reported total after those components. A positive remainder need not be a calculation error; upstreams can provide only a total.

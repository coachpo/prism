# Usage Snapshot

The [usage snapshot](../../backend/internal/domain/stats/snapshot.go) uses persisted events and endpoint labels, preserving history after rename or deletion. Choose its [preset](../../backend/internal/httpapi/management/stats/usage_aggregate_handlers.go) independently of signed [Observe fragments](../statistics.md#dashboard-and-analytics-rest-polling).

Keep empty hourly and daily latency buckets with null percentiles.

Use [disjoint components](../runtime-api.md#token-usage-extraction), counting derived cached totals only once. Uncategorized tokens are the nonnegative remainder of the reported total after those components. A positive remainder need not be a calculation error; upstreams can provide only a total.

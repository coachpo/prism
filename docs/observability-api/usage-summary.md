# Usage summary

Apply [context bounds](query-context.md) directly, including `all` beyond a custom-window limit. Read [scope](../statistics.md#three-scope-observability) before interpreting completion, latency and cost. Preserve trusted zero, missing samples and the selected-card breakdown independently.

When present, the [cost sparkline](../../backend/internal/domain/stats/observe_usage_summary.go) starts buckets at the window start and adjusts their interval to fit the window, not by dropping the newest buckets.

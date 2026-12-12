# Usage series

Choose a [supported metric and grouping](../../backend/internal/domain/stats/scope.go) for the [query context](query-context.md). Inspect the [resolved interval](../../backend/internal/domain/stats/observe_bucket_width.go), not a fixed bucket count: short spans may fall below the preferred bucket range, and explicit intervals can widen to avoid dropping the newest data. An empty complete window returns an empty chart.

Group by identity, not display label. Fold remaining entities into Other from raw counts and latency samples **before** calculating percentiles. Exact capacity alone is not truncation. Preserve null gaps and per-bucket evidence for rates and shares.

Buckets carry pricing counts, not monetary amounts. Explicit unknown or incompatible metrics return `422 metric_invalid`, including `metric=cost`; an omitted metric selects the scope default.

# Get Spending Reports

[Spending](../../backend/internal/domain/stats/spending.go) groups one served-final cost by ingress or final execution. Route attempts make no cost claim. The [preset mapping](../../backend/internal/domain/stats/model_metrics.go) treats `today` as 24 hours, not local midnight. For exact boundaries send explicit bounds using the [report query](../../backend/internal/httpapi/management/stats/usage_aggregate_handlers.go).

Sum [disjoint components](../runtime-api.md#token-usage-extraction) independently. Provider totals can carry usage that the components do not explain.

Missing or unusable pricing or FX calls for pricing repair; explicit zero is free. Missing required usage on a completed response is distinct from a stream that could not deliver terminal usage. Do not estimate either tokens or cost.

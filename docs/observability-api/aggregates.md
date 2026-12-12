# Get Aggregated Statistics

Check both the [scope rules](../../backend/internal/domain/stats/scope.go) and [summary restrictions](../../backend/internal/domain/stats/aggregates.go). Select requested, final or attempted model according to scope. Unsupported filters and groups return 422; in particular this summary rejects proxy-key grouping. Use explicit bounds when a particular interval is required.

Ingress and final execution use finalized usage. Final latency additionally needs retained matching logs. Route attempts use only actual upstream launches and their attempt result and duration.

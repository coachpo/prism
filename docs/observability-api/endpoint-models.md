# Endpoint Model Statistics

[Endpoint model queries](../../backend/internal/httpapi/management/stats/cost_segments_handlers.go) default to final execution. Route attempts are the alternative; ingress is invalid. Use a preset or explicit range.

Consume the [statistics envelope](../../backend/internal/domain/stats/endpoint_model_statistics.go) with scope, coverage, sample and missing counts. Missing latency or output rate is not zero. Final execution has per-model priced and unpriced request counts; these are null for route attempts. Keep pricing status counts separate from the trusted cost sample and missing counts, which are available per model and for the endpoint.

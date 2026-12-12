# Observe query context

Obtain a [signed context](../../backend/internal/httpapi/management/stats/observe_handlers.go) for the preset or custom bounds and scope before reading fragments. Treat it as opaque. It freezes separate domain windows, revisions, coverage, freshness and gaps, not a count of configured retention days. For `all` use the owner's earliest retained bound; no intersection can yield an empty half-open interval.

[Validation](../../backend/internal/domain/stats/observe_query_context.go) distinguishes invalid context (422) from expired or revoked evidence (410). Obtain a new context after expiry or retention publication. A running or recovery-required purge can block reads with 503; do not substitute empty data.

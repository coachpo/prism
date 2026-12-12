# Observe query context

Obtain a [signed context](../../backend/internal/httpapi/management/stats/observe_handlers.go) for the preset or custom bounds and scope before reading fragments. Treat it as opaque. It freezes separate domain windows, revisions, coverage, freshness and gaps, not a count of configured retention days. For `all` use the owner's earliest retained bound; no intersection can yield an empty half-open interval.

[Validation](../../backend/internal/domain/stats/observe_query_context.go) distinguishes invalid context (422) from expired or revoked evidence (410). Obtain a new context after expiry or retention publication. A running or recovery-required purge can block reads with 503; do not substitute empty data.

For Requests and CSV, [check all three sealed sources](../../backend/internal/httpapi/management/stats/query_context_guard.go) in the same read-only repeatable snapshot as the rows. A separate connection could both observe a different retention state and stall a reader holding the last available connection. Signed `all` is not a custom date range; keep the [export limits](request-export.md).

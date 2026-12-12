# Statistics Read Models

- Use retained identities and labels; leave missing upstream names and nonpositive historical IDs null instead of backfilling from live models.
- Count trusted priced cost once across [ingress and final projections](../../../../docs/statistics.md#three-scope-observability), never on attempts; distinguish sampled zero from absent cost.
- Keep status row-scoped and stream completion distinct from header latency; join final duration by profile, ingress and attempt number without filling expired samples.
- Preserve [filter identity](../../../../docs/observability-api/request-logs.md): alternatives within a key, conjunction across keys, explicit unattributed values, caller-only client rules and distinct model scopes.
- Retention reads through `retention_source.go` fail closed while purge is running or recovery is required.
- Publish bounded refresh and same-transaction appends through `retention_source.go`; keep owner revisions, hash, generations, materialization cut, freshness and gaps together.
- Use frozen [context bounds](../../../../docs/observability-api/query-context.md), respecting revocation on retention publication rather than re-parsing presets.
- Bind [chain cursors](../../../../docs/observability-api/request-logs.md#chain-pagination) to full cohort and order; distinguish finalization-time pages from retained-row totals at the live edge, but keep metric ranking identical across pages, totals and CSV.
- Verify [bounded CSV](../../../../docs/observability-api/request-export.md) in one read-only repeatable snapshot before sending bytes, preserving the exact-ingress exception.
- Keep Go and SQL segment classification identical, including unknown currency; segment or card filters alone must not replace ingress ownership.
- Compute selected-card costs in the trusted aggregate; preserve replayable error filters and the full Top-N/Other denominator.
- Preserve measured sample counts and leave missing buckets as gaps.
- Keep aggregate snapshots and recent request logs separate from finalized Observe Activity.

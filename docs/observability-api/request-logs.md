# List Request Logs / Ingress Chains

The Requests page explicitly sends `view=ingress_chains` as its default. The API's omitted-view form remains the flat attempts read used by existing direct callers.

Use the [attempt](../../backend/internal/httpapi/management/stats/request_log_query.go) or [chain](../../backend/internal/httpapi/management/stats/ingress_chain_query.go) parser for supported combinations. Keep requested, attempted and finalized models distinct. A client rule matches only the caller's User-Agent. Apply status by row kind. Error text searches retained error and stream codes and details case-insensitively.

Filter by pricing status, never a boolean `priced`. Use an unpriced reason only with unpriced status.

The server resolves half-open windows against actual coverage. Custom windows need both bounds. An exact ingress with no explicit range uses retained `all` for attempts, chains and CSV.

[Attempt browsing](../../backend/internal/domain/stats/request_logs.go) uses offsets and stable timestamp/ID tie-breaks. Missing sort values come last in either direction. When `total_is_exact=false`, the capped total is a lower bound. Follow `has_more` even at or beyond that total.

## Chain pagination

An [outer cursor](../../backend/internal/domain/stats/request_logs_chain.go) never splits an ingress. Keep profile, filters, time selection, ordering and page size fixed; the cursor freezes the effective bounds of a rolling window. To continue an item's retained rows, omit `chain_cursor` and use the exact `ingress_request_id`, `row_cursor` and original `chain_row_limit`. Retained rows keep ascending timestamp and ID order; attempt number indicates launch order.

With finalized selectors, use the usage window for final events and the request window for matching retained rows. Both continuations preserve these distinct lower bounds across appends. Keep the same signed context when one was supplied. The coverage blocks report effective windows separately from the latest owner watermarks.

Malformed cursors return `400 chain_cursor_invalid` or `400 row_cursor_invalid`; mismatched scope returns `422 chain_cursor_scope_mismatch` or `422 row_cursor_scope_mismatch`. Retired outer ordering returns `410 chain_cursor_version_retired`. A changed snapshot can return `410 request_snapshot_revoked` or `410 request_snapshot_stale`. Restart from the first page with the same filters and order.

An anchor must be a positive decimal BIGINT; a numeric prefix with trailing characters returns `400 anchor_invalid`. A parsed anchor does not guarantee an extra row in this response. For one attempt use [exact detail](request-detail.md).

[Metric rankings](../../backend/internal/domain/stats/request_logs_chain_ranking.go) share the retained cohort with totals and [CSV](request-export.md), even on an empty page. Rank elapsed time by nonnegative whole milliseconds between finalized start and completion. Rank trusted, priced cost once per ingress within a currency and segment. Group order is not a monetary comparison. Report missing finalization, elapsed time, cost trust or currency for the full cohort. Keep missing values last in either direction.

## Evidence

Count actual upstream attempts separately from all retained rows, including diagnostics and legacy rows. Chain completeness reconciles expected and retained evidence, not the current inner page. Without finalized evidence leave start, completion and elapsed time unknown.

[Bounded chain reads](../../backend/internal/domain/stats/request_logs_chain_window.go) allow one day's slack on either side of the applicable scan window to retain partition pruning. Rows beyond that boundary may be absent from counts or pages.

In ordinary time order, [merge finalized and retained-only chains](../../backend/internal/domain/stats/request_logs_chain_ingress_set.go). Exclude rows with no ingress identity; finalized selectors require finalized evidence. A chain finalizing past the upper edge can contribute retained rows to totals and export before appearing in the window containing finalization.

Use only persisted attempt identity for upstream names. [Finalized summaries](../../backend/internal/domain/stats/request_logs_chain_summary.go) own the winner's upstream name, currency provenance and gateway terminal error. Keep absent historical identities null.

Both envelopes provide filter options as arrays, even when empty. Keep positive BIGINT row IDs as decimal strings.

Ordinary triage is tokenless. For Observe analysis preserve the signed request-domain context and server filters. On repeatable selectors, comma-separated and repeated values are alternatives within a key; combine keys with AND. `__null__` selects unattributed evidence and does not by itself require a finalized event. Use server-generated `final_exclude` complements only with their context. Reset cursors on cohort changes.

For chains, `stream_outcome` and `stream_error_kind` match retained rows. Signed `final_stream_outcome` and `final_stream_error_kind` match the usage event. A client can therefore select an earlier incomplete stream with a completed final result. Return the whole retained chain, not just the matching row. Missing values on other attempts do not constitute matches.

For exact mode use [row detail](request-detail.md), not paginated search.

Pricing card role and selection state are independent row filters. A [cost segment](../../backend/internal/domain/stats/cost_segments.go) identifies an epoch, legacy currency or unknown currency; selecting one need not change the retained-row source.

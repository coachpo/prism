# Full Filtered CSV Export

Use the [export handler](../../backend/internal/httpapi/management/stats/request_log_export.go) with `Accept: text/csv`. Retain the [cohort](request-logs.md), not pagination or anchors. Supply a preset, both bounds, a signed context or an exact ingress. Keep signed final selectors with their context. Export flat attempts or all retained rows of selected chains, never just the [visible page](../../frontend/docs/requests.md#data-and-api-requirements).

Use the [fixed column order](../../backend/internal/domain/stats/request_logs_export.go). The upstream model is the immutable attempt snapshot or an empty cell, not a current configuration lookup. Preserve legacy attempt rows without ingress identity, leaving the ingress cell blank.

Resolve bounds, count and data in one read-only repeatable snapshot. The export accepts 31 days, one more than custom browsing. Exact ingress waives the export range cap only; respect the source's row and byte caps.

Neutralize formula-leading text with an apostrophe before the first meaningful `=`, `+`, `-` or `@`, even after leading spaces, tabs or line breaks.

Finish private spooling and verification before sending bytes. Check the returned row count, coverage, content length and SHA-256 digest; a rejected or truncated transfer is not a partial success.

# List Audit Logs

Always supply a half-open RFC 3339 window of at most seven days, even for one linked request. Check the [accepted filters](../../backend/internal/httpapi/management/audit/service.go). Unsupported keys return 400, an existing request with audit disabled returns 409. A failover can produce separate rows for multiple upstream attempts.

Use descending time and ID order. Follow the [keyset cursor](../../backend/internal/domain/audit/service.go) with the same window, filters, sort and page size; oversized limits are capped. Reload page one on stale or revoked snapshots. An in-scope anchor outside the first page can appear separately; do not duplicate an in-page anchor.

Read coverage before interpreting empty data. Request-log links use decimal strings, unlike numeric audit IDs. [Weak links](audit-retention.md) can outlive the request. A preview is bounded by Unicode code points and has no appended ellipsis. Invalid UTF-8 or uncaptured bodies can yield no preview. Use [detail](audit-detail.md) for the stored prefix and provenance. Stream status alone says nothing about response-body storage.

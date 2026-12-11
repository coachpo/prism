# List Audit Logs

[Back to observability api](../observability-api.md)

```
GET /api/audit/logs
```

Query parameters:

| Parameter | Type | Default | Description |
| --- | --- | --- | --- |
| `request_log_id` | decimal string | none | Filter audit rows linked to one request log |
| `model_id` | string | none | Filter by model ID |
| `status_code` | integer | none | Filter by response status code |
| `endpoint_id` | integer | none | Filter by endpoint ID |
| `connection_id` | integer | none | Filter by connection ID |
| `from` | datetime | required | Inclusive start of bounded time range (RFC 3339) |
| `to` | datetime | required | Exclusive end of bounded time range (RFC 3339) |
| `limit` | integer | 50 | Positive result count; values above `200` are silently capped to `200` |
| `cursor` | string | none | Opaque keyset cursor returned as `next_cursor` |
| `sort` | string | `desc` | Only `desc` is supported |
| `anchor_id` | integer | none | Anchor an audit row outside the first page; the first response carries it exactly once as `anchor_item` (in-page or unknown anchors emit no `anchor_item`) |

The list API returns one row per upstream attempt. If a proxy request fails over across connections, each attempt has its own audit row. The `from` and `to` window is required and may not exceed 7 days, including when `request_log_id` is supplied. The backend has no fallback, default audit window, or legacy time-window aliases for request-log lookups. When `request_log_id` identifies an existing request whose request-time audit flag is disabled, the list returns `409` with `Audit capture unavailable for this request`. Unsupported query keys return `400` with `audit_filter_unsupported`.

Response `200`:

```json
{
  "items": [
    {
      "id": 1,
      "profile_id": 1,
      "request_log_id": "42",
      "request_log_created_at": "2025-01-15T10:30:00Z",
      "ingress_request_id": "ingress_req_42",
      "request_log_missing": false,
      "model_id": "gpt-4o",
      "endpoint_id": 12,
      "connection_id": 1,
      "endpoint_base_url": "https://api.openai.com",
      "endpoint_description": "Primary production key",
      "request_method": "POST",
      "request_url": "https://api.openai.com/v1/chat/completions",
      "request_headers": "[{\"name\":\"authorization\",\"value\":\"[REDACTED]\"},{\"name\":\"content-type\",\"value\":\"application/json\"}]",
      "request_body_preview": "{\"model\":\"gpt-4o\",\"messages\":[{\"role\":\"user\",\"content\":\"Hello!\"}]}",
      "request_body_stored": true,
      "row_kind": "upstream",
      "attempt_number": 1,
      "upstream_status_code": 200,
      "gateway_status_code": null,
      "legacy_status_code": null,
      "response_body_stored": true,
      "is_stream": false,
      "attempt_duration_ms": 1234,
      "legacy_duration_ms": null,
      "audit_enabled_at_request": true,
      "audit_capture_bodies_at_request": true,
      "created_at": "2025-01-15T10:30:00Z"
    }
  ],
  "next_cursor": "eyJ2IjoxLCJsYXN0X2NyZWF0ZWRfYXQiOiIyMDI1LTAxLTE1VDEwOjMwOjAwWiIsImxhc3RfaWQiOjF9.signature",
  "has_more": true,
  "window": {
    "from": "2025-01-15T00:00:00Z",
    "to": "2025-01-16T00:00:00Z"
  },
  "limit": 50,
  "sort": "desc",
  "anchor_item": null,
  "coverage": {
    "requested_from_time": "...",
    "requested_to_time": "...",
    "effective_from_time": "...",
    "effective_to_time": "...",
    "retention_from_time": "...",
    "complete": true,
    "gaps": [],
    "state": "known|legacy_unknown",
    "source_revision": "audit_logs-v1:..."
  }
}
```

Every successful audit list response carries a non-null `coverage` projection. `request_log_id` is a decimal JSON string so PostgreSQL `BIGINT` values remain exact in browsers; the audit row `id` remains numeric. Invalid-UTF-8 bodies return a null preview with `request_body_preview_unavailable_reason="invalid_utf8"`.
The list API returns `request_body_preview` instead of the full body. It keeps at most the first 4096 Unicode code points and does not append an ellipsis or another truncation marker. Use the detail API for full content.
If body capture was off at request time, `request_body_preview` is `null` even though the audit metadata still exists. `response_body_stored` means captured response bytes were stored, independent of `is_stream`; rows with `response_body_stored=false` have no stored response body. Audit rows preserve `request_log_id`, `request_log_created_at`, and `ingress_request_id` after request-log retention. `request_log_missing=true` means both request-log link fields are present but the `(profile_id, request_log_id, request_log_created_at)` tuple no longer resolves. If either link field is null, `request_log_missing` is false.
Rows are ordered by `(created_at DESC, id DESC)`. Pagination is keyset-based: when `has_more=true`, pass the returned `next_cursor` with the same window, sort, and filters. The audit list response does not include `total` or `offset`.

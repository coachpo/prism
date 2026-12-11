# Get Audit Log Detail

[Back to observability api](../observability-api.md)

```
GET /api/audit/logs/{id}
```

Response `200` returns the audit identity, weak request links, model/connection/endpoint snapshots, request method and URL, request-time audit flags, and the scoped `row_kind`, `attempt_number`, `attempt_duration_ms`, `legacy_duration_ms`, `upstream_status_code`, `gateway_status_code`, and `legacy_status_code` fields.

The body wire fields are `request_body_base64` and `response_body_base64`. They encode the exact stored BYTEA prefixes; they are not JSON text bodies. Each direction also carries `*_body_stored`, `*_body_encoding` (`utf8|binary|unknown`), `*_body_capture_status`, `*_body_capture_provenance`, `*_body_capture_end_state`, `*_body_truncated`, `*_body_bytes_observed`, and `*_body_bytes_stored`. No text decoding is required to download the stored bytes. `request_headers` and `response_headers` are nullable JSON strings containing the canonical scrubbed header-entry arrays; URL truncation flags remain explicit.

Every audited attempt may retain its request body; only the final attempt retains a response body. `is_stream` does not prevent response capture. Body capture disabled at request time leaves both base64 fields `null`; binary or invalid-UTF-8 prefixes remain representable without loss. The browser decodes eligible UTF-8 for its readable-conversation projection; binary and unsupported content are explained without a raw-data UI. The raw-download routes below remain backend API capabilities with their existing exact-byte contract.

A missing row returns `404`. Disabled request-time audit returns `409` with `Audit capture unavailable for this request`; evidence below the published retention floor returns `410 audit_evidence_revoked`.

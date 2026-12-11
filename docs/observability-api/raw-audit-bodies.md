# Raw Body Downloads

[Back to observability api](../observability-api.md)

```
GET /api/audit/logs/{log_id}/body/request
GET /api/audit/logs/{log_id}/body/response
```

Returns the exact stored BYTEA prefix byte-for-byte with `Content-Length`, `Content-Disposition: attachment; filename=<safe-name>`, `Content-Type: application/octet-stream`, `X-Content-Type-Options: nosniff`, `Cache-Control: private, no-store`, `Content-Security-Policy: sandbox`, and the `X-Prism-Body-Truncated`/`X-Prism-Body-Bytes-Observed`/`X-Prism-Body-Bytes-Stored`/`X-Prism-Body-Capture-End-State` headers. Invalid UTF-8, NUL, and mid-codepoint truncation round-trip byte-for-byte. The current raw-body loader does not provide original content-type evidence. Missing rows return `404`; a retained row with no stored capture returns zero bytes, disabled request-time audit returns `409`, and revoked evidence returns `410 audit_evidence_revoked`.

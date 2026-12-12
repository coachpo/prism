# Raw Body Downloads

[Raw download](../../backend/internal/httpapi/management/audit/service.go) returns the selected stored prefix byte for byte, including NUL, invalid UTF-8 and split code points. Treat it as a sandboxed, non-cacheable attachment, never inline content. Its media type does not establish the upstream type. Truncation, byte counts and capture-end evidence are conditional; do not infer zero when a header is absent.

An enabled retained row without that capture may return zero bytes. Distinguish a missing row (404), disabled request-time audit (409) and [revoked evidence](../../backend/internal/domain/audit/raw_body.go) (410).

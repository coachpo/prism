# Get Audit Log Detail

Use [detail fields](../../backend/internal/domain/audit/service.go) according to row kind; never combine gateway, upstream and legacy statuses or durations. Headers are nullable JSON strings of scrubbed entries. Preserve URL truncation evidence.

Decode request and response Base64 as stored byte prefixes, not JSON documents. Preserve encoding, observed versus stored length, capture state, provenance and truncation in each direction. Disabled body capture leaves both fields null. An audited attempt can retain its request; only the final attempt retains a response, including streams. Use [raw downloads](raw-audit-bodies.md) for exact bytes and [Requests](../../frontend/docs/requests.md) for readable content.

A missing row returns `404`. Disabled request-time audit returns `409` with `Audit capture unavailable for this request`; evidence below the published retention floor returns `410 audit_evidence_revoked`.

# Request Audit

See the [audit API](observability-api.md#audit-api) for reads and settings, [retained ownership](data-model.md) for attribution and [retention](log-retention.md) for revocation.

## Audit Concept

Audit is configured per native API family. The frozen request-time policy applies to the whole ingress; later settings do not rewrite it. Metadata-only mode records one row per materialized upstream attempt, including failover. Body capture adds the stored request prefix for each captured attempt and the captured response prefix only for the final attempt. Request links are weak so audit rows can outlive request history. Disabled audit is not an empty captured value.

Capture never changes routing or response content. [Handoff guarantees](priority-enforcement.md#runtime-handoffs) differ for successes and failures; registry rejections never enter audit.

## Redaction and Limits

[Fixed diagnostics](../backend/internal/domain/safediag) scrub metadata, URLs and headers before outbox storage. The request-time Header Blocklist can add restrictions. Text body capture can retain prompts, secrets and personal information; ordinary telemetry and diagnostics have no raw-body exception.

[Capture limits](../backend/internal/httpapi/runtime/bounded_audit_capture.go) bound each copy. Attempts share an ingress request budget in immutable launch order; the final response has its own reservation. Exhaustion stops storage, not routing. Distinguish observed bytes, retained prefixes and omissions.

Preserve [header redaction provenance](../backend/internal/platform/startup/request_audit_backfill.go). Legacy header values are redacted during upgrade. A marker is not evidence that the upstream sent that literal value.

Image operations replace inline and generated media before storage. Redaction leaves event names and terminal usage where parsable; a truncated image JSON or incomplete SSE event that cannot be parsed is replaced wholesale. Observed/stored/truncated capture evidence is distinct from the redacted representation.

Failure diagnostics use their independent [fixed limits](../backend/internal/domain/safediag/limits.go). Raw upstream error samples remain in memory; the persisted request and stream summaries are separately scrubbed and UTF-8 bounded, and preserve redaction and truncation flags. Provider error codes are accepted only after scrubbing and grammar validation.

## Inspection

[Raw reads](observability-api/raw-audit-bodies.md) return the exact stored prefix (bytes, not a decoded string) as a protected attachment. Missing, disabled, revoked and truncated evidence are distinct. Coverage and anchor behavior belong to [audit list reads](observability-api/audit-logs.md).

Keep reads private and uncached. [Requests](../frontend/docs/requests.md) loads saved bodies only for explicit inspection or comparison, not for the overview.

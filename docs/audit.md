# Request Audit

See the [audit API](observability-api.md#audit-api) for reads and settings, [retained ownership](data-model.md) for attribution and [retention](log-retention.md) for revocation.

## Audit Concept

Audit is configured per native API family. The frozen request-time policy applies to the whole ingress; later settings do not rewrite it. Metadata-only mode records one row per materialized upstream attempt, including transport failures. Body capture adds the stored request prefix for each captured attempt and the response prefix only for the attempt whose response was selected. If a later reroute cannot connect, that can be an earlier attempt. With no upstream response, a gateway error does not create an upstream status or response body. Request links are weak so audit rows can outlive request history. Disabled audit is not an empty captured value.

Capture never changes routing or response content. [Handoff guarantees](priority-enforcement.md#runtime-handoffs) differ for successes and failures; registry rejections never enter audit.

## Redaction and Limits

[Fixed diagnostics](../backend/internal/domain/safediag) scrub metadata, URLs and headers before outbox storage. The request-time Header Blocklist can add restrictions. Text body capture can retain prompts, secrets and personal information; ordinary telemetry and diagnostics have no raw-body exception.

[Capture limits](../backend/internal/httpapi/runtime/bounded_audit_capture.go) bound each body prefix to 4 MiB. Attempts share 12 MiB for request bodies in launch order; the selected response has its own reservation. Directly streamed request capture counts bytes read, not the declared content length or the generation-parameter sample. Exhaustion stops storage, not routing.

[Pending audit artifacts](../backend/internal/httpapi/runtime/telemetry_audit_artifacts.go) use `body_base64` to preserve NUL and non-UTF-8 bytes through JSON. This is an encoding, not redaction. Observed and stored counts describe body bytes, not the encoded size. The reader also accepts pending literal-text artifacts; it never guesses encoding from the text. Do not hand pending binary artifacts to an older worker that only reads the literal fields.

Preserve [header redaction provenance](../backend/internal/platform/startup/request_audit_backfill.go). Legacy header values are redacted during upgrade. A marker is not evidence that the upstream sent that literal value.

Image operations replace inline and generated media before storage. Redaction leaves event names and terminal usage where parsable; a truncated image JSON or incomplete SSE event that cannot be parsed is replaced wholesale. Observed/stored/truncated capture evidence is distinct from the redacted representation.

Failure diagnostics use their independent [fixed limits](../backend/internal/domain/safediag/limits.go). Raw upstream error samples remain in memory; the persisted request and stream summaries are separately scrubbed and UTF-8 bounded, and preserve redaction and truncation flags. Provider error codes are accepted only after scrubbing and grammar validation.

## Inspection

[Raw reads](observability-api/raw-audit-bodies.md) return the exact stored prefix (bytes, not a decoded string) as a protected attachment. Missing, disabled, revoked and truncated evidence are distinct. Coverage and anchor behavior belong to [audit list reads](observability-api/audit-logs.md).

Keep reads private and uncached. [Requests](../frontend/docs/requests.md) loads saved bodies only for explicit inspection or comparison, not for the overview.

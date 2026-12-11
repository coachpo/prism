# Request Audit

Use the [audit API](observability-api.md#audit-api) for wire and storage-limit contracts, [data model](data-model.md) for retained ownership, and [log retention](log-retention.md) for aging and revocation.

## Audit Concept

Audit is configured per native API family. The frozen request-time policy applies to the whole ingress; later settings do not rewrite it. Metadata-only mode records one row per materialized upstream attempt, including failover. Body capture adds the stored request prefix for each captured attempt and the captured response prefix only for the final attempt. Request links are weak so audit rows can outlive request history. Disabled audit is not an empty captured value.

Capture does not change routing or the client response. Audited telemetry follows the [runtime handoff contract](priority-enforcement.md): forwarded successes require the applicable durable handoff before commit or first flush; eligible failed activity may be lost before background materialization. Registry rejections never enter audit.

## Redaction and Limits

The [fixed diagnostic matcher](../backend/internal/domain/safediag) and request-time Header Blocklist scrub credentials in metadata, URLs and headers before the ordinary outbox. Header redaction retains its provenance; the marker for a stored redaction does not establish that an upstream sent that literal value. Text capture explicitly opts into storage of potentially sensitive prompts, PII and secrets in bodies only. Ordinary telemetry and failure diagnostics have no raw-body exception. The [runtime capture limits](../backend/internal/httpapi/runtime/bounded_audit_capture.go) bound copies during capture; exhausting the budget stops additional storage, not routing. Concurrent attempts use immutable launch order for allocation.

Image operations replace inline and generated media before storage. Redaction leaves event names and terminal usage where parsable; a truncated image JSON or incomplete SSE event that cannot be parsed is replaced wholesale. Observed/stored/truncated capture evidence is distinct from the redacted representation.

Failure diagnostics use their independent [fixed limits](../backend/internal/domain/safediag/limits.go). Raw upstream error samples remain in memory; the persisted request and stream summaries are separately scrubbed and UTF-8 bounded, and preserve redaction and truncation flags. Provider error codes are accepted only after scrubbing and grammar validation.

## Inspection

[Raw reads](observability-api/raw-audit-bodies.md) return the exact stored prefix (bytes, not a decoded string) as a protected attachment. Missing, disabled, revoked and truncated evidence are distinct. Coverage and anchor behavior belong to [audit list reads](observability-api/audit-logs.md).

The browser follows the [Requests investigation flow](../frontend/docs/requests.md): the overview does not fetch bodies, and the audit page loads only on explicit inspection. It presents recognized conversation and capture limits rather than raw envelopes, headers, tool arguments or a raw-download control. Audit reads retain private, no-store semantics.


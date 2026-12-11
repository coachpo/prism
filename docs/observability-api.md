# Observability API

Use the read or job contract links below for caller-visible behavior. The [source contract](../backend/internal/httpapi/management) is authoritative for registered routes, methods and scope.

This reference covers statistics, Requests, Audit, and durable retention jobs. It follows the [shared HTTP contract](api-reference.md). See [request statistics](statistics.md), [audit](audit.md), and [log retention](log-retention.md) for attribution, persistence, and capture semantics.

## Statistics API

Stats APIs are pinned to Default profile id `1`; `X-Profile-Id` is accepted for compatibility and ignored.

### Dashboard Stats

[Read the Dashboard Stats contract](observability-api/dashboard.md).

### Dashboard Recent Activity

[Read the Dashboard Recent Activity contract](observability-api/recent-activity.md).

### Usage Snapshot

[Read the Usage Snapshot contract](observability-api/usage-snapshot.md).

### Endpoint Model Statistics

[Read the Endpoint Model Statistics contract](observability-api/endpoint-models.md).

### List Request Logs / Ingress Chains

[Read the List Request Logs / Ingress Chains contract](observability-api/request-logs.md).

### Full Filtered CSV Export

[Read the Full Filtered CSV Export contract](observability-api/request-export.md).

### Get Request Log Detail

[Read the Get Request Log Detail contract](observability-api/request-detail.md).

### Get Aggregated Statistics

[Read the Get Aggregated Statistics contract](observability-api/aggregates.md).

### Model Metrics (Batch)

[Read the Model Metrics (Batch) contract](observability-api/model-metrics.md).

### Get Connection Success Rates

[Read the Get Connection Success Rates contract](observability-api/connection-success.md).

### Get Throughput Report

[Read the Get Throughput Report contract](observability-api/throughput.md).

### Global Log Retention Settings

[Read the Global Log Retention Settings contract](observability-api/retention-settings.md).

### Global Log Retention Data Model

[Read the Global Log Retention Data Model contract](observability-api/retention-model.md).

### Get Spending Reports

[Read the Get Spending Reports contract](observability-api/spending.md).

## Audit API

Audit APIs are pinned to Default profile id `1`; `X-Profile-Id` is accepted for compatibility and ignored.

### API-Family Audit Settings

[Read the API-Family Audit Settings contract](observability-api/audit-settings.md).

### List Audit Logs

[Read the List Audit Logs contract](observability-api/audit-logs.md).

### Get Audit Log Detail

[Read the Get Audit Log Detail contract](observability-api/audit-detail.md).

### Raw Body Downloads

[Read the Raw Body Downloads contract](observability-api/raw-audit-bodies.md).

### Audit Log Retention

[Read the Audit Log Retention contract](observability-api/audit-retention.md).

### Management Job Status and Cancel

[Read the Management Job Status and Cancel contract](observability-api/jobs.md).

### Redaction Rules

Header values are scrubbed at write time with the fixed safe-diagnostic matcher (`safediag`: exact sensitive names plus fragment-sensitive names, Bearer/Basic/JWT/API-key-like/key=value/URL-secret redaction) and stored as canonical sorted `[{name,value}]` entries with per-direction `request_headers_scrub_provenance`/`response_headers_scrub_provenance`. Legacy rows that predate the v2 scrubber are rewritten at upgrade time with `[REDACTED-LEGACY]` values (`legacy_all_values_redacted` or `legacy_rescrubbed` provenance); no raw legacy header value is served after the v2 upgrade.

Captured text request and response bodies can contain user-provided secrets or PII; image-operation bodies apply the payload redaction in [Request Audit Logging](audit.md#audit-concept). Body capture is request-time provenance via `audit_capture_bodies_at_request`; when disabled, stored bodies and their public `*_body_base64` projections are `null`.

### Body Size Limits

When body capture is enabled, Prism can store the captured request body for each audited upstream attempt and the captured response body for the final attempt only. Audit list previews are limited to the first 4096 Unicode code points without an appended truncation marker; detail bodies are not truncated by this preview helper.

Body capture is bounded: the per-body cap is 4 MiB enforced during the copy (observed counts all bytes, stored retains the first 4 MiB prefix), request bodies share a 12 MiB per-ingress budget with a separate 4 MiB final-response reservation (16 MiB aggregate), and capture statuses are typed (`captured|truncated|omitted_ingress_budget` with observed/stored counts). Stored bodies are BYTEA prefixes; exact bytes are served by the raw download routes in [Raw Body Downloads](observability-api/raw-audit-bodies.md#raw-body-downloads).

---

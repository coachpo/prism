# Observability API

Use the [route contract](../backend/internal/platform/http/management_route_contract.json) for methods, paths and scope and [shared HTTP behavior](api-reference.md) for limits and errors. See [statistics](statistics.md), [audit](audit.md) and [retention](log-retention.md) for the meaning of evidence.

## Statistics API

- [Dashboard Stats](observability-api/dashboard.md)
- [Dashboard Recent Activity](observability-api/recent-activity.md)
- [Usage Snapshot](observability-api/usage-snapshot.md)
- [Endpoint Model Statistics](observability-api/endpoint-models.md)
- [List Request Logs / Ingress Chains](observability-api/request-logs.md)
- [Full Filtered CSV Export](observability-api/request-export.md)
- [Get Request Log Detail](observability-api/request-detail.md)
- [Get Aggregated Statistics](observability-api/aggregates.md)
- [Model Metrics (Batch)](observability-api/model-metrics.md)
- [Get Connection Success Rates](observability-api/connection-success.md)
- [Get Throughput Report](observability-api/throughput.md)
- [Get Spending Reports](observability-api/spending.md)

## Observe

- [Observe query context](observability-api/query-context.md)
- [Usage summary](observability-api/usage-summary.md)
- [Usage series](observability-api/usage-series.md)
- [Usage errors](observability-api/usage-errors.md)
- [Dashboard Now](observability-api/dashboard-now.md)
- [Observe Activity](observability-api/observe-activity.md)
- [Endpoint Terminal Targets](observability-api/terminal-targets.md)

## Audit API

- [API-Family Audit Settings](observability-api/audit-settings.md)
- [List Audit Logs](observability-api/audit-logs.md)
- [Get Audit Log Detail](observability-api/audit-detail.md)
- [Raw Body Downloads](observability-api/raw-audit-bodies.md)
- [Audit Log Retention](observability-api/audit-retention.md)

## Global retention and jobs

- [Global Log Retention Settings](observability-api/retention-settings.md)
- [Global Log Retention Data Model](observability-api/retention-model.md)
- [Management Job Status and Cancel](observability-api/jobs.md)

## Sensitive reads

Preserve [private, no-store and auth/profile Vary](../backend/internal/httpapi/management/responseutil/private_headers.go) on Requests and Audit responses. Follow the [redaction and capture limits](audit.md#redaction-and-limits); a scrubbed header does not mean text bodies are safe. List previews are not [stored bytes](observability-api/raw-audit-bodies.md).

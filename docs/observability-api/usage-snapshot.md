# Usage Snapshot

[Back to observability api](../observability-api.md)

```
GET /api/stats/usage-snapshot
```

This is the retained REST analytics snapshot contract for API callers and debugging. The current `/observe?tab=trend` UI uses the signed query-context summary/series fragments described above rather than this snapshot polling path.

Query parameters:

| Parameter | Type | Default | Description |
|---|---|---|---|
| `preset` | string | `1h` | Snapshot range preset. Supported values: `1h`, `6h`, `24h`, `7d`, `30d`, `all` |

The snapshot is backed by `backend/internal/httpapi/management/stats/service.go` together with the aggregation types and query helpers in `backend/internal/domain/stats/snapshot.go` and `backend/internal/domain/stats/types.go`.

The snapshot is aggregated from persisted usage-event rows. Endpoint aggregates read the stored `usage_request_events.endpoint_label_snapshot` value and expose it as public `endpoint_label`, so historical labels survive later endpoint renames or deletion. `/api/stats/dashboard` remains a separate aggregate with a backend-computed `routing_health_map`; the current Observe UI uses query-context fragments. Exact request investigation remains on `/observe/requests`, while dashboard and other pages continue to use the shared stats routes below.

Response `200` includes `latency_trends` alongside `request_trends`, `token_usage_trends`, `token_type_breakdown`, and `cost_overview`. `latency_trends.hourly[]` and `latency_trends.daily[]` use the same series key/label shape as request trends; each point exposes `bucket_start`, `p50_ms`, and `p95_ms`. Empty latency buckets keep the bucket and return `null` percentile values.

`overview` token fields use the canonical disjoint caliber described in [Request Statistics](../statistics.md#request-statistics): `input_tokens` excludes cache-read and cache-creation input, `output_tokens` excludes reasoning output, and `cached_tokens` is the derived cache-read plus cache-creation aggregate. `token_component_basis` names that caliber (`"disjoint"`), and `uncategorized_tokens` reports `total_tokens` minus the sum of the components, clamped at zero. A positive `uncategorized_tokens` means upstreams supplied provider totals that the components cannot reconstruct - typically usage payloads carrying only a total - so the components and the total are expected not to add up in that case.

`GET /api/stats/requests/operations` is not part of the current management API.

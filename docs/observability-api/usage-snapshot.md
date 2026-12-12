# Usage Snapshot

[Back to observability api](../observability-api.md)

```
GET /api/stats/usage-snapshot
```

This snapshot supports API callers and debugging. The current `/observe?tab=trend` UI uses [signed Observe fragments](../statistics.md#dashboard-and-analytics-rest-polling).

Query parameters:

| Parameter | Type | Default | Description |
|---|---|---|---|
| `preset` | string | `1h` | Snapshot range preset. Supported values: `1h`, `6h`, `24h`, `7d`, `30d`, `all` |

The snapshot is aggregated from persisted usage events. `endpoint_statistics` uses the stored `endpoint_label_snapshot` as `endpoint_label`, so historical labels survive endpoint renames and deletion.

Response `200` includes `latency_trends` alongside `request_trends`, `token_usage_trends`, and `token_type_breakdown`. `latency_trends.hourly[]` and `latency_trends.daily[]` use the same series key/label shape as request trends; each point exposes `bucket_start`, `p50_ms`, and `p95_ms`. Empty latency buckets keep the bucket and return `null` percentile values.

`cost_overview` contains only two counts for successful requests: `priced_request_count` counts those marked `priced`, and `unpriced_request_count` counts the rest. `model_statistics` exposes the same counts per model. The window's `samples.cost_sample_count` and `samples.cost_missing_count` describe trusted cost evidence, not monetary totals.

`overview` token fields use the canonical disjoint caliber described in [Request Statistics](../statistics.md#request-statistics): `input_tokens` excludes cache-read and cache-creation input, `output_tokens` excludes reasoning output, and `cached_tokens` is the derived cache-read plus cache-creation aggregate. `token_component_basis` names that caliber (`"disjoint"`), and `uncategorized_tokens` reports `total_tokens` minus the sum of the components, clamped at zero. A positive `uncategorized_tokens` means upstreams supplied provider totals that the components cannot reconstruct - typically usage payloads carrying only a total - so the components and the total are expected not to add up in that case.

`GET /api/stats/requests/operations` is not part of the current management API.

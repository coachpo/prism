# Endpoint Model Statistics

[Back to observability api](../observability-api.md)

```
GET /api/stats/endpoints/{endpoint_id}/models
```

Query parameters:

| Parameter | Type | Default | Description |
| --- | --- | --- | --- |
| `preset` | string | `1h` | Time preset: `1h`, `6h`, `24h`, `7d`, `30d`, `all` |
| `from_time` | datetime | — | Optional explicit start time |
| `to_time` | datetime | — | Optional explicit end time |

Response `200` is an envelope `{items, scope, caliber, coverage, samples}` rather than a bare array. Each item supplies P50/P95 latency, priced/unpriced counts, trusted cost (including trusted zero), token totals and output-rate samples for the requested supported scope; missing samples remain null with explicit sample/missing counts.

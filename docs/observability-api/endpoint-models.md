# Endpoint Model Statistics

[Back to observability api](../observability-api.md)

```
GET /api/stats/endpoints/{endpoint_id}/models
```

Query parameters:

| Parameter | Type | Default | Description |
| --- | --- | --- | --- |
| `scope` | string | `final_execution` | `final_execution` or `route_attempt` |
| `preset` | string | `1h` | Time preset: `1h`, `6h`, `24h`, `7d`, `30d`, `all` |
| `from_time` | datetime | — | Optional explicit start time |
| `to_time` | datetime | — | Optional explicit end time |

Response `200` contains `{items, scope, caliber, coverage, samples}`. Each model row reports request and outcome counts, success rate, P50/P95 latency, token totals, average output rate and sample counts. Missing latency and output-rate measurements remain `null`. In `final_execution`, rows also report priced and unpriced request counts; these are `null` for `route_attempt`. Cost sample and missing counts are available both per row and across the endpoint.

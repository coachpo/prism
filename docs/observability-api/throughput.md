# Get Throughput Report

[Back to observability api](../observability-api.md)

```
GET /api/stats/throughput
```

Query parameters:

| Parameter | Type | Default | Description |
| --- | --- | --- | --- |
| `scope` | string | `ingress` | `ingress`, `final_execution`, or `route_attempt` |
| `preset` | string | `24h` | Actual-coverage-resolved time preset |
| `from_time` | datetime | — | Start of time range |
| `to_time` | datetime | now | End of time range |
| `ingress_model_id` | string | — | Requested-model filter for ingress scope |
| `final_target_model_id` | string | — | Resolved-model filter for final-execution scope |
| `attempt_target_model_id` | string | — | Resolved-model filter for route-attempt scope |
| `api_family` | string | — | Filter by runtime compatibility family (fixed enum) |
| `endpoint_id` | integer | — | Filter by endpoint ID |
| `terminal_target_id` | integer | — | Filter by actual Terminal Target ID |

Response `200`: Throughput summary plus time buckets (`average_rpm`, `peak_rpm`, `current_rpm`, `total_requests`, `time_window_seconds`, `buckets[]`) and the selected caliber, dataset coverage, and sample counts.

# Get Aggregated Statistics

[Back to observability api](../observability-api.md)

```
GET /api/stats/summary
```

Query parameters:

| Parameter | Type | Default | Description |
| --- | --- | --- | --- |
| `scope` | string | `ingress` | `ingress`, `final_execution`, or `route_attempt` |
| `from_time` | datetime | — | Start of time range. If omitted, returns all historical data. |
| `to_time` | datetime | now | End of time range |
| `group_by` | string | `none` | Scope-specific identity: `ingress_model`, `final_target_model`, `attempt_target_model`, `api_family`, `proxy_api_key`, `endpoint`, `terminal_target`, `attempt_trigger`, or `attempt_result` as allowed by the selected scope |
| `ingress_model_id` | string | — | Filter ingress scope by requested model |
| `final_target_model_id` | string | — | Filter final-execution scope by resolved leaf model |
| `attempt_target_model_id` | string | — | Filter route-attempt scope by the attempt's resolved leaf model |
| `api_family` | string | — | Filter by runtime compatibility family (fixed enum) |
| `endpoint_id` | integer | — | Filter by endpoint ID |
| `terminal_target_id` | integer | — | Filter by actual Terminal Target ID |

Unknown keys, ambiguous legacy model keys, and scope-incompatible group or filter values return typed `422` errors.

Response `200`:

```json
{
  "caliber": {
    "scope": "ingress",
    "grain": "ingress_request",
    "identity_basis": "ingress_model_id",
    "outcome_basis": "final_result",
    "latency_basis": "ingress_end_to_end",
    "cost_basis": "served_final_trusted_cost",
    "datasets": ["usage_request_events"]
  },
  "total_requests": 1500,
  "success_count": 1450,
  "error_count": 50,
  "success_rate": 96.67,
  "avg_response_time_ms": 850,
  "p95_response_time_ms": 2100,
  "total_input_tokens": 50000,
  "total_output_tokens": 120000,
  "total_tokens": 170000,
  "groups": [
    {
      "key": "gpt-4o",
      "total_requests": 800,
      "success_count": 790,
      "error_count": 10,
      "avg_response_time_ms": 750,
      "total_tokens": 90000
    }
  ],
  "coverage": { "usage_request_events": { "complete": true } },
  "samples": {
    "observation_count": 1500,
    "latency_sample_count": 1500,
    "latency_missing_count": 0,
    "cost_sample_count": 1400,
    "cost_missing_count": 50
  }
}
```

Ingress and final-execution summaries read finalized usage events; final-execution latency also uses retained request logs. Route-attempt summaries read only `row_kind=upstream` request-log rows and use `attempt_result` plus raw `attempt_duration_ms`.

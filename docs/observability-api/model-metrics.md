# Model Metrics (Batch)

[Back to observability api](../observability-api.md)

```
POST /api/stats/models/metrics
```

Request:

```json
{
  "model_ids": ["gpt-4o", "claude-3-5-sonnet"],
  "summary_window_hours": 24,
  "spending_preset": "last_30_days"
}
```

Response `200` returns each requested model once with `ingress`, `final_execution`, and `route_attempt` metric blocks. Each block contains `request_count`, nullable `success_rate`, nullable `p95_latency_ms`, nullable `known_cost_micros`, `caliber`, and sample/missing counts. Route-attempt cost is always null with `cost_basis=none`. Response-level quality coverage carries usage and request datasets; spending coverage carries usage evidence. Ingress and final-execution cost are non-additive groupings of the same served-final trusted fact.

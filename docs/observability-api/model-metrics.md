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

Response `200` returns each requested model once with `ingress`, `final_execution`, and `route_attempt` blocks. Each contains `request_count`, nullable `success_rate`, nullable `p95_latency_ms`, `caliber`, and `samples`.

- `summary_window_hours` (default 24) applies to observations, success rates and latency. `coverage.quality` describes the usage-event and request-log datasets.
- `spending_preset` selects the independent usage-event window for `samples.cost_sample_count` and `samples.cost_missing_count`. Use `today` or `24h` for the trailing 24 hours, `last_7_days` or `7d` for seven days, `last_30_days` or `30d` for 30 days (default), or `all` for retained history. There are no custom bounds for this window. See `coverage.spending.usage_request_events` for the effective bounds. A trusted zero counts as a sample. Route attempts have `cost_basis=none` and both cost counts are zero.

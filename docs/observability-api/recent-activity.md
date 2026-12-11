# Dashboard Recent Activity

[Back to observability api](../observability-api.md)

```
GET /api/stats/dashboard/recent-activity?limit=N
```

This mounted endpoint is a separate request-history-backed activity feed; the current Observe page uses its own activity fragment. It is not embedded in the dashboard snapshot. The default limit is `12`; the maximum limit is `50`. Rows are ordered by `(created_at DESC, request_log_id DESC)`.

Response `200`:

```json
{
  "generated_at": "2026-04-19T12:00:00Z",
  "activity_watermark": {
    "latest_request_log_created_at": "2026-04-19T11:59:59Z",
    "latest_request_log_id": 101
  },
  "items": [
    {
      "request_log_id": 101,
      "created_at": "2026-04-19T11:59:59Z",
      "ingress_model_id": "gpt-4o",
      "ingress_model_label": "GPT-4o",
      "attempt_target_model_id": "gpt-4o-mini",
      "attempt_target_model_label": "GPT-4o mini",
      "endpoint_id": 12,
      "endpoint_label": "Primary OpenAI",
      "status_code": 200,
      "response_time_ms": 403,
      "ttft_ms": 120,
      "completion_duration_ms": 403,
      "is_stream": true,
      "stream_outcome": "completed",
      "total_tokens": 1234,
      "total_cost_user_currency_micros": 1250000,
      "pricing_status": "priced",
      "unpriced_reason": null,
      "report_currency_symbol": "$"
    }
  ]
}
```

Recent activity links into request-log investigation by `request_log_id`. It does not define snapshot freshness, and activity publication does not force a dashboard snapshot rebuild.

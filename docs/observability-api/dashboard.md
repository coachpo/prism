# Dashboard Stats

[Back to observability api](../observability-api.md)

```
GET /api/stats/dashboard
```

This mounted aggregate API returns one backend-computed, stats-only aggregate snapshot for the effective profile, including overview metrics, API-family rows, and `routing_health_map`. It does not include recent request rows, request-log IDs, or request-log cursor data. Recent activity is served by `GET /api/stats/dashboard/recent-activity`. The current Observe UI uses the separate query-context fragments in [the Observe read contract](../statistics.md#dashboard-and-analytics-rest-polling) and does not consume this aggregate or render `routing_health_map`.

Query parameters: none. Unexpected keys return `422`. Snapshot freshness is ordered by lexicographic `snapshot_revision`; `source_watermark` is diagnostic only.

Response `200` (excerpt):

```json
{
  "generated_at": "2026-04-19T12:00:00Z",
  "snapshot_revision": "01JZ8Y3K2N4P6R8T0V1W2X3Y4Z",
  "source_watermark": {
    "latest_usage_event_created_at": "2026-04-19T11:59:58Z",
    "latest_usage_event_id": 345
  },
  "coverage_24h": {
    "from": "2026-04-18T12:00:00Z",
    "to": "2026-04-19T12:00:00Z"
  },
  "coverage_30d": {
    "from": "2026-03-20T12:00:00Z",
    "to": "2026-04-19T12:00:00Z"
  },
  "health": {
    "lag_seconds": 0,
    "stale": false,
    "stale_after_seconds": 120
  },
  "metric_snapshot": {
    "active_models": 12,
    "average_rpm": 0.7,
    "average_rpm_request_total": 42,
    "avg_latency": 523,
    "error_rate": 2.38,
    "p95_latency": 900,
    "priced_request_count": 40,
    "stream_share": 18.5,
    "success_rate": 97.62,
    "total_models": 14,
    "total_requests": 42,
    "unpriced_request_count": 2
  },

  "api_family_rows": [
    { "key": "openai", "total_requests": 42, "success_rate": 97.62 }
  ],
  "routing_health_map": {
    "nodes": [],
    "links": [],
    "endpointCount": 0,
    "modelCount": 0,
    "activeConnectionTotal": 0,
    "activeTerminalTargetTotal": 0,
    "trafficRequestTotal24h": 0
  }
}
```

`routing_health_map` is assembled by the backend from Default-profile model, access-target, endpoint, connection, and final-attributed usage-event data.

In `metric_snapshot`, traffic and latency metrics cover 24 hours. With no traffic, `avg_latency`, `error_rate`, `p95_latency`, and `success_rate` are `null`; counts stay numeric. The two pricing counts cover successful requests in the retained portion of the 30-day window: `priced_request_count` counts those marked `priced`, and `unpriced_request_count` counts the rest.

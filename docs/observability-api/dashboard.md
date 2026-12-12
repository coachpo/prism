# Dashboard Stats

This [statistics snapshot](../../backend/internal/domain/stats/dashboard_snapshot_builder.go) includes aggregate routing health, not request rows or cursors. Use [recent activity](recent-activity.md) for individual rows. [Observe](../statistics.md#dashboard-and-analytics-rest-polling) consumes independent fragments.

Send no query parameters. The [dashboard handler](../../backend/internal/httpapi/management/stats/dashboard_handlers.go) rejects unexpected keys with 422. Order freshness by lexicographic snapshot revision, not the diagnostic source watermark.

The traffic and latency metrics cover 24 hours. With no traffic, counts stay numeric while rates and latency measures are null. In the retained part of the 30-day window, `priced_request_count` counts successful requests marked `priced` and `unpriced_request_count` counts the other successful requests.

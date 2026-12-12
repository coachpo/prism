# Dashboard Stats

This [statistics snapshot](../../backend/internal/domain/stats/dashboard_snapshot_builder.go) includes aggregate routing health, not request rows or cursors. Use [recent activity](recent-activity.md) for individual rows. [Observe](../statistics.md#dashboard-and-analytics-rest-polling) consumes independent fragments.

Send no query parameters. The [dashboard handler](../../backend/internal/httpapi/management/stats/dashboard_handlers.go) rejects `window` with 422. Order freshness by lexicographic snapshot revision, not the diagnostic source watermark.

With no traffic keep counts numeric and rates and latency measures null.

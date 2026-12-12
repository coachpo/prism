# Dashboard Recent Activity

[Recent activity](../../backend/internal/domain/stats/dashboard_recent_activity.go) is a bounded request-log feed ordered newest first, breaking ties by descending request-log ID. Link that ID to exact investigation. A publication neither establishes freshness nor forces a [dashboard snapshot](dashboard.md) rebuild. Observe [Activity](observe-activity.md) uses finalized ingress instead.

Preserve absent status and duration. Prefer recorded upstream completion duration, including stream finalization, over an attempt fallback.

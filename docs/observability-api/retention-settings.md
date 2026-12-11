# Global Log Retention Settings

[Back to observability api](../observability-api.md)

```
GET /api/settings/log-retention
PUT /api/settings/log-retention
POST /api/maintenance/log-retention/preflights
POST /api/maintenance/log-retention/jobs
POST /api/maintenance/log-retention/jobs/{id}/cancel
POST /api/settings/log-retention/owner-drift-archive
```

These routes are global and do not use `X-Profile-Id`. They store the instance-wide retention policy and expose the destructive preflight → sealed manual job flow. Request-log, audit-log, statistics, and load-balance list/detail APIs are pinned to Default profile id `1`, but retention settings do not.

The policy uses a monotonic `revision` for CAS. `GET` returns the tagged current state; `PUT` is a full four-field replacement requiring `operation_id` and `expected_revision`. Destructive changes (enabling `null -> N` or shortening `M -> N, N < M`) require a fresh server preflight token plus keyword `DELETE` confirmation; extensions and `N -> null` are plain CAS. Legacy values above `36500` enter a `repair_required` tagged union and are never silently clamped or defaulted.

`GET` response (v2):

```json
{
  "state": "ready",
  "scope": "instance",
  "revision": "4",
  "updated_at": "2026-08-09T12:00:00Z",
  "server_now": "2026-08-09T12:00:00Z",
  "policies": {
    "request_logs_retention_days": 30,
    "audit_logs_retention_days": 7,
    "statistics_retention_days": 90,
    "loadbalance_events_retention_days": 30
  },
  "recommendations": [],
  "policy_generation": {},
  "configured_logical_cutoffs": {},
  "published_retention_floors": {},
  "retention_source_revision": {},
  "actual_coverage": {},
  "protection": {},
  "owner_drift_inventory": null
}
```

`actual_coverage` is the per-dataset owner projection consumed verbatim from `log_retention_policy_resources` via the shared `LoadRetentionSourceProjection` (Observe-owned source); it is never recomputed from policy days, `MIN/MAX(created_at)`, or a second Settings coverage route. Each projection binds the owner materialization cut: `source_revision`, `coverage_revision`, `coverage_hash`, `materialization_cut`, `retention_generation`, separate `fence_generation`, freshness, purge state, and explicit gaps. Policy/floor transitions refresh the affected owner projection in the same transaction; append-only runtime writers advance it in the same telemetry transaction; repair/fence transitions mark it dirty and require owner refresh. `protection` carries the Observe token TTL/grace projection for request/usage/event datasets and the embedded audit fence projection for `audit_logs`. Fresh installs seed all four retention fields `NULL`; existing values migrate unchanged.

Preflight (`POST /api/maintenance/log-retention/preflights`) is a read-only, single-use, body-only token flow with a discriminated union (`policy_change` full draft or `manual_cleanup` with `keep_days|cutoff|delete_all` selection). The response binds the exact affected-domain owner snapshots, bounded count/bytes/partition impact, resolved UTC cutoff, and a 5-minute token. Manual job creation (`POST /api/maintenance/log-retention/jobs`) accepts only `operation_id` + `preflight_token` + `confirmation.keyword`, durably seals the intent as a queued v2 job (`202` / `replayed=true` on exact replay), and never revokes coverage at acceptance. Execution freezes `purge_to_time` at the fence for delete-all, publishes `running|recovery_required` fail-closed states, and final publish advances the domain revocation epoch and floor (old Observe tokens then return `410 dataset_snapshot_revoked`). Manual queued jobs are cancellable; running manual purges return `409 purge_not_cancellable`; running automatic jobs accept `cancel_requested`.

`GET /api/management/jobs` (with `scope=global&type=log_retention`) lists/paginates durable v2 jobs with per-dataset `resource_key`, origin, state, cutoff/purge_to_time, policy revision/generation, progress checkpoints, and partition evidence. The job type is `log_retention`, uses `profile_id = 0`, and applies across the instance.

Retention drops whole daily child partitions whose upper bound is `<= cutoff/purge_to_time`, never current/future partitions; only the single child partition that overlaps the cutoff receives a bounded row delete, followed by `VACUUM (ANALYZE, PROCESS_TOAST TRUE)` on that boundary child. Audit rows keep weak request metadata; request-log retention never clears `request_log_id`, `request_log_created_at`, or `ingress_request_id`.

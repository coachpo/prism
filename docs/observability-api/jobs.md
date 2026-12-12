# Management Job Status and Cancel

Use `scope=global&type=log_retention` for instance-wide job list, detail, checkpoints, partition evidence and cancellation. Supply each qualifier once. Follow [keyset pages](../../backend/internal/httpapi/management/audit/job_routes.go) independently for progress and partition results. The [durable job](../../backend/internal/platform/managementjobs/retention_dto.go) owns status, not a browser snapshot or a profile's audit history.

Cancel via `POST /api/management/jobs/{job_id}/cancel` with those qualifiers and a body `operation_id`. Reuse it only for the same intent. Unknown or out-of-scope jobs return 404.

[Queued work](../../backend/internal/platform/managementjobs/retention_api.go) can be cancelled directly. A running automatic job can enter `cancel_requested`; a running manual purge returns `409 purge_not_cancellable` and must finish or recover. On `preflight_stale_before_execution`, obtain a [fresh preview](retention-settings.md) before resubmitting.

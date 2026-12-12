# Management Job Status and Cancel

Use `scope=global&type=log_retention` for instance-wide job list, detail, checkpoints, partition evidence and cancellation. Supply each qualifier once. Follow [keyset pages](../../backend/internal/httpapi/management/audit/job_routes.go) independently for progress and partition results. The [durable job](../../backend/internal/platform/managementjobs/retention_dto.go) owns status, not a browser snapshot or a profile's audit history.

Embedded and standalone evidence pages return `items: []` when no events or partition results exist yet. A read failure is not an empty page or a missing job. Discard both cursors when switching jobs.

Read [checkpoints](../../backend/internal/platform/managementjobs/retention_evidence.go) as effects of individual steps. Only publication reports `coverage_published`; neither a failed attempt nor `recovery_required` establishes success. Boundary batches count committed boundary operations, not dropped partitions or tombstones. Compare `terminal_result.published_floor` with the requested cutoff: a previous cleanup may already have published a later floor.

Cancel via `POST /api/management/jobs/{job_id}/cancel` with those qualifiers and a body `operation_id`. Reuse it only for the same intent. Reusing the ID for another job returns `409 operation_id_conflict` without cancelling that job. Unknown or out-of-scope jobs return 404.

[Queued work](../../backend/internal/platform/managementjobs/retention_api.go) can be cancelled directly. A running automatic job can enter `cancel_requested`; a running manual purge returns `409 purge_not_cancellable` and must finish or recover. On `preflight_stale_before_execution`, obtain a [fresh preview](retention-settings.md) before resubmitting.

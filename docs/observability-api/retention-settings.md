# Global Log Retention Settings

[Policy writes](../../backend/internal/httpapi/management/settings/retention_policy_routes.go) affect the entire instance. Submit the operation ID, last revision and a complete `policies` object. Omitting the object or any of its four fields returns `400` without changing the revision. Use an integer from 1 to 36500 days or explicit `null` to disable automatic cleanup for that dataset. A blank custom input is not a policy. Do not silently clamp [repair-required values](../../backend/internal/httpapi/management/settings/retention_settings_projection.go).

Enabling or shortening retention needs a fresh preflight and `DELETE` confirmation. Dismissing the confirmation or editing the draft discards the preview and typed keyword in Settings. Extending or disabling a policy still requires the revision guard.

If the save response is lost, replay the identical request with the original operation ID. A committed result can be recovered even after its preflight was consumed. Concurrent duplicates advance the revision only once. Reusing the ID for a different request returns `operation_id_conflict`.

Fresh installs default to no expiry; do not overwrite existing settings during migration. Use the [owner projection](retention-model.md) for actual coverage and protection, not configured days or the oldest remaining row.

[Preflight](../../backend/internal/httpapi/management/settings/retention_preflight.go) **writes** a sealed, expiring preview even though it does not purge data. Submit a complete policy draft or one manual selection (keep days, UTC cutoff or delete all). Check affected owner snapshots, impact precision and cutoff. Use the single-use token in the body with the matching operation and keyword before expiry. Restart on drift.

A [manual job](../../backend/internal/httpapi/management/settings/retention_manual_job.go) seals the preview rather than accepting a new cutoff. A 202 queues work without revoking coverage. Replay the same operation on a lost response, not a second deletion.

Inspect or cancel via [management jobs](jobs.md). See [retention](../log-retention.md) for execution-time fences and boundary cleanup.

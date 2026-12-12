# Log Retention

Retention for request logs, audit logs, usage events and load-balancing events is **instance-wide**. A profile header cannot narrow deletion. Distinguish [policy, published floor and actual coverage](observability-api/retention-model.md).

Use [Settings](../frontend/docs/dashboard.md#settings-and-access-control) for automatic policy, manual cleanup and job status. Refresh the job center explicitly. Beyond the [UI presets](../frontend/src/pages/settings/manualCleanup.ts), API callers can use a non-future [UTC cutoff](../backend/internal/httpapi/management/settings/retention_cutoff_format.go) ending in `Z`. Use the server's normalized instant for confirmation.

[Partition maintenance](../backend/internal/platform/logretention/maintenance.go) extends the horizon established before HTTP startup. The [job worker](../backend/internal/platform/managementjobs/scheduler.go) separately plans idempotent work using UTC calendar days, not rolling 24-hour subtraction.

## Destructive changes

Read current settings and actual coverage. Follow [policy preflight](observability-api/retention-settings.md) before enabling or shortening a retention period. Review affected owners and impact, confirm the exact policy and inspect scheduled work.

For one-time cleanup, preview the selected scope, confirm that sealed intent and inspect the [durable job](observability-api/jobs.md). Queued acceptance is not execution. Delete-all freezes its upper bound at the execution fence. Running and recovery-required purges fail closed; final publication advances revocation and the retention floor. Reload revoked snapshots.

## Partition Drop and Boundary Cleanup

Expiration uses half-open UTC boundaries. Drop only fully expired children, never current or future partitions. Limit row cleanup and its vacuum to the cutoff-overlapping child. Boundary row counts do not estimate partition drops. See [retained history maintenance](operations.md#retained-history-maintenance).

## Audit and Request Linkage

Requests and audits expire independently. Neither deletion cascades to the other. [Weak request metadata](observability-api/audit-retention.md) survives, but a detail link can stop resolving.

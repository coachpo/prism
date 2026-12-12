# Log Retention

Retention for request logs, audit logs, usage events and load-balancing events is **instance-wide**. A profile header cannot narrow deletion. Distinguish [policy, published floor and actual coverage](observability-api/retention-model.md).

Use [Settings](../frontend/docs/dashboard.md#settings-and-access-control) for automatic policy, manual cleanup and job status. Refresh the job center explicitly. Beyond the [UI presets](../frontend/src/pages/settings/manualCleanup.ts), API callers can use a non-future [UTC cutoff](../backend/internal/httpapi/management/settings/retention_cutoff_format.go) ending in `Z`. Use the server's normalized instant for confirmation.

[Partition maintenance](../backend/internal/platform/logretention/maintenance.go) extends the horizon established before HTTP startup. The [job worker](../backend/internal/platform/managementjobs/scheduler.go) separately plans idempotent work using UTC calendar days, not rolling 24-hour subtraction.

For request logs, usage and load-balancing events, [each scheduled cutoff](../backend/internal/platform/managementjobs/retention_planning.go) waits at least 48 hours after its own logical publication (token lifetime plus grace). The next UTC day advances the logical cutoff, not the scope or deadline of earlier work. A due job under the same dataset policy can [reclaim only its original, narrower interval](../backend/internal/platform/managementjobs/retention_automatic.go). Policy edits supersede pending work for the edited dataset. Cancelled jobs are not replayed. Audit uses its own reader and materializer fence.

## Destructive changes

Read current settings and actual coverage. Follow [policy preflight](observability-api/retention-settings.md) before enabling or shortening a retention period. Review affected owners and impact, confirm the exact policy and inspect scheduled work.

For one-time cleanup, preview the selected scope, confirm that sealed intent and inspect the [durable job](observability-api/jobs.md). Queued acceptance reserves the dataset, not permission to change a stale scope. The worker rechecks the sealed owners before execution. Delete-all freezes its upper bound with the execution fence. Recovery must reuse that bound, never the retry time. If an already fenced job lacks the bound, keep it blocked; a later cutoff could erase new evidence. Running and recovery-required purges fail closed; final publication advances revocation without moving the retention floor backwards. Reload revoked snapshots.

## Partition Drop and Boundary Cleanup

Expiration uses half-open UTC boundaries. Drop only fully expired children, never current or future partitions. Limit row cleanup and its vacuum to the cutoff-overlapping child. Boundary row counts do not estimate partition drops. See [retained history maintenance](operations.md#retained-history-maintenance).

After claim and any manual fence, [reclamation and publication](../backend/internal/platform/managementjobs/retention_reclaim.go) hold the resource and job locks through one transaction. This can delay concurrent cancellation and policy writes, but prevents a committed drop without its progress, coverage, audit readiness and terminal result. A failed publication rolls those steps back. A boundary vacuum runs after commit; its failure does not invalidate the published outcome.

## Audit and Request Linkage

Requests and audits expire independently. Neither deletion cascades to the other. [Weak request metadata](observability-api/audit-retention.md) survives, but a detail link can stop resolving.

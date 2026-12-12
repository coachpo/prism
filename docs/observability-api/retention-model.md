# Global Log Retention Data Model

[Retention source](../../backend/internal/domain/stats/retention_source.go) is authoritative per dataset across Settings, Observe, Requests and Audit. Distinguish the global policy revision, dataset policy and fence generations, configured UTC cutoff, published floor, actual coverage and physical reclamation. Neither configured days nor table extrema prove visibility.

A [single-use preflight](retention-settings.md) binds the operation, attempt, owner snapshots and expiry. A stored token hash is not a reusable token. Preserve request identity for lost-response replay and the [manual reservation](../../backend/internal/platform/managementjobs/retention_create.go) per dataset.

For legacy owner drift, use current evidence heads. Replacing a value must preserve its lineage. [Finalization](../../backend/internal/platform/startup/settings_schema_finalizer.go) requires converged or explicitly archived heads as well as the other safety gates; lease acquisition is not the final migration marker.

For scheduled request, usage and event cleanup, wait through the [Observe token lifetime and grace](../../backend/internal/platform/managementjobs/retention_planning.go). Audit uses its own [fence](../../backend/internal/domain/audit/retention_fence.go), not that fixed delay.

# Audit Handler Guidance

Delegate job execution to [management jobs](../../../platform/managementjobs/AGENTS.md).

- Enforce [bounded descending audit reads](../../../../../docs/observability-api/audit-logs.md) and resolve coverage with rows in the same repeatable-read transaction.
- Check request-time audit policy on linked lookups instead of treating disabled capture as an empty page.
- Serve only the stored byte prefix as a protected, non-cacheable attachment without decoding it.
- Require both [global retention qualifiers](../../../../../docs/observability-api/jobs.md), keeping signed evidence pages separate from profile jobs.
- Leave policy and enqueueing to settings; delegate cancellation to the platform state machine.

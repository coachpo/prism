# Management Jobs

Keep the requester profile of legacy `audit_delete` distinct from its instance-wide execution and the [global retention queue](../../../../docs/observability-api/jobs.md).

- Queue work through handlers; execute fenced reclaim, checkpoints and publication only in the worker.
- Use global UTC-day cutoffs with separate policy and fence generations; wait for manual reservations and exclude partition drops from row counts.
- Revalidate sealed manual owner evidence under dataset lock before fencing; terminate drift without retry or deletion and reuse the fence on recovery.
- Freeze delete-all at execution and publish revocation only at completion; preserve checkpoint, cancellation and error evidence across restart, retry and lost responses.
- Separate append-only coverage from policy and fence changes using the stats retention owner and audit reader/materializer fence.
- Preserve v1 drain and supersession, persisted `contract_version`, `v2_exact`, `superseded_by_v2_planning` and cursor domains during refactors.

Run from `backend/` for local changes and the relevant PostgreSQL-backed boundary:

```bash
go test ./internal/platform/managementjobs
go test ./tests/integration -run '^TestManualRetentionPreflightStaleBeforeExecutionIsTerminal$' -count=1
```

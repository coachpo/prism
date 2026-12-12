# Deployment acceptance

Use this check for upgrades affecting the image, bootstrap, migrations or retained-state behavior. Follow the [upgrade and recovery procedure](operations.md#back-up-upgrade-and-recover) for each instance. Compare the image, paired backup, migration prefix, data counts and health before proceeding to the next instance. A tag, a container health check or a local test alone is not deployment acceptance.

Use [read-only inspection](operations.md#deployment-inspection) only with the required authorization. A provider smoke request, an upgrade, a restore and each use of real credentials require separate permission.

## LAN acceptance: 2026-09-25

The acceptance record names `v1.1.21` (tag commit `ecad713f055f410befa95626b89bf1bf3844e112`), not a later checkout. The report in `b92d1fb166ae62fa27ed574a7864f7e0068444d7` does not establish a running image’s source SHA or supply per-command exit codes. The observations below are historical, not a new verification of database contents, backup restorability or registry availability.

Both instances were reported deployed and verified on 2026-09-25 at 00:57 UTC through SSH, selected Docker/Compose fields, PostgreSQL metadata, and the health, Requests, `/v1/models`, and loadbalance strategy list and preview APIs:

| Instance | App / PostgreSQL health | App version | Latest migration |
| --- | --- | --- | --- |
| `prism-a` | healthy / healthy | 1.1.21 | `000035_request_scoped_reroute` |
| `prism-b` | healthy / healthy | 1.1.21 | `000035_request_scoped_reroute` |

Both ran PostgreSQL 16.15 and the same app image, `ghcr.io/coachpo/prism:v1.1.21@sha256:5a33dc570a0aad6b5b8711b5bf83fdd29de15159c3f2762c9be01a0114c7c6c8`, reported pinned in each instance's Compose env file at the time, with independent databases and bind-mounted plaintext bootstrap files. Only the app containers were recreated; PostgreSQL kept running. Both app restart counters were zero at observation. Quiesced PostgreSQL and matching bootstrap backups were verified before each update; schema history, entity counts, and config hashes were preserved. Each instance passed a 300-second observation with 30 samples. No real-provider smoke was performed. Migration `000035_request_scoped_reroute` was applied by v1.1.18, deployed earlier that day and superseded by v1.1.20 and then v1.1.21; each upgrade kept the preceding schema history as a prefix. Tags `v1.1.16` and `v1.1.19` were reported as unpublished and not deployed.

## Direct-entry reclassification acceptance

When the [operator SQL, qualification rules or runbook](operations.md#direct-request-entry-reclassification) change, run the [source and state contract](../backend/tests/integration/direct_request_entry_reclassification_plan_test.go) from `backend/` in a Git checkout. Use the [disposable PostgreSQL harness](../backend/CONTRIBUTING.md#tests-and-build) only. It passes the exact SQL to `psql` in the harness container or to a local client for an external disposable harness without a container name.

```bash
go test -timeout 30m ./tests/integration -run '^TestDirectRequestEntryReclassificationPlan$' -count=1 -json
```

Last passed: `abd8d9607bf6e8ba65e50f2f2748078420869f2b`, macOS arm64, Go 1.26.12, disposable PostgreSQL 16, exit 0. All 19 cases passed: source binding and rollback-only preview, apply and repeat no-op with both existing and missing edges, and 16 rejected precondition, inventory, compatibility, graph and identity cases with unchanged state.

Instance execution is unverified. Only the authorized operator's before/after inventory, backup, no-op preview and [post-commit checks](operations.md#reclassification-post-commit-verification) establish that outcome.

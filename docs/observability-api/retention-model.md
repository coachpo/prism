# Global Log Retention Data Model

[Back to observability api](../observability-api.md)

- `log_retention_settings`: singleton `global` row with the four policy fields, monotonic `revision`, and `1..36500` `NOT VALID` CHECKs (finalizer-validated).
- `log_retention_policy_resources`: one row per dataset carrying `policy_generation`, separate semantic `fence_generation`, `settings_revision`, `configured_logical_cutoff` (UTC day-aligned, never `now - N*24h`), `published_retention_floor`, `retention_revocation_epoch`, `purge_state` (`idle|running|recovery_required|published|rolled_back`), `physical_reclaim_state`, and `desired_work_identity`. This row is the single retention source consumed by Observe query contexts, ordinary Requests reads, Audit coverage, manual purge final publish, and the Settings projection; consumers never re-derive a floor from policy days or `MIN(created_at)`.
- `log_retention_preflights`: single-use sealed destructive previews (token hash at rest, operation/attempt identity, exact affected-domain owner snapshots, expiry/consumed state).
- `management_jobs` v2 extension: `contract_version`, `operation_id`/`request_hash`, `origin`, `resource_key`, `purge_to_time`, `purge_state`, `stage`, `terminal_disposition`, legacy provenance fields, partition/boundary accounting, and the v2 state machine CHECKs plus one-manual-reservation partial unique index.
- `settings_mutation_operations`: durable operation/request identity for response-loss replay.
- `settings_migration_evidence` + `settings_owner_drift_inventory`: per-field current-head lineage for the three duplicated legacy `user_settings` retention columns; ordinary policy commits terminalize changed heads and append successors; the explicit finalizer gates on current `converged|archived` heads only.
- `settings_schema_transition`: singleton finalizer phase/lease state; `prism_migration_history` records the UXM-008 marker.
- `proxy_key_readiness_state` and immutable `auth_config_versions`: Proxy-owned counted key classification and Auth staged/effective pointer handoff. The readiness row is evaluated at one server-clock instant and includes the 30-second safe-active horizon.
- `pricing_migration_inventories`, chunked currency drafts, and migration ledgers: bounded Pricing-owner evidence for atomic reporting-currency epoch cutover and the unused-FX archive-only path. No Settings route authors FX mappings or fabricates pending prices.

Scheduled request/usage/loadbalance protection uses the Observe 24h token TTL + 24h grace; audit retention uses its own fence projection and never inherits a fixed 48h claim.

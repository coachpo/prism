# Data Model Reference

Use [ordered migrations](../backend/migrations) for schema, keys and indexes. The [normalized fixture](../backend/tests/integration/testdata/migrations/schema.sql) represents the SQL boundary, not the result of all startup finalizers. Inspect actual partition children and attached indexes when diagnosing a live database.

## Configuration ownership

Default profile 1 is the fixed management and published runtime namespace, not a selectable tenant. Preserve its startup invariants. Cross-profile resource lookup is not found; [global operations](api-reference.md#profile-context-semantics) have their own scope.

Use [native capabilities](runtime-api.md), not legacy probe variants, for model and target compatibility. Enforce text equality even on inactive relations and preserve absent text for image-only owners.

[Model targets and private bindings](management-api/targets.md) share one position sequence, not connection priority. Each row has one target. The schema allows at most one owner per connection; a valid Terminal Target has exactly one. Exclude orphans from planning. Enforce profile, family and cycle safety at the write boundary. Removing a binding removes its owner edge.

[Catalog and export bindings](catalog-and-export.md) are independent per model and do not determine runtime compatibility. Keep fixed source coordinates, source facts and nullable overrides separate. Refresh never rematches or clears overrides. Pi records the Prism identity independently of its directory coordinate; multiple models may share the latter. Preserve dropped-field evidence without rendering it. Check binding revision and edit identity on refresh.

[Rerouting](load-balancing.md) is not failure feedback. The [reroute migration](../backend/migrations/000035_request_scoped_reroute.sql) preserves an existing failure classification for 400 instead of assigning the same status to both sets.

Check retained [endpoint names](../backend/migrations/000004_endpoint_reference_metadata.sql) before narrowing: overlong names block upgrade rather than being truncated.

Routing windows belong to the binding and are removed with it. Replace the timezone and all windows together: individual wire windows have no durable identity. Both absent means unrestricted. A partial schedule must not authorize traffic.

[Pricing templates](management-api/pricing-templates.md) own immutable revisions. Keep cards, effective currency and selector evidence with the revision; reject inconsistent shapes or digests. One live template owns a catalog offering. Preserve provenance on retirement. Unlike routing schedules, price windows may cover the full week. Choose one entire card at the frozen planning instant, not at completion.

[Header blocking](management-api/header-blocklist.md) combines enabled system and profile rules. Do not equate visibility with edit authority or runtime enablement.

Profile preferences do not own global retention. [Currency migration](management-api/settings.md#currency-migration-owner-handoff) uses bounded inventories and immutable evidence. Historical FX remains a snapshot, not an editable mapping.

## Retained evidence

Profile attribution is immutable. A materialized ingress has one finalized usage event, linked by ingress identity to its retained rows. Real launches preserve their order, operation and actual upstream identity. A planned target may differ from the exit. Zero-launch diagnostics are not attempts. Only a confirmed winner supplies the final upstream name; no winner or missing historical identity must stay null.

Match the final attempt's [output-rate verdict](statistics.md) to the usage event. Legacy payloads lacking delivery evidence remain unknown rather than being quarantined or counted as zero.

Keep scrubbed stream detail on [exact reads](observability-api/request-detail.md) and [CSV](observability-api/request-export.md), not on aggregate usage events.

Use the selected revision's [pricing evidence](statistics.md#token-usage-and-cost) only where actually priced. Preserve legacy unknown currency attribution; neither a code nor an epoch retroactively proves provenance.

Usage reports preserve endpoint and key-name snapshots across rename and deletion. [Upgrade backfill](../backend/internal/platform/migrate/schema_guards.go) prefers matching historical request evidence before current endpoint data. [Request display](../backend/internal/domain/stats/request_logs.go) can instead prefer current endpoint information. Do not overwrite one with the other.

[Materialization](../backend/internal/httpapi/runtime/telemetry_persistence.go) aligns audit links with attempt timestamps and usage with the last request row when present. Commit related writes and usage updates together, without moving key-use observations backwards.

[Audit](audit.md) stores per-family policy as request-time evidence. Body capture requires audit; image content is redacted. A request link is weak, not a retention dependency.

[Events](management-api/load-balancing.md#events-and-incidents) preserve applicable policy thresholds at event time. [Timeline items](management-api/load-balancing.md#timeline-evidence) expose `policy_cycle_retry_attempt_limit` and `policy_ban_cumulative_retry_attempt_threshold`; [incident history](management-api/load-balancing.md#incidents) uses the unprefixed field names. Live state cannot establish which strategy applied in the past.

[Retention work](log-retention.md) is global. Even the profile attached to a [legacy audit job](../backend/internal/platform/managementjobs/audit_delete.go) identifies the requester, not a row-level purge filter. Preserve checkpoint history. Boundary deletion counts exclude dropped partitions.

Admission, retry, ban, latency, lease and rotation state belong to the current process. The compatibility tables cannot restore them after restart. A [cooldown reset](load-balancing.md#terminal-target-request-health) is narrower than a restart.

## Credentials and publication

Operator sessions rotate and revoke by family. The singleton points to versioned auth settings; staging an immutable version does not publish it. Use [effective settings](management-api/settings.md#update-auth-settings), not retired credential columns.

[Proxy keys](management-api/settings.md#proxy-api-keys) share the auth root, not the session lifecycle. Count unexpired keys for capacity, but publish only active, unexpired credentials. Rotation changes the secret in place, resets usage display and keeps identity. Hard deletion never rewrites retained identity or name. Distinguish identified, absent and unknown key attribution from whether access was enforced.

A cache generation is not proof of completed refresh. A committed management mutation, delivered alert and materialized request are separate [handoff boundaries](priority-enforcement.md).

History keeps immutable profile ownership and independent retention. Deleting a model, Endpoint or Terminal Target does not rewrite retained attribution. A Terminal Target's windows are owned by that binding; Endpoint and pricing-template references are protected from deletion while in use.

## Startup Migrations and Retained State

The [migration runner](../backend/internal/platform/migrate/runner.go) checks the required baseline and rejects a database ahead of the binary. Its supersession map preserves previously applied versions without replaying duplicate DDL. Verify recorded history, not just files on disk.

Upgrade boundaries that affect retained state:

- Pricing trust (`000008`–`000009`) and Requests/Audit observability (`000010`–`000011`) have finalize gates. The observability owner drains legacy outbox work and completes its three-domain backfill; SQL-only schema snapshots are not evidence that all startup finalizers have run.
- `000023_pricing_template_kind_cards` is fresh-only. It fails before destructive DDL if pricing or currency-migration tables contain retained rows; it does not convert those rows. The data and authorization policy remains in the [retained-data policy](../CONTRIBUTING.md#retained-data-and-compatibility-policy).

- Pi binding migrations `000027`–`000028` are additive. The second freezes `prism_model_id_at_bind` from the formerly identity-equal catalog coordinate, preserving an already-renamed model's drift instead of silently rebinding it.
- `000029` changes only the source-linked pricing-template uniqueness index to exclude soft-deleted templates. Retired template coordinates, cards, revisions and historical references survive; re-import can create a new live template.

- `000030` adds nullable output-delivery evidence; old rows and outbox payloads without it remain `unknown` in rate reads. `000031` backfills only uniquely owned Terminal Targets' upstream identities and leaves historical request/usage evidence `NULL`. It rejects multiple-owner anomalies before DDL.
- `000032` adds `direct_request_enabled` and preserves every existing model as a direct entry. Instance-specific reclassification is an operator SQL action, never a startup migration.

- The Settings startup finalizer validates retention evidence, removes duplicated `user_settings` retention columns and retired in-place auth credential columns, and publishes the final schema marker. The active owners are global retention policy and versioned auth configuration.

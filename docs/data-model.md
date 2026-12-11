# Data Model Reference

Scope: profile-isolated runtime and management model with pricing templates, profile-scoped explicit Ban Policy routing, retained compatibility hot-state schema, process-local runtime state, endpoint label snapshots, and user-agent client rules.

## Entity Relationship Diagram

```mermaid
erDiagram
    profiles ||--o{ model_configs : scopes
    profiles ||--o{ endpoints : scopes
    profiles ||--o{ connections : scopes
    loadbalance_strategies o|--o{ model_configs : selects_policy
    model_configs ||--o{ model_access_targets : owns_ordered_rows
    model_configs o|--o{ model_access_targets : referenced_model
    connections o|--o| model_access_targets : terminal_owner_edge
    endpoints ||--o{ connections : supplies_credentials
    connections ||--o{ connection_routing_windows : owns_windows
    pricing_templates o|--o{ connections : supplies_pricing
    pricing_templates ||--o{ pricing_template_revisions : owns_revisions
    pricing_template_revisions ||--o{ pricing_template_cards : owns_cards
    pricing_template_revisions ||--o{ pricing_template_windows : owns_price_windows
    model_configs ||--o| model_catalog_bindings : models_dev_metadata
    model_configs ||--o| model_pi_catalog_bindings : pi_export_metadata
    management_jobs ||--o{ management_job_events : records_progress
    app_auth_settings ||--o{ refresh_tokens : owns_sessions
```

Each access-target row points to either a Model Target or a Terminal Target. A Terminal Target has at most one owner edge; runtime excludes orphan compatibility rows. `position` belongs to the owner's complete mixed target list, and both target types share that order.

`request_logs`, `usage_request_events`, `audit_logs`, and `loadbalance_events` retain immutable profile attribution in daily partitions. Request/usage model, Terminal Target, endpoint, and proxy-key snapshots do not require the current configuration to exist. Audit-to-request references are weak metadata so their retention lifetimes remain independent. Process-local routing state is separate from these historical tables and from the retained compatibility state/lease tables.

## Table Definitions

Use this section for ownership and retained semantics, not for physical schema. See [the migration sources and normalized fixture](#selected-indexes-constraints-and-foreign-keys).

### `profiles`

Profiles are retained storage namespaces. Multi-profile management is frozen: management reads and writes are pinned to Default profile id `1`, while runtime loads the published Default profile id `1` snapshot.

Constraints and lifecycle rules:

- At most one row can have `is_active = true`; the partial unique index is not scoped by `deleted_at`.
- Startup invariants ensure Default profile id `1` exists and remains editable.
- Profile create, update, activate, and delete management routes are not exposed while multi-profile management is frozen.

### `model_configs` (profile-scoped)

Maps a model ID to fixed api family and routing behavior within one profile.

Constraints:

- `UNIQUE(profile_id, model_id)`.
- OpenAI models require at least one dimension: `openai_accepted_format` (`responses_only`, `chat_completions_only`, or `dual_native`) or `openai_image_operations` (`generations`, `edits`, or `generations_and_edits`). Pure image models keep text format `NULL`; non-OpenAI models keep both dimensions `NULL`.
- Every persisted OpenAI relation must connect identical text modes, including disabled or inactive relations. See [the text-mode contract](runtime-api.md#openai-native-mode-equality-strict) for the authoring errors and startup gate.
- Public model authoring uses ordered rows in `model_access_targets` to reach same-family model targets. Internal connection target rows own and route to Terminal Targets, Prism's product-facing model-private endpoint bindings.
- Runtime compatibility is checked against `api_family`.
- Exact facade routing, model-owned context capability, and overflow-promotion authoring fields are retired.

### `model_access_targets` (profile-scoped model access metadata)

Ordered access targets. Public authoring creates same-family model targets only. Internal connection targets are terminal ownership and routing edges from one source model to one Terminal Target, while model targets may chain until a Terminal Target is reached.

Constraints:

- `UNIQUE(source_model_config_id, position)` is the deferrable `uq_model_access_targets_source_position` constraint.
- `target_type` is `model` or `connection`, and each row references exactly one matching target model or target connection.
- Source and target rows must stay in the same profile and same `api_family`.
- Positions are normalized and validated as contiguous `0..N-1` across both target types in management contracts; creates append to the global mixed tail, delete compacts across types, enable/disable never moves a row, and `PATCH .../position` moves within the complete mixed list.
- Position is an ordering key only, not priority, tier, or weight. Duplicate positions reject before write.
- Obsolete public payload keys `weight` and `target_priority` reject in management model APIs. The fresh schema has no columns for those values. `connections.priority` remains a legacy read-compatibility column and never participates in access-target ordering.
- Runtime routing evaluates enabled mixed rows of both types by flat `position` and stable IDs: `single`, `fill-first`, and `round-robin` act on the same mixed peer set, Model Target rows recurse through the child model's own strategy, and direct Terminal rows contribute their own attempt.
- Go management validation rejects self-reference, cross-profile targets, cross-api-family targets, and cycles; these relationship semantics are not enforced by database triggers.

### `model_catalog_bindings` (management-only models.dev metadata)

One optional binding row per model carrying the fixed official models.dev offering coordinates plus two independent metadata projections. Catalog metadata is management-only presentation state: it never participates in `api_family` compatibility truth, capability gating, routing, or the runtime snapshot, and writes to this table never invalidate planning.

| Column group | Contents | Notes |
| --- | --- | --- |
| Coordinates | `provider_id`, `catalog_model_id`, `match_source`, `catalog_revision` (catalog ETag), `fetched_at` | `match_source` is `unique_match` or `manual`. One row per `model_config_id` (PK, FK -> model_configs ON DELETE CASCADE). Refreshes never re-guess coordinates |
| `source_*` | name/description/family/release_date/last_updated/knowledge, capability booleans, modalities JSONB arrays, limit bigints, `open_weights`, `status` | Replaced wholesale by explicit refreshes only; absent values stay NULL and explicit zeros stay `"0"`-equivalent typed values |
| `override_*` | The same field set, all nullable | Written only by operator overrides; refreshes never touch them; an explicit null override restores that field to its source value |
| Stamp | `updated_at` | Advanced on every write |

Constraints: CHECKs restrict statuses to the alpha/beta/deprecated enum, require modalities columns to be JSON arrays when present, and keep limits non-negative.

### `model_pi_catalog_bindings` (management-only pi.dev export binding)

One optional binding row per model freezing the selected pi.dev candidate coordinate for the [Pi client export](management-api/client-export.md#client-model-configuration-export) plus two independent metadata projections of its seven safe leaves. Independent of `model_catalog_bindings` above: neither table reads, rewrites, or reuses the other. This binding never participates in `api_family` compatibility truth, capability gating, routing, or the runtime snapshot; writes never invalidate planning.

| Column group | Contents | Notes |
| --- | --- | --- |
| Coordinates | `provider_id`, `catalog_model_id`, `api`, `prism_model_id_at_bind`, `bind_source`, `catalog_revision` (`sha256-…`, verified against the response body), `fetched_at` | `bind_source` is `single_candidate` or `manual`. One row per `model_config_id` (PK, FK -> model_configs ON DELETE CASCADE). `api` is CHECKed against the four Pi API literals. `prism_model_id_at_bind` is the non-null, non-empty Prism identity frozen at bind time; it is deliberately not CHECKed equal to `catalog_model_id`, because an explicit cross-directory bind makes them differ on purpose |
| `source_*` | `name` (text), `reasoning` (bool), `input` (JSONB array), `context_window`/`max_tokens` (bigint), `thinking_level_map` (JSONB object), `compat` (JSONB object), plus non-null JSONB-array `source_dropped_fields` | Replaced wholesale only by `pi/refresh/commit`; absent values stay NULL, while dropped paths remain sorted evidence and never render |
| `override_*` | The same seven fields, all nullable | Written only by `PUT .../pi/override`, validated through the same Pi 0.84.3 schema `RenderPi` enforces; refreshes never touch them; an explicit null override restores that field to its source value |
| Stamp | `updated_at` | Monotonic optimistic-lock token advanced on every actual write and required by refresh commit together with coordinate/API/revision |

Constraints: CHECKs restrict `api` to the four Pi API literals and `bind_source` to `single_candidate`/`manual`, require the metadata JSONB columns to be arrays/objects as applicable, require `source_dropped_fields` to be an array, require `prism_model_id_at_bind` to be non-empty, and keep every non-null `context_window`/`max_tokens` value positive as required by Pi 0.84.3. `000028_model_pi_binding_identity.sql` adds that snapshot column, backfills it from `catalog_model_id`, then makes it `NOT NULL`; it adds no unique constraint, so several Prism models may still reference one directory coordinate.

### `loadbalance_strategies` (profile-scoped reusable routing behavior)

Reusable explicit Ban Policy strategy objects attached by models within one profile.

Constraints and lifecycle rules:

- `UNIQUE(profile_id, name)`.
- Effective runtime policy resolves once per request from the attached strategy row.
- Supported routing families are `single`, `fill-first`, and `round-robin`.
- Ban Policy fields carry failure status codes, retry-window delay/backoff/jitter tuning, `cycle_retry_attempt_limit`, `ban_cumulative_retry_attempt_threshold`, and ban duration semantics.
- `reroute_status_codes` is request-scoped routing, not Ban Policy: it never writes runtime state. Migration `000035` gave retained strategies `{400}`, or `{}` when their failure status codes already contained `400`.
- Retry-cycle exhaustion is inclusive at `cycle_retry_attempts >= cycle_retry_attempt_limit`.
- Ban creation is inclusive at `cumulative_retry_attempts >= ban_cumulative_retry_attempt_threshold`; Prism does not derive the ban threshold from the cycle limit.
- `ban_mode = off` requires threshold and duration `0`; `temporary` requires threshold `>= cycle_retry_attempt_limit` plus positive duration; `until_reset` requires threshold `>= cycle_retry_attempt_limit` plus duration `0`.
- The loadbalance strategies page exposes a `Create Defaults` action that explicitly creates `Default single routing`, `Default fill-first routing`, and `Default round-robin routing` for Default profile id `1`.
- Strategies cannot be deleted while attached to one or more models.

### `endpoints` (profile-scoped credentials)

Reusable credential objects scoped to one profile.

Constraints and indexes:

- `UNIQUE(profile_id, name)`.
- Endpoint ordering is `lower(name), name, id`; migration `000004_endpoint_reference_metadata` removes the old display-only `position` column and index. Its name narrowing fails closed when a retained name exceeds 128 characters; it never truncates names.

### `connections` (profile-scoped Terminal Target storage)

Terminal Targets are represented as `connections` / `connection_id` in the compatibility API and database schema. Each compatibility connection row is owned by exactly one model through `model_access_targets.target_connection_id`, while endpoints remain reusable across many Terminal Targets.

Management read APIs mask values whose header name matches the fixed `safediag` sensitive-name rules, returning the `__prism_redacted__` sentinel plus a `custom_headers_redacted` name list; writing the sentinel back preserves the stored value, and a sentinel for an unknown header name is rejected with 422.

Indexes include `idx_connections_profile_family_active_priority` for family-scoped active candidate reads, `idx_connections_endpoint_id` for endpoint dependency checks, and `idx_connections_pricing_template_id` for template dependency checks.

Connection invariants:

- `api_family` is the compatibility source for access-target validation and runtime planning.
- Product-facing routing surfaces present these rows as Terminal Targets while persisted compatibility remains `connections` and `target_type = "connection"`.
- A connection can be referenced by exactly one model access target in the same profile.
- The partial unique index `uq_model_access_targets_connection_owner` enforces one owner for every non-null `target_connection_id`.
- Public model target authoring cannot attach Terminal Targets by ID. Model detail creates, updates, reorders, and deletes Terminal Targets through model-scoped routes.
- Deleting a Terminal Target removes its owning `model_access_targets.target_connection_id` row in the same operation.
- Connection create/update contracts do not allow client-written `priority`; model-specific ordering changes flow through `/api/models/{model_config_id}/targets/{target_id}/position`.
- OpenAI Terminal Targets require at least one of `openai_text_capability` or `openai_image_capability`. Pure image targets keep the text dimension `NULL`; non-OpenAI targets keep both dimensions `NULL`.
- `openai_text_capability` is connection-owned; it matches the owner model's declared text mode, including null for image-only models. [The native contract](runtime-api.md#openai-native-mode-equality-strict) defines matching, dispatch and failure behavior.
- `openai_probe_endpoint_variant` is retained for existing rows; live Terminal Target authoring uses `openai_text_capability` for OpenAI runtime planning.
- A connection with zero rows in `connection_routing_windows` has no time restriction and routes exactly as it did before routing schedules existed. Existing rows migrated with `routing_schedule_timezone` `NULL` and no window rows, so the feature is inert until configured.
- `routing_schedule_timezone` and the window rows are written and cleared together. A timezone with no windows, or windows with no timezone, is refused by the write paths and compiles to an unresolvable schedule at runtime, which excludes only that one connection.

### `connection_routing_windows` (profile-scoped routing windows)

Half-open `[start_minute, end_minute)` intervals during which a Terminal Target may be selected. Appended as 2.6A rather than renumbering the sections that follow.

Index `idx_crw_profile_connection` on `(profile_id, connection_id)` serves the batch reads, which are always profile-scoped.

Routing window invariants:

- `ON DELETE CASCADE` is intentional and follows the runtime-state and lease tables: a window is part of a connection rather than a reference to one, so deleting the connection must take its windows with it.
- Rows are rewritten whole on every schedule write. A wire window has no stable identity, the row count is bounded at 32, and the PATCH contract is whole-field replacement, so a delete-then-insert matches the contract exactly.

### `pricing_templates` (profile-scoped reusable token pricing identity)

`pricing_templates` is the logical, profile-scoped identity that can be attached to many Terminal Targets. It intentionally contains no price columns: the append-only `pricing_template_revisions` table below is the sole price source. The live logical row stores `id`, `profile_id`, `name`, `description`, `created_at`, `updated_at`, `current_revision_id`, `deleted_at`, and `name_identity`, with `UNIQUE(profile_id, name)` for active names. `current_revision_id` points at the current revision of the same template.

Catalog linkage: optional `catalog_provider_id` + `catalog_model_id` columns record the single models.dev offering a template was imported from. A partial unique index (`uq_pricing_templates_catalog_offering`) allows exactly one live source-linked template per offering, so repeated imports of the same offering reuse that template instead of creating duplicates.

### `pricing_template_revisions` (append-only typed revision)

A revision is the immutable metadata and selector boundary. `template_kind` is `standard`, `tiered`, or `peak_valley` and is never combined with another kind. Price values live only in `pricing_template_cards`; schedule rows live only in `pricing_template_windows`.

| Revision field | Meaning |
| --- | --- |
| `template_kind` | Explicit mutually-exclusive discriminator; `NOT NULL` |
| `tier_input_tokens_above` | Positive threshold only for `tiered`; selection is strict `basis > threshold` |
| `pricing_schedule_timezone` / `pricing_schedule_digest` | Required only for `peak_valley`; digest is SHA-256 of sorted duplicate-free `mask,start,end` LF rows |
| `revision_source` / `catalog_revision` | `manual` (default for retained and hand-authored rows) carries no catalog revision; `catalog` requires the source revision. Catalog imports create append-only revisions. |
| currency/revision fields | Existing epoch attribution, effective boundary, append-only provenance and version identity |

`pricing_template_cards(revision_id, template_kind, card_role, ...)` has one complete five-component card for `standard`; `tier_base` and `tier_above` for `tiered`; or `peak` and `offpeak` for `peak_valley`. Composite foreign keys and deferred revision shape guards enforce the role set and specialty NULL/configured parity. Child rows are append-only and a post-commit digest mismatch fails closed.

`pricing_template_windows(revision_id, weekday_mask, start_minute, end_minute)` uses ISO weekdays, half-open wall-clock intervals, and `end_minute > 1440` for cross-midnight windows. The union of windows selects `peak`; the complement selects `offpeak`; full-week coverage is valid and zero windows are invalid for `peak_valley`. Window evaluation uses the user-authored IANA timezone and the frozen ingress `planningReferenceNow`, never completion time. Runtime selects the complete card before usage/FX/missing-component checks and never proportionally splits a request at a boundary.

Token costing consumes canonical disjoint token components: input, cache-read input, cache-creation input, output, and reasoning. The selected card is the only price source for all five component calculations.

### `header_blocklist_rules` (mixed scope)

Header blocklist is split between global system rules and profile-scoped user rules.

Constraints:

- System rule: `is_system = TRUE` implies `profile_id IS NULL`.
- User rule: `is_system = FALSE` implies `profile_id IS NOT NULL`.
- User rule uniqueness: `UNIQUE(profile_id, match_type, pattern)`.

### `user_settings` (profile-scoped singleton)

Per-profile costing/report display preferences.

The Settings finalizer removes the three duplicated per-profile retention columns after their evidence gates pass. Global policy lives only in `log_retention_settings`; the SQL migration golden snapshot is captured before that startup finalizer.

### Retired FX authoring

`endpoint_fx_rate_settings` belonged to the historical baseline only. Migration `000009_pricing_cost_trust_finalize` drops that authoring table after classifying its evidence. The live contract has immutable Pricing migration inventories and evidence pages; Settings cannot create, update, or delete FX mappings. Historical request/usage rows retain their own FX snapshot fields and source identity.

### `request_logs` (partitioned immutable profile attribution)

Telemetry rows have immutable profile attribution captured at request start. Captured upstream attempts in materialized execution envelopes produce one row each. Telemetry-eligible target-resolution or native-compatibility planning failures carrying `PlanningFailure`, plus execution failures accepted by the runtime telemetry path, produce synthetic failure rows without an endpoint or connection. The table is range-partitioned by UTC `created_at` day. The partition-compatible primary key is `(created_at, id)`, with `id` still sequence-backed for lookup convenience.

Request-log semantics:

- Each captured upstream attempt in a materialized execution envelope writes one row, not one row per incoming runtime request.
- Target-resolution/admission failures write a synthetic row with `row_kind=planning|admission` and `gateway_status_code`; runtime planning/admission failures are persisted through the telemetry path with a `prism_<stage>_failure` code.
- Earlier errors such as malformed request bodies, unknown models, and API-family mismatches do not carry `PlanningFailure` and do not write synthetic history.
- When all launched transport attempts fail and execution returns its terminal `502`, all launched attempt rows are preserved with typed `attempt_result` facts and safe transport diagnostics; `attempt_budget_exhausted` (64-launch cap) is a gateway terminal code in the usage event.
- Unsupported or wrong-method requests rejected by the operation registry write no request log, audit log, usage event, or telemetry-outbox row.
- The new writer never writes the legacy `status_code`/`response_time_ms` columns, which remain nullable projections for pre-v2 rows. `billable_flag` and `priced_flag` were removed by migration `000009`.
- `ingress_request_id` groups the rows created by one incoming runtime request.
- Output-rate evidence (000030) is written once per request on the final attempt row: the runtime classifies progressive visible text/tool-output delivery (strict per-operation allowlists for OpenAI Chat/Responses, Anthropic, and Gemini; usage, terminal, control, reasoning, and image payloads never count) and persists the same `output_rate_state`, `output_rate_reason`, `output_delivery_event_count`, and `output_delivery_span_ms` verdict to the final attempt row and the usage event. A rate is measured only for completed streams with at least two visible output events whose first-to-last span reaches 50ms, a usable output-token numerator, and no reasoning-token misalignment; non-streaming text, Images, non-text operations, incomplete streams, and insufficient evidence are `unmeasurable`/`not_applicable` with a reason. Every read surface derives tok/s only from `state=measured` rows as `output_tokens * 1000.0 / output_delivery_span_ms` and averages measured samples with equal weight; historical rows (evidence NULL) and legacy v2/provisional outbox payloads materialize as `unknown` and never enter an average. The thresholds are writer policy, never schema constraints.
- `attempt_number` preserves retry/failover ordering within that group.
- `model_id` records the requested model ID while `resolved_target_model_id` records the final target model ID selected for that attempt.
- `upstream_model_id` records the selected Terminal Target's frozen identity on every real upstream attempt. It is never reconstructed from the live connection or either logical model identity; planning, admission, legacy, and historical rows remain `NULL`.
- `operation_name` is nullable in the schema for compatibility, but materialized rows for registered operations, including synthetic failures, carry a non-empty canonical operation name. Registry rejection creates no row and therefore has no persisted operation name.
- `operation_name` and `request_path` remain ingress-led. `upstream_operation_name`, `operation_translation_mode`, and `upstream_request_path` are additive upstream attribution. Current OpenAI attempts are native and use `none`/NULL; historical translation values remain intact.
- `selected_terminal_target_id` can differ from `connection_id` when the planner selected one terminal target but execution later failed over to another attempt.
- `stream_error_detail` is exposed only by exact request-log detail reads. List and dashboard recent-activity payloads expose `stream_outcome` and `stream_error_kind` without detail text.
- Prism prices only observed usage. `STREAM_USAGE_UNAVAILABLE` marks interrupted or no-terminal stream rows where required tokens are absent; completed streams missing required usage keep `MISSING_TOKEN_USAGE`.
- Token usage fields are canonical disjoint components. `input_tokens` is base input only, `output_tokens` is base output only, and cache-read input, cache-creation input, and reasoning output stay in their split fields.
- A successful priced row persists the five concrete strings from exactly one selected card. Attempt, non-2xx, unresolved, missing-usage, and unpriced rows do not copy any card's prices. Explicit `"0"` is configured free pricing; absent/invalid card data or missing FX stays unpriced with `MISSING_PRICE_DATA`.

### `usage_request_events` (partitioned immutable usage attribution)

Usage-event rows are the finalized source for the unified statistics snapshot. The table is range-partitioned by UTC `created_at` day and uses `(created_at, id)` as its partition-compatible primary key.

Usage-event semantics:

- One row captures the finalized usage event for each materialized telemetry envelope and feeds the statistics snapshot.
- `ingress_request_id` preserves the stable request-group identifier shared with the attempt-level `request_logs` rows for the same incoming runtime request.
- `upstream_model_id` is copied only from the executor-confirmed final/winner attempt. Zero-launch and no-winner events keep `NULL`, and old outbox-v2 payloads without the field materialize normally as `NULL` rather than being quarantined or inferred.
- `operation_name` is nullable in the schema for compatibility, but registered-operation envelopes materialize a non-empty canonical operation name. Operation-registry rejection creates no usage event.
- Output-rate evidence mirrors the final attempt row's verdict (000030): the same state, reason, event count, and delivery span are written to both tables, legacy outbox rows without evidence fields normalize to `unknown` with reason `unknown_missing_evidence` instead of quarantining, and statistics consumers average only `state=measured` rows.
- `proxy_api_key_name_snapshot` preserves display intent even if the key name later changes.
- Runtime label capture uses the endpoint name, then base URL, then `Endpoint N`, then `Unknown Endpoint`. Synthetic failures use `Unknown Endpoint`.
- `endpoint_label_snapshot` preserves the endpoint display label used by usage snapshots, spending, and Top Endpoints, even if the endpoint is later renamed or deleted. Public stats payloads expose this stored value as `endpoint_label`.
- Upgrade backfill prefers the latest matching request-log endpoint description, then that request log's base URL, then the current endpoint name, current endpoint base URL, `Endpoint N`, and finally `Unknown Endpoint`.
- Request-log list/detail display does not use this usage snapshot. It prefers the current endpoint name, current endpoint base URL, the request log's historical base URL, `Endpoint N`, then `Unknown Endpoint`.
- Usage events keep the final stream outcome and error kind for aggregate explanation, but not `stream_error_detail`.
- Usage events copy canonical disjoint token totals, runtime pricing results, selected-terminal-target metadata, and additive ingress/upstream operation attribution. Aggregate `cached_tokens` is derived from cache-read plus cache-creation input tokens rather than stored as its own runtime component.
- Live runtime telemetry writes `currency_attribution=identified` explicitly. Queued payloads and retained rows predating the field stay `legacy_unknown`; the finalized chain projection reads that provenance instead of re-inferring it from epoch or currency code.
- Explicit `"0"` pricing contributes zero-cost component micros on priced events. Rows with absent or invalid pricing snapshots, or missing FX data, remain unpriced with `MISSING_PRICE_DATA`.

Telemetry materialization:

- Runtime handlers hand telemetry to `runtime_telemetry_outbox` for durable or scheduled background processing; the request path does not directly insert the historical tables.
- The materializer transaction inserts `request_logs`, matching `audit_logs`, one `usage_request_events` row, and proxy-key usage together, then deletes the processed outbox row.
- Each audit row receives its linked request-log timestamp. The usage event timestamp aligns with the last request-log attempt timestamp; proxy-key `last_used_at` and `last_used_ip` updates are monotonic within that transaction.

### `audit_logs` (partitioned immutable profile attribution)

Audit rows for upstream attempts with immutable profile attribution. The table is range-partitioned by UTC `created_at` day and uses `(created_at, id)` as its partition-compatible primary key. Audit-to-request linkage is weak so audit rows can outlive request-log partitions.

Audit-link semantics:

- `request_log_id`, `request_log_created_at`, and `ingress_request_id` are retained as weak metadata.
- Request-log retention does not clear weak-link metadata. Audit list/detail responses expose `request_log_missing=true` only when `request_log_id` and `request_log_created_at` are both non-null and the `(profile_id, request_log_id, request_log_created_at)` tuple no longer resolves.
- Audit retention and request-log retention are independent global jobs.
- When body capture is enabled, every audit-enabled attempt can store its upstream request body. Only the final attempt can store the captured upstream response body.
- OpenAI audit capture stores native upstream request and response bodies.
- Both request and response headers use the fixed safe-diagnostic scrubber plus the effective Header Blocklist. Text bodies can retain sensitive user content; image-operation bodies apply payload redaction before persistence (see [Request Audit Logging](audit.md#audit-concept)).

### `profile_api_family_audit_settings` (profile-scoped audit policy)

One row per profile and API family controls whether runtime attempts create audit metadata and whether bodies may be stored.

Constraints:

- `UNIQUE(profile_id, api_family)`.
- `audit_capture_bodies` requires `audit_enabled`.
- Management `PUT /api/settings/audit` full-replaces the three supported family rows for Default profile id `1`.
- Runtime snapshots load policy by profile and model `api_family`; request-time booleans are copied into existing request-log and audit-log provenance fields.

### `loadbalance_events` (partitioned immutable profile attribution)

Persistent record of retry-window, ban, recovery, and admission transitions. The table is range-partitioned by UTC `created_at` day and uses `(created_at, id)` as its partition-compatible primary key.

Event snapshot semantics:

- Ban Policy event rows keep immutable SQL storage snapshots in `policy_cycle_retry_attempt_limit` and `policy_ban_cumulative_retry_attempt_threshold` from the strategy evaluated at event time.
- Event list/detail APIs expose those snapshots as `cycle_retry_attempt_limit` and `ban_cumulative_retry_attempt_threshold` so the public payload matches the strategy contract.
- `cycle_retry_attempts`, `cumulative_retry_attempts`, and `last_retry_delay_ms` are constrained non-negative. A policy cycle limit is `1..50`; a policy ban threshold is `0..500` and, when nonzero alongside a cycle limit, is not lower than that limit.
- The runtime ensures the daily `loadbalance_events` partition before inserting an event.
- Event lists are scoped by `profile_id` and `model_id`. Incident lists include only `banned`, `unbanned`, `recovered`, and `retry_exhausted` history, while active bans are supplied from process-local runtime state.
- Current-state records do not store strategy threshold fields; policy thresholds belong to immutable event snapshots from the owner model's strategy.
- Historical events can explain inclusive threshold behavior even after a strategy changes later.

### `log_retention_settings` (global singleton)

Global normal-retention policy for partitioned log tables.

Retention is global across profiles. Whole expired UTC-day partitions can be dropped; only the cutoff-overlapping child gets bounded row cleanup. Historical log layouts are not rewritten into current partitions. See [retention policy](log-retention.md) for action and visibility semantics and [retained history maintenance](operations.md#retained-history-maintenance) for catalog inspection and child-only vacuum.

### `management_jobs` (durable management work queue)

Durable queue for broad management operations. Log-retention jobs are global and use `profile_id = 0`. Audit-delete jobs retain the requesting profile ID for ownership and API lookup, but execution delegates to global `audit_logs` partition retention without a profile predicate.

Job execution semantics:

- The low-priority management-jobs worker checks configured retention policies every five seconds and creates table/day-idempotent global retention jobs.
- `audit_delete` stores a requesting profile ID but rewrites its execution scope to `audit_logs` partition retention without applying that profile ID as a row predicate.
- `rows_deleted` and `management_job_events.rows_deleted` count only rows removed from the cutoff-overlapping boundary partition. Rows removed by dropping whole partitions are represented in `progress_json.dropped_partitions`, not in the row count.

### `management_job_events`

Append-only event stream for management job status and progress.

### `routing_connection_runtime_state` (retained compatibility schema, `UNLOGGED`)

Retained compatibility schema for historical runtime-state rows. The production hot path does not read or write this table. It remains `UNLOGGED` in the baseline migration, but live admission, retry, ban, and latency state is held by `LocalRuntimeStateStore` in the backend process.

Constraints:

- `UNIQUE(profile_id, connection_id)`.
- Admission and retry counters are non-negative.
- `ban_mode` is restricted to `off`, `temporary`, or `until_reset`.
- `last_failure_kind` is restricted to `transient_http`, `connect_error`, or `timeout` when present.

The columns document the retained schema only. They do not describe the current production state source.

### `routing_connection_runtime_leases` (retained compatibility schema, `UNLOGGED`)

Retained compatibility schema for historical runtime leases. The production hot path does not read or write lease rows; live in-flight accounting is process-local.

Constraints:

- `lease_kind` is restricted to `stream` or `non_stream`.

### `app_auth_settings` (singleton)

Global operator authentication identity and version-publication pointers. Effective mode, username, password hash, and session version are read from `auth_config_versions`; the Settings finalizer drops the retired in-place `auth_enabled`, `username`, `password_hash`, and `token_version` columns after their evidence gates pass.

`auth_config_versions` stores `subject_key`, unique generation identity, desired `enabled|disabled` mode, username, password hash, session version, lifecycle state (`staged|effective|unusable|superseded`), creation-operation identity, and the Proxy readiness proof. Credential content is versioned; publication advances the singleton's effective pointers rather than editing a credential in place. Retained email fields and the earlier `effective_auth_generation`/`auth_transition_*` fields remain compatibility storage, not the active configuration source.

### `refresh_tokens`

Cookie-backed management sessions with family rotation and revocation.

### `proxy_api_keys`

Runtime data-plane credentials.

Rotation and expiry semantics:

- Creation is limited to 100 unexpired rows. Inactive but unexpired rows still count; expired rows do not.
- Rotation replaces the secret on the same row. The row id is the stable identity of a logical key, so retained request and usage attribution stays continuous across rotations. It preserves name, notes, creator, active state, expiry, and `created_at`; increments `rotation_count`; stamps `rotated_at`; and clears `last_used_at`/`last_used_ip`. The counted key set never changes, so rotation at the 100-row limit needs no headroom. An inactive or already expired key cannot rotate.
- Update can disable a key or set its expiry. Runtime publication includes only keys that are both active and unexpired.
- Delete is a hard delete. Retained history is unaffected: `request_logs` and `usage_request_events` attribute through the FK-free `proxy_api_key_id_snapshot` and `proxy_api_key_name_snapshot` columns, which are never rewritten by a lifecycle mutation.
- Proxy-key use updates `last_used_at`, `last_used_ip`, and `updated_at` monotonically, so an older telemetry event cannot overwrite a newer usage observation.

### Additional Live Platform Tables

These live tables are internal platform state rather than primary product configuration surfaces. They remain part of the active schema and are owned by their platform packages.

| Table | Scope | Key columns and purpose |
| --- | --- | --- |
| `user_agent_client_rules` | system global or profile-scoped | `id`, nullable `profile_id`, `name`, `pattern`, `enabled`, `is_system`, `created_at`, `updated_at`; scope is constrained so system rows have `profile_id IS NULL` and user rows have `profile_id IS NOT NULL`. User patterns may repeat; system patterns are unique. Patterns are validated regular expressions and evaluated case-insensitively. Enabled user rules sort before enabled system rules, then by id, for display classification. System rules may only change `enabled` and cannot be deleted; user rules are mutable and deletable. `client_rule_id` resolves an enabled in-scope rule and filters only non-empty caller User-Agent values, never upstream User-Agent values. |
| `login_throttle_ledger` | auth singleton support | Composite PK `(subject_key, remote_address)`, `failure_count`, failure timestamps, `locked_until`, timestamps; tracks login throttling state |
| `management_outbox` | management side effects | `id`, `operation_id`, `event_type`, aggregate identity/version, unique `dedupe_key`, `payload`, status `pending | processing | retry | succeeded | failed_permanent`, attempt/lock fields, actor/trace metadata, timestamps |
| `runtime_cache_generations` | runtime cache freshness | Composite PK `(domain, scope_type, scope_id)`, `version >= 0`, `updated_at`, `updated_by`, and `reason`; generation vectors make runtime snapshots fail closed or refresh when management mutations advance cache state |
| `runtime_telemetry_outbox` | profile-scoped runtime side-effect handoff | `id`, `profile_id`, `ingress_request_id`, `payload`, `created_at`; durable runtime telemetry handoff rows are materialized by background workers and then deleted |
| `alert_webhook_outbox` | durable failover incident webhook delivery | `id`, `event_type`, `payload_json`, unique `idempotency_key`, status `queued | sending | sent | dead`, attempt count, max attempts, next attempt, lock fields, sent/dead-letter timestamps, last error, timestamps; payloads carry`event_type`,`connection_id`,`endpoint_id`,`model_id`, optional`banned_until_at`, and`occurred_at` |
| `loadbalance_round_robin_state` | retained compatibility schema | `id`, `profile_id`, `model_config_id`, `next_cursor`, timestamps, `next_cursor >= 0`, and unique `(profile_id, model_config_id)`. Production round-robin cursors are process-local and this table is not used by the hot path. |

## Selected Indexes, Constraints, and Foreign Keys

The [ordered migrations](../backend/migrations) own column types, defaults, keys and indexes. The [normalized schema fixture](../backend/tests/integration/testdata/migrations/schema.sql) verifies the supported SQL migration boundary, not the completion of every startup finalizer. Inspect live partition children when diagnosing index availability; partitioned index declarations and attached indexes govern current and future children.

History keeps immutable profile ownership and independent retention. Deleting a model, Endpoint or Terminal Target does not rewrite retained attribution. A Terminal Target's windows are owned by that binding; Endpoint and pricing-template references are protected from deletion while in use.

## Relationship and Ownership Rules

- Profile-scoped entities include `model_configs`, `model_access_targets`, `loadbalance_strategies`, `endpoints`, `connections`, `connection_routing_windows`, `pricing_templates`, `user_settings`, Pricing migration inventories/drafts, `profile_api_family_audit_settings`, `runtime_telemetry_outbox`, requesting-profile `audit_delete` jobs, user `header_blocklist_rules`, and user `user_agent_client_rules`.
- `routing_connection_runtime_state`, `routing_connection_runtime_leases`, and `loadbalance_round_robin_state` retain profile identifiers as compatibility schema, but they are not the production runtime-state source.
- `app_auth_settings` is the singleton auth root for `refresh_tokens` and `proxy_api_keys`.
- `request_logs`, `usage_request_events`, `audit_logs`, and `loadbalance_events` keep immutable `profile_id` attribution and are not rewritten when the runtime profile snapshot changes.
- `request_logs.ingress_request_id` is the canonical operator drill-in key for grouped request investigation.
- `audit_logs` intentionally has no foreign key to partitioned `request_logs`; its request identifiers are weak historical metadata.
- Cross-profile resource lookups are treated as not found (`404`) because management scope is pinned to Default profile id `1`.
- Private connection create/update must enforce profile consistency between the connection and endpoint references. The single owner is enforced through `model_access_targets.target_connection_id`.

## Deletion and Retention Semantics

- Profile deletion routes are not exposed while multi-profile management is frozen.
- Historical telemetry/audit retention is independent; routine profile delete does not erase historical attribution rows.
- Proxy-key hard deletion does not change retained identity or name snapshots. The attribution verdict distinguishes `identified`, `none` and `unknown`; request-time authentication enforcement is separate evidence.
- Partition retention can drop whole UTC-day child tables and delete only the cutoff-overlapping boundary rows; deletion counts do not estimate rows removed by partition drops.

## Runtime Isolation Notes

- Proxy routing always resolves against frozen Default profile id `1`.
- Production creates a fresh `LocalRuntimeStateStore` on process startup. Connection admission counters, Ban Policy state, latency signals, connection round-robin cursors, and access-target round-robin cursors live in process memory.
- The process-local store scopes connection state by profile and connection, and round-robin state by profile/model or profile/source-model/strategy/target-set. A normal restart, crash, or replacement process loses all of this state.
- Production does not reload, reconcile, compact, or repair process-local state from `routing_connection_runtime_state`, `routing_connection_runtime_leases`, or `loadbalance_round_robin_state`.
- Management current-state and active-ban reads query the process-local provider. The [operator cooldown reset](load-balancing.md#terminal-target-request-health) clears only retry and ban fields; it does not reset round-robin.
- Failures are classified as `transient_http`, `connect_error`, or `timeout`; retryable HTTP responses use the same retry-window delay/backoff/jitter policy path as transport failures.
- Ban Mode thresholding uses cumulative retry attempts for the private connection owned by the terminal model path.
- Non-retryable client errors do not force-clear existing process-local current state; successful `2xx` responses clear local retry and ban state for the connection.
- Header blocklist at runtime is resolved as: all enabled system rules + enabled user rules for frozen Default profile id `1`.
- Routing-window eligibility is a pure function of the stored configuration and the request instant. It reads no process-local state, is not cached, and requires no cache-generation bump: a window opens and closes purely because the clock advanced. Precision is the request arrival instant within one process; across processes it is bounded by clock skew between them and by the timezone database each one resolves against.

## Startup Migrations and Retained State

`platform/migrate/runner.go` applies the baseline and ordered migrations recorded in `prism_schema_migrations`; it rejects existing application tables without the required baseline and rejects database versions ahead of the binary. Its explicit supersession map preserves historical version identities while skipping duplicate pre-renumber pricing/observability DDL.

Upgrade boundaries that affect retained state:

- Pricing trust (`000008`–`000009`) and Requests/Audit observability (`000010`–`000011`) have finalize gates. The observability owner drains legacy outbox work and completes its three-domain backfill; SQL-only schema snapshots are not evidence that all startup finalizers have run.
- `000023_pricing_template_kind_cards` is fresh-only. It fails before destructive DDL if pricing or currency-migration tables contain retained rows; it does not convert those rows. The data and authorization policy remains in the [retained-data policy](../CONTRIBUTING.md#retained-data-and-compatibility-policy).
- Pi binding migrations `000027`–`000028` are additive. The second freezes `prism_model_id_at_bind` from the formerly identity-equal catalog coordinate, preserving an already-renamed model's drift instead of silently rebinding it.
- `000029` changes only the source-linked pricing-template uniqueness index to exclude soft-deleted templates. Retired template coordinates, cards, revisions and historical references survive; re-import can create a new live template.
- `000030` adds nullable output-delivery evidence; old rows and outbox payloads without it remain `unknown` in rate reads. `000031` backfills only uniquely owned Terminal Targets' upstream identities and leaves historical request/usage evidence `NULL`. It rejects multiple-owner anomalies before DDL.
- `000032` adds `direct_request_enabled` and preserves every existing model as a direct entry. Instance-specific reclassification is an operator SQL action, never a startup migration.
- The Settings startup finalizer validates retention evidence, removes duplicated `user_settings` retention columns and retired in-place auth credential columns, and publishes the final schema marker. The active owners are global retention policy and versioned auth configuration.

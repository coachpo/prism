# Load balancing API

[Management API](../management-api.md) · [Registered routes](../../backend/internal/httpapi/management/loadbalance/service.go) · [Routing and Ban Policy](../load-balancing.md)

All routes use Default profile id `1`. The compatibility header `X-Profile-Id` does not select another profile. See [shared HTTP behavior](../api-reference.md) for authentication and write requirements. Path IDs are positive integers. Resources outside the profile return `404`.

## Strategies and defaults

| Method and path | Success |
| --- | --- |
| `GET /api/loadbalance/strategies` | `200` array of strategies, default first, then ascending `id` |
| `GET /api/loadbalance/strategies/{strategy_id}` | `200` one strategy |
| `POST /api/loadbalance/strategies` | `201` created strategy, initially not the default |
| `PUT /api/loadbalance/strategies/{strategy_id}` | `200` updated strategy; replaces the policy, preserving default status |
| `DELETE /api/loadbalance/strategies/{strategy_id}` | `200` `{"deleted":true}` |

### Write and response fields

Create and update take the same JSON object. A minimal request is `{"name":"Primary","legacy_strategy_type":"fill-first"}`. Omitted optional policy fields take their defaults **on both writes**. Unknown fields and invalid policy values return `400`; duplicate names return `409`. Strategy mutations can return `503 routing_owner_unavailable` when routing writes are unavailable.

| Field | Default | Rules |
| --- | --- | --- |
| `name` | Required | Nonblank after trimming, unique in the profile |
| `legacy_strategy_type` | Required | `single`, `fill-first`, or `round-robin` |
| `failure_status_codes` | `[401,403,408,422,429,500,502,503,504,529]` | Unique integers 100–599; `null` and `[]` also select the defaults |
| `reroute_status_codes` | `[400]` minus failure codes | Unique integers 400–499 except 429, disjoint from failure codes. `null` uses the default; `[]` disables rerouting |
| `retry_base_delay_ms` | 5000 | Integer 0–86400000 |
| `retry_backoff_multiplier` | 2 | Number 1–10 |
| `retry_jitter_ratio` | 0.2 | Number 0–1 |
| `retry_max_delay_ms` | 900000 | Integer 1–86400000 |
| `cycle_retry_attempt_limit` | 3 | Integer 1–50 |
| `ban_mode` | `off` | `off`, `temporary`, or `until_reset` |
| `ban_cumulative_retry_attempt_threshold` | 0 | Zero for `off`; otherwise an integer from `cycle_retry_attempt_limit` through 500 |
| `ban_duration_seconds` | 0 | Integer 1–86400 for `temporary`; zero otherwise |

Both code lists are sorted. A failure code contributes to target feedback. A reroute code advances just this request without incrementing retry or ban counters. Cycle exhaustion and the cumulative ban threshold are inclusive.

The [strategy response](../../backend/internal/httpapi/management/loadbalance/types.go) contains the normalized fields above plus read-only `id`, `profile_id`, `is_default`, `attached_model_count`, `created_at`, and `updated_at`. Change the default through the dedicated endpoint.

Deletion checks direct attachments first. An attached strategy returns `409` with `detail.message` and `detail.attached_model_count`; reassign those models first. An unattached default returns `409 default_strategy_replacement_required` with `detail.default_strategy_id`; select another default before deleting it.

### Built-in strategies

`POST /api/loadbalance/strategies/defaults` takes no body. It creates missing [canonical strategies](../../backend/internal/domain/loadbalance/canonical_strategies.go), preserving an existing default. Without a default it selects the built-in fill-first strategy. A canonical name occupied by a different policy aborts the whole operation with `409 canonical_strategy_conflict` and `detail.conflicting_names`.

Example `200` response:

```json
{
  "created": [
    {"canonical_name": "Default fill-first routing", "strategy_id": 12},
    {"canonical_name": "Default round-robin routing", "strategy_id": 13}
  ],
  "existing": [{"canonical_name": "Default single routing", "strategy_id": 11}],
  "default_strategy_id": 12,
  "default_changed": true,
  "complete": true
}
```

`complete` covers the three built-ins. Read the strategy list to obtain full policies and custom strategies.

### Select the default

`PUT /api/loadbalance/strategies/{strategy_id}/default` requires `{"expected_default_strategy_id":12}`. Send `null` as the field value when expecting no default. An omitted or invalid value returns `400`.

`200` returns `{default_strategy_id, previous_default_strategy_id, changed}`; the previous ID can be null. Selecting the current default returns `changed:false` even on replay with an obsolete expectation. Otherwise a mismatch returns `409 default_strategy_changed` with `detail.current_default_strategy_id`. Reload and confirm the new choice. Selecting a default does not reassign existing models.

### Inspect attached models

`GET /api/loadbalance/strategies/{strategy_id}/models` accepts `limit` (1–100, default 25) and `cursor`. The `200` object contains `strategy_id`, `attached_model_count`, `items`, `has_more`, and nullable `next_cursor`. Items are directly attached models, including disabled ones: `{model_config_id, model_id, display_name, is_enabled}`, ordered by lowercased display name then config ID.

Keep the same strategy and page size. Invalid or mismatched cursors return `422 cursor_scope_mismatch`. A changed profile planning generation returns `409 impact_cursor_stale`, even if the attached models have not changed. Restart from page one.

### Preview retry behavior

`POST /api/loadbalance/strategies/preview` accepts a policy draft with optional `name`. It simulates consecutive failures from clean state without saving the draft or sending traffic.

The `200` response contains `normalized_policy` and these [preview fields](../../backend/internal/domain/loadbalance/retry_preview.go) at the top level:

- `steps`: up to five entries with `failure_ordinal`, `cycle_retry_attempt`, `cumulative_retry_attempt`, `nominal_delay_ms`, `jitter_min_delay_ms`, `jitter_max_delay_ms`, `cycle_exhausted`, and nullable `ban_transition` (`mode`, `duration_seconds`).
- `shown_step_count`, `has_more`, `termination_reason` (`cycle_exhausted`, `ban_transition`, or `five_step_limit`), and `cycle_exhaustion_after_attempt`. Here `has_more` means the five-step cap truncated the projection.
- `ban_projection`: `mode`, `cumulative_retry_attempt_threshold`, nullable `transition_at_cumulative_failure`, and `duration_seconds`.

## Current state and reset

`GET /api/loadbalance/current-state` reads this backend process, independently of any event window. The configured cohort follows enabled access-target edges from enabled models. Optional object filters are `model_id` (the owning model's string ID, not an ancestor's), `endpoint_id`, and `terminal_target_id` (positive integers). A filter matching no targets yields an empty `200` page.

`state` accepts repeated or comma-separated `available`, `retry_wait`, `banned`, and `unobserved` values. It filters rows, not completeness. `limit` is 1–100 (default 50). Pass `next_cursor` as `cursor`, retaining the same object filters and page size. Results are ordered by lowercased model label, model ID, model config ID, then target ID. Restart after `422 cursor_scope_mismatch` or `409 current_state_cursor_stale` (configuration changed).

The [response](../../backend/internal/domain/loadbalance/current_state_global.go) contains `generated_at`, `scope:"process"`, `instance_id`, string `configuration_revision`, `completeness`, `items`, `has_more`, and nullable `next_cursor`.

- `completeness` reports `state` (`no_config`, `ready`, `partial`, or `unobserved`), `complete`, `configured_target_count`, `observed_target_count`, `unobserved_target_count`, and `observed_subset_counts` (null for partial coverage).
- Items have `model` (numeric `model_config_id`, string `id`), `endpoint` and `terminal_target` (numeric `id`), each with `label` and `configured`. An `observation_state` of `unobserved` means runtime fields are null, not zero or available.
- Observed rows report `state`, `available`, retry and ban data, last failure and success, response-header latency, `qps_window_started_at`, `qps_window_request_count`, in-flight counts and timestamps. Policy thresholds belong to the event-time strategy. The independent `routing_schedule` is present even for unobserved rows: `configured`, `timezone`, nullable `open`, `unresolved`, nullable `next_open_at`, and `next_open_at_known`.

### Reset a connection's cooldown

`POST /api/loadbalance/current-state/{connection_id}/reset` takes no body. It clears retry counters, timing, last failure and ban state. It preserves QPS, in-flight counters, last success, latency, and round-robin position.

`200` returns `{connection_id, cleared, state}`. `cleared:false` means nothing changed. Without local state, `state` is null; otherwise it is the [flat post-reset snapshot](../../backend/internal/domain/loadbalance/service.go), with `connection_id`, `window_started_at`, `window_request_count`, in-flight counts, retry, ban, failure, success, latency, state and timestamp fields. An unknown connection returns `404`.

## Events and incidents

### Freeze the window

`POST /api/loadbalance/events/query-context` takes JSON such as `{"requested_preset":"24h"}`. Use `1h`, `6h`, `24h`, `7d`, `30d`, `all` (from the event retention floor), or `custom`. Custom windows require RFC 3339 `custom_from_time` and `custom_to_time`, with a positive duration of at most 30 days. Invalid input returns `400`.

`200` returns `query_context`, `requested_preset`, `event_bounds` (inclusive `from_time`, exclusive `to_time`), `coverage`, `source_status`, and `generated_at`. Use the signed context for both list and detail reads within 15 minutes.

### List and inspect events

| Method and path | Success |
| --- | --- |
| `GET /api/loadbalance/events` | `200` object with `generated_at`, `coverage`, `source_status`, `items`, `has_more`, and nullable `next_cursor` |
| `GET /api/loadbalance/events/{event_id}` | `200` one timeline item, or `404` if absent from the context window |

Both require the `query_context` query parameter. List filters are optional:

| Parameter | Values |
| --- | --- |
| `model_id`, `endpoint_id`, `terminal_target_id` | Event-time public model ID (not the display label), positive endpoint ID, positive connection ID |
| `event_type` | `retry_scheduled`, `retry_exhausted`, `banned`, `unbanned`, `recovered`, `admission_rejected` |
| `failure_kind` | `transient_http`, `connect_error`, `timeout` |
| `admission_reason` | `qps_limit`, `max_in_flight_stream`, `max_in_flight_non_stream` |
| `sort_order` | `desc` (default) or `asc`, by creation time then event ID |
| `limit`, `cursor` | 1–100 (default 50); use the previous page's `next_cursor` |

Event types, failure kinds and admission reasons accept repeated or comma-separated values. Preserve the normalized value order, filters, window, sort and limit across pages. A malformed cursor, a scope mismatch or a changed planning generation returns `422 cursor_scope_mismatch`. Start again without the cursor.

A missing context or invalid filter returns `400`; an invalid context returns `422 invalid_query_context`. Obtain a fresh context after `410 query_context_expired` or `410 dataset_snapshot_revoked`. Retry after cleanup for `503 event_purge_in_progress` or `503 request_log_purge_in_progress`.

### Timeline evidence

`coverage` carries `complete` and `gaps`; the context also reports retention metadata. Window coverage does not guarantee every transition was recorded. `source_status` reports `delivery:"best_effort"`, `transition_ledger_complete:false`, and nullable `dropped_event_count`.

Each [timeline item](../../backend/internal/domain/loadbalance/event_dto.go) contains:

- Decimal string `event_id`, `created_at`, `event_type`, nullable `failure_kind` and `admission_reason`, plus `summary:{version:1,code,params}`. The code is `loadbalance.<event_type>`. Render the variant's parameters according to `evidence_state` (`complete` or `legacy_incomplete`).
- `model`: the nullable public string `id` is distinct from the nullable integer `model_config_id`. With only a public ID recorded, attribution is `identified` but `configured` is null.
- `endpoint`: the integer `id` may be null. A missing model or endpoint ID means `attribution:"unattributed"` and `configured:null`.
- `terminal_target`: `id` is the recorded integer connection ID and attribution is `identified`, even after deletion. A deleted target has `configured:false`. An existing target has `configured:true` even if unnamed or ownerless; `owner_model_config_id` is null without a resolvable owner. All three entities carry a display `label`.
- `cycle_retry_attempts`, `cumulative_retry_attempts`, `next_retry_at`, `last_retry_delay_ms`, `ban_mode`, `banned_until_at`, `last_success_at`, and the immutable, nullable `policy_cycle_retry_attempt_limit` and `policy_ban_cumulative_retry_attempt_threshold` snapshots.
- `request_context_filters` for nearby requests: `schema_version:1`, `kind:"contextual_window"`, `correlation:"not_exact"`, `from_time`, `to_time`, `model_id`, `endpoint_id`, and `terminal_target_id`. The event's ±15-minute window is clipped to the request retention floor and current time. Without overlap the filters are null and `request_context_unavailable_reason` is `request_retention_no_overlap`.

### Incidents

`GET /api/loadbalance/incidents` accepts positive `limit` (default 50) and `since_hours` (default 24). The `200` response combines `generated_at` with two independent sources:

- `active_bans`: process-local bans in the same flat snapshot shape as reset's `state`. The history window and limit do not restrict current bans.
- `recent_events`: newest first, limited to `banned`, `unbanned`, `recovered`, and `retry_exhausted`. These [flat events](../../backend/internal/domain/loadbalance/event_service.go) use numeric `id`, `profile_id`, `connection_id`, nullable `model_id` and `endpoint_id`, unprefixed `cycle_retry_attempt_limit` and `ban_cumulative_retry_attempt_threshold`, and a text `summary:{event,reason,operation,cooldown}`.

See [log retention](../log-retention.md) for global policy and one-time cleanup. A cleanup job's acceptance is not completion.

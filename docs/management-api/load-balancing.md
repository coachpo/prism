# Loadbalance API

[Back to management api](../management-api.md)

Wire field definitions and route names are owned by [the backend source](../../backend/internal/httpapi/management/loadbalance).

Loadbalance APIs are pinned to Default profile id `1`; `X-Profile-Id` is accepted for compatibility and ignored.

## List Loadbalance Strategies

```
GET /api/loadbalance/strategies
```

Response `200`: Array of strategy objects in the effective profile scope.

## Create Loadbalance Strategy Defaults

```
POST /api/loadbalance/strategies/defaults
```

No request body.

This endpoint is pinned to Default profile id `1` and creates the canonical explicit Ban Policy defaults for that profile only: `Default single routing`, `Default fill-first routing`, and `Default round-robin routing`.

Response `200`:

```json
{
  "items": [
    {
      "id": 12,
      "profile_id": 1,
      "name": "Default fill-first routing",
      "legacy_strategy_type": "fill-first",
      "failure_status_codes": [401, 403, 408, 422, 429, 500, 502, 503, 504, 529],
      "reroute_status_codes": [400],
      "ban_mode": "off",
      "retry_base_delay_ms": 5000,
      "retry_backoff_multiplier": 2.0,
      "retry_jitter_ratio": 0.2,
      "retry_max_delay_ms": 900000,
      "cycle_retry_attempt_limit": 3,
      "ban_cumulative_retry_attempt_threshold": 0,
      "ban_duration_seconds": 0
    }
  ],
  "created_count": 1,
  "created_names": ["Default fill-first routing"],
  "existing_names": ["Default single routing"]
}
```

The response includes the full current strategy list in `items` plus creation metadata so the caller can tell which canonical rows were created versus already present.

Returns `409` when one or more canonical default names are already occupied by non-canonical strategies in Default profile id `1`. In that case, `detail` is an object with `message` and `conflicting_names`.

## Create Loadbalance Strategy

```
POST /api/loadbalance/strategies
```

Request:

```json
{
  "name": "round-robin-primary",
  "legacy_strategy_type": "round-robin",
  "failure_status_codes": [401, 403, 408, 422, 429, 500, 502, 503, 504, 529],
  "reroute_status_codes": [400],
  "ban_mode": "temporary",
  "retry_base_delay_ms": 45000,
  "retry_backoff_multiplier": 3.5,
  "retry_jitter_ratio": 0.2,
  "retry_max_delay_ms": 720000,
  "cycle_retry_attempt_limit": 3,
  "ban_cumulative_retry_attempt_threshold": 6,
  "ban_duration_seconds": 1800
}
```

Response `201`: Created strategy object.

Validation rules:

- `name` must be unique within the effective profile scope.
- `legacy_strategy_type` must be `single`, `fill-first`, or `round-robin`.
- `failure_status_codes` values must be unique valid HTTP status integers (`100..599`); the backend sorts them before persistence and response serialization.
- `reroute_status_codes` values must be unique 4xx integers (`400..499`) other than `429`, disjoint from `failure_status_codes`; the backend sorts them. Omitted, the set is `[400]` minus any code already in `failure_status_codes`; an explicit `[]` disables rerouting. A reroute status moves the same request to the next candidate without runtime failure feedback: no retry-window write, no retry or ban counting. When no later candidate produces a response, the client receives the last rejection's original status, headers, and body (kept within the failed-response sampler bounds), and the launch after a rejection carries `attempt_trigger = reroute`.
- Retry-window delay, backoff, jitter, max delay, and cycle retry attempt limit must stay within backend bounds.
- `cycle_retry_attempt_limit` is optional; omitted create/update payloads default it to `3`. When provided, it must be from `1` to `50`.
- `ban_mode` is `off`, `temporary`, or `until_reset`.
- `ban_mode = "off"` requires `ban_cumulative_retry_attempt_threshold = 0` and `ban_duration_seconds = 0`.
- `ban_mode = "temporary"` requires `ban_cumulative_retry_attempt_threshold` from `1` to `500`, `ban_cumulative_retry_attempt_threshold >= cycle_retry_attempt_limit`, and `ban_duration_seconds` from `1` to `86400`.
- `ban_mode = "until_reset"` requires `ban_cumulative_retry_attempt_threshold` from `1` to `500`, `ban_cumulative_retry_attempt_threshold >= cycle_retry_attempt_limit`, and `ban_duration_seconds = 0`.
- Runtime retry-cycle exhaustion is inclusive: `cycle_retry_attempts >= cycle_retry_attempt_limit` schedules the retry-window transition.
- Runtime banning is inclusive and explicit: `cumulative_retry_attempts >= ban_cumulative_retry_attempt_threshold`. Prism never derives the ban threshold from `cycle_retry_attempt_limit`.
- Outbound provider requests carry no connection or timeout limits; `runtime.sideEffects.attemptTimeout` applies to scheduler-owned runtime activity handoff work rather than per-strategy fields.

## Get Loadbalance Strategy

```
GET /api/loadbalance/strategies/{strategy_id}
```

Response `200`: Strategy object in the effective profile scope.
Returns `404` when the strategy does not exist in the effective profile.

## Update Loadbalance Strategy

```
PUT /api/loadbalance/strategies/{strategy_id}
```

Request: Full replacement of mutable strategy fields using the same shape as create.
Response `200`: Updated strategy object.

Strategy responses include the persisted explicit Ban Policy strategy document:

```json
{
  "id": 12,
  "profile_id": 1,
  "name": "round-robin-primary",
  "legacy_strategy_type": "round-robin",
  "failure_status_codes": [401, 403, 408, 422, 429, 500, 502, 503, 504, 529],
  "reroute_status_codes": [400],
  "ban_mode": "temporary",
  "retry_base_delay_ms": 45000,
  "retry_backoff_multiplier": 3.5,
  "retry_jitter_ratio": 0.2,
  "retry_max_delay_ms": 720000,
  "cycle_retry_attempt_limit": 3,
  "ban_cumulative_retry_attempt_threshold": 6,
  "ban_duration_seconds": 1800,
  "attached_model_count": 2,
  "created_at": "2026-03-25T08:00:00Z",
  "updated_at": "2026-03-25T08:05:00Z"
}
```

## Delete Loadbalance Strategy

```
DELETE /api/loadbalance/strategies/{strategy_id}
```

Response `200`: `{ "deleted": true }`.
Returns `409` when the strategy is still attached to one or more models; the response detail includes `attached_model_count`.

## List Current Loadbalance State for a Model

```
GET /api/loadbalance/current-state
```

Every query parameter is optional and acts as a filter; there is no required
parameter and no existence check. `model_id` matches the **public model id
string**, not the numeric config id, and selects the connections that model
directly owns — a connection reached through a Model Target belongs to the child
model that owns it. An identifier that matches nothing returns `200` with an
empty cohort and `completeness.state = "no_config"`, never `404`; `404` is
reserved for path-addressed resources.

The response is an envelope carrying `generated_at`, `scope`, `instance_id`,
`configuration_revision`, `completeness`, `items`, `has_more` and `next_cursor`.
Each item nests `model`, `endpoint` and `terminal_target` identities alongside
`observation_state` and the nullable runtime fields; a row the process has not
observed reports `observation_state: "unobserved"` with those fields null rather
than synthesized zeros.

State is derived from the connection-global Ban Policy runtime state: `until_reset`
bans stay `banned` until the reset endpoint clears them; temporary bans stay
`banned` until `banned_until_at`; retry windows stay `retry_wait` until
`next_retry_at`; otherwise the connection is `available`. Items expose QPS and
in-flight admission counters plus live retry-cycle counters, and intentionally
omit `cycle_retry_attempt_limit` and `ban_cumulative_retry_attempt_threshold`
because current state is connection-global while policy thresholds belong to the
model strategy snapshot recorded on events. Note that the admission counters only
advance while the matching limit is configured and positive.

The exact field set is fixed by the contract tests in
`backend/tests/contract/loadbalance_observe_contract_test.go`, which run under CI;
this section describes intent and does not restate the payload.

## Reset Current Loadbalance State for a Connection

```
POST /api/loadbalance/current-state/{connection_id}/reset
```

Returns `connection_id`, `cleared`, and the post-reset `state` snapshot, so the
caller can calibrate the row it just reset without a second read. `cleared=false`
means no process-local state existed for that connection, which is a success.

Reset clears the process-local retry window, next retry timing and ban state. It
does not clear in-flight or QPS admission counters, and it does not move the
round-robin cursor. This state is ephemeral and is lost on backend restart;
retained SQL runtime-state tables are compatibility schema, not the production
hot path.

## List Loadbalance Events

```
GET /api/loadbalance/events
```

Query parameters:

| Parameter | Type | Default | Description |
| --- | --- | --- | --- |
| `model_id` | string | — | Filter by model ID (required) |
| `limit` | integer | 50 | Max results (1-200) |
| `offset` | integer | 0 | Pagination offset |

Response `200`:

```json
{
  "items": [
    {
      "id": 1,
      "profile_id": 1,
      "connection_id": 1,
      "event_type": "banned",
      "failure_kind": "transient_http",
      "cycle_retry_attempts": 2,
      "cumulative_retry_attempts": 6,
      "cycle_retry_attempt_limit": 3,
      "ban_cumulative_retry_attempt_threshold": 6,
      "next_retry_at": "2026-03-30T08:02:00Z",
      "last_retry_delay_ms": 60000,
      "model_id": "gpt-4o",
      "endpoint_id": 12,
      "ban_mode": "until_reset",
      "banned_until_at": null,
      "last_success_at": null,
      "summary": {
        "event": "Connection was banned",
        "reason": "The retryable HTTP failure pushed cumulative retry attempts to 6, meeting the configured cumulative ban threshold of 6 attempts.",
        "operation": "Prism removed this connection globally until the ban expires or an operator resets it.",
        "cooldown": "1 minute"
      },
      "created_at": "2026-03-30T08:01:00Z"
    }
  ],
  "total": 15,
  "limit": 50,
  "offset": 0
}
```

Loadbalance event types are `retry_scheduled`, `retry_exhausted`, `banned`, `unbanned`, `recovered`, and `admission_rejected`. They record retry-cycle attempts, cumulative attempts, next retry timing, last retry delay, optional ban metadata, optional success time, and the model, endpoint, and vendor snapshots for operator review. Events produced by Ban Policy evaluation also expose immutable policy snapshots as `cycle_retry_attempt_limit` and `ban_cumulative_retry_attempt_threshold`, so historical event detail explains the threshold that was active when the event was written.

## List Loadbalance Incidents

```
GET /api/loadbalance/incidents
```

Query parameters:

| Parameter | Type | Default | Description |
| --- | --- | --- | --- |
| `limit` | integer | 50 | Max recent incident events |
| `since_hours` | integer | 24 | Recent event lookback window |

Response `200`:

```json
{
  "active_bans": [
    {
      "connection_id": 3,
      "ban_mode": "temporary",
      "banned_until_at": "2026-03-30T08:30:00Z",
      "cumulative_retry_attempts": 7,
      "next_retry_at": null,
      "state": "banned",
      "created_at": "2026-03-30T08:00:00Z",
      "updated_at": "2026-03-30T08:01:00Z"
    }
  ],
  "recent_events": [
    {
      "id": 22,
      "profile_id": 1,
      "connection_id": 3,
      "event_type": "banned",
      "model_id": "gpt-4o",
      "endpoint_id": 12,
      "summary": {
        "event": "Connection was banned",
        "reason": "The retryable HTTP failure pushed cumulative retry attempts to 7.",
        "operation": "Prism removed this model-private connection from routing until the ban expires or an operator resets it.",
        "cooldown": "1 minute"
      },
      "created_at": "2026-03-30T08:01:00Z"
    }
  ],
  "generated_at": "2026-03-30T08:05:00Z"
}
```

`active_bans` is the current Ban Policy runtime state for the effective profile. `recent_events` uses the loadbalance event item shape and includes recent `banned`, `unbanned`, `recovered`, and `retry_exhausted` rows without requiring a `model_id` filter.

## Get Loadbalance Event Detail

```
GET /api/loadbalance/events/{id}
```

Response `200`: Single event object with the same Ban Policy retry-window metadata, policy snapshot fields, and summary fields as the list item.

## Loadbalance Event Retention

Loadbalance event list and detail APIs remain pinned to Default profile id `1`. Normal cleanup is global: the stored `loadbalance_events_retention_days` value plans automatic v2 jobs; one-time cleanup uses a manual-cleanup preflight plus sealed job under `/api/maintenance/log-retention/*`.

The retired load-balance cleanup endpoint is not part of the current API. Retention jobs return `202` with a job object, not a boolean acknowledgement.

---

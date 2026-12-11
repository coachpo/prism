# Terminal Targets and Model Access Targets

[Back to management api](../management-api.md)

Wire field definitions and route names are owned by [the backend source](../../backend/internal/httpapi/management/connections).

Terminal Targets are Prism's product term for model-private endpoint bindings within one profile. Terminal Targets are represented as `connections` / `connection_id` in the compatibility API and database schema. A compatibility connection carries its owner model's `api_family`, endpoint reference or inline endpoint create payload, pricing template, and optional admission limits. Endpoints remain reusable, so many Terminal Targets may point at the same endpoint. `model_access_targets.target_type="connection"` is an internal ownership and runtime routing edge, not a public assignment surface for connection IDs.

## List Terminal Targets Through `/api/connections`

```
GET /api/connections
```

Response `200`: Array of compatibility connection objects in the effective profile. This is a read surface for Terminal Targets. Public `/api/connections` mutation routes reject writes and direct operators to model detail.

## Get Terminal Target Through `/api/connections/{connection_id}`

```
GET /api/connections/{connection_id}
```

Response `200`: Single compatibility connection object in the effective profile. Returns `404` when the connection does not exist in that profile.

## List Terminal Targets Attached to Models

```
POST /api/models/connections/batch
```

Request:

```json
{
  "model_config_ids": [1, 2, 3]
}
```

Response `200`: `items[]`, where each item contains a `model_config_id` and the Terminal Targets owned by that model's enabled or disabled internal connection targets, ordered by target position.

## List Terminal Targets For One Model

```
GET /api/models/{model_config_id}/connections
```

Response `200`: Ordered array of Terminal Targets owned by the given model in the effective profile.

## Create Terminal Target

```
POST /api/models/{model_config_id}/connections
```

Request (using existing endpoint):

```json
{
  "endpoint_id": 1,
  "is_active": true,
  "name": "Primary production key",
  "upstream_model_id": "provider/model-a",
  "custom_headers": {
    "X-Custom-Org": "org-123"
  },
  "custom_request_parameters": {
    "provider": {
      "only": ["deepinfra/turbo"],
      "allow_fallbacks": false
    }
  },
  "openai_text_capability": "responses_only",
  "pricing_template_id": 2,
  "qps_limit": 3,
  "max_in_flight_non_stream": 6,
  "max_in_flight_stream": 2
}
```

Request (inline endpoint creation):

```json
{
  "endpoint_create": {
    "name": "New Endpoint",
    "base_url": "https://api.openai.com",
    "api_key": "sk-abc123..."
  },
  "is_active": true,
  "name": "Regional fallback",
  "upstream_model_id": "provider/model-a-eu",
  "openai_text_capability": "dual_native",
  "pricing_template_id": null,
  "qps_limit": null,
  "max_in_flight_non_stream": null,
  "max_in_flight_stream": null
}
```

Response `201`: Created Terminal Target object, represented as a compatibility connection, plus its owner routing edge for the model.

Create semantics:

- Exactly one of `endpoint_id` or `endpoint_create` is required.
- The connection `api_family` is derived from the owner model. A conflicting request value is rejected.
- `upstream_model_id` is optional only on create. Omission writes the owner model's current entry `model_id` as a concrete value. A supplied value is trimmed at its leading and trailing whitespace only; case, slashes, and internal characters are preserved. Explicit `null`, blank, or more than 200 Unicode characters returns `422` with `field=upstream_model_id`, `reason=required|too_long`, and `limit=200` for the latter. The transaction writes nothing on validation failure.
- `priority` is rejected with `422`; Terminal Target ordering for a model is owned by `/api/models/{model_config_id}/targets` positions.
- Limiter fields are optional. `null` means unlimited. Positive integers apply per-connection request admission limits.
- `openai_text_capability` is the OpenAI text runtime capability source of truth for OpenAI-family Terminal Targets. It accepts `responses_only`, `chat_completions_only`, or `dual_native` and must equal the owner model's `openai_accepted_format`, including matching absence on image-only rows (strict text mode equality). At least one of the text or image dimensions must be present. Non-OpenAI rows must omit it or persist `null`. Cross-mode authoring is rejected with `422`; changing a capability that would break an existing relation is rejected with `409`.
- `custom_request_parameters` is an optional static top-level JSON object (`object | null`). Missing, `null`, and `{}` all persist as unconfigured (`NULL`); a non-empty object is validated (protected keys, 64 KiB compact limit, depth ≤ 16, members ≤ 256, safe integers) and canonicalized before write. Invalid values return `422` with `{"detail":"Invalid custom request parameters","field":"custom_request_parameters","path":...,"reason":...,"limit":...}`; malformed request JSON or unknown fields keep the generic `400`.
- `routing_schedule` is an optional `{timezone, windows[]}` object (`object | null`). Missing and `null` both persist as unconfigured, which means no time restriction and byte-for-byte the pre-feature routing behaviour. A supplied object is validated and normalized before write: at most 32 windows, each with an ISO weekday bitmap (bit0 = Monday, 1–127), a `start_minute` in 0–1439 and an `end_minute` in 1–2880 that is greater than `start_minute` by at most 1440. An `end_minute` above 1440 continues into the next day, and `weekday_mask` names the day the window opens on, not every day it covers. A configuration whose windows together cover the whole week is rejected, because "always available" is expressed by having no schedule at all. Invalid values return `422` with `{"detail":"Invalid routing schedule","field":"routing_schedule","path":...,"reason":...,"index":...}`; an over-length timezone returns `400` and a server without a resolvable timezone database returns `503`, since that is a deployment gap rather than caller input.

## Update Terminal Target

```
PATCH /api/models/{model_config_id}/connections/{connection_id}
```

Request: Mutable compatibility connection metadata: `endpoint_id`, `endpoint_create`, `is_active`, `name`, `auth_type`, `upstream_model_id`, `custom_headers`, `custom_request_parameters`, `routing_schedule`, `openai_text_capability`, `openai_image_capability`, `pricing_template_id`, `qps_limit`, `max_in_flight_non_stream`, `max_in_flight_stream`. `auth_type` accepts `openai`, `anthropic`, `gemini`, or `gemini_api_key`; it is independent of `api_family` and selects only the upstream credential scheme.

`upstream_model_id` is presence-aware: omission preserves the stored value,
while explicit `null`, blank, or over-200-character input is rejected with the
same field error as create. It cannot be cleared. Renaming the owner model does
not rewrite existing Terminal Targets; only targets created after the rename
default from the new entry ID.

`custom_request_parameters` is a presence-aware whole-value replace: omitting the field keeps the current value, `null`/`{}` clears it to `NULL`, and a non-empty valid object replaces it wholesale; any violation fails the whole PATCH atomically.

`routing_schedule` follows the same presence-aware contract: omitting the field keeps the current configuration and leaves the stored window rows untouched, `null` clears the timezone and deletes every window row, and an object replaces the whole configuration. Windows are never merged, because a wire window carries no stable identity that a merge could match against a stored row. The timezone here is the Terminal Target's own routing clock and is unrelated to `user_settings.timezone_preference`, which only affects how timestamps are displayed and never changes which upstream serves traffic.

`pricing_template_id` is CAS-guarded: sending it requires both `expected_connection_updated_at` (the connection `updated_at` the client last read) and `expected_pricing_template_id` (its current template reference, `null` when unpriced). Missing either field returns `422` with `{"pricing_cas_required": ["expected_connection_updated_at", "expected_pricing_template_id"]}`; a drifted timestamp or template reference returns `409`. Clients that do not move the pricing reference must omit all three fields.

`endpoint_create` is supported on update and is mutually exclusive with `endpoint_id`. `priority` is rejected with `422`. The owner model and connection `api_family` are immutable.

Response `200`: Updated Terminal Target object, represented as a compatibility connection. Public `PUT` or `PATCH /api/connections/{connection_id}` rejects mutation requests.

## Copy Terminal Target

```
POST /api/models/{model_config_id}/connections/{connection_id}/copies
```

Request:

```json
{
  "destination_model_config_ids": [8, 9],
  "enable_copies": false
}
```

The batch is transactional and validates every destination before inserting
any copy. Each copied Terminal Target preserves the source
`upstream_model_id` exactly; it never substitutes the destination model's
entry ID. The redacted `connection_summary` in every response item includes
that non-empty `upstream_model_id` alongside counts and non-secret metadata.

## List Terminal Target References

```
GET /api/connections/{connection_id}/references
```

Response `200`: Owner references for the Terminal Target, wrapped with the requested compatibility `connection_id`. A valid connection has one owner:

```json
{
  "connection_id": 15,
  "items": [
    {
      "target_id": 42,
      "model_config_id": 7,
      "model_id": "gpt-4o",
      "api_family": "openai",
      "position": 0,
      "is_enabled": true
    }
  ]
}
```

## Update Terminal Target Pricing Template

Pricing templates are assigned through the Terminal Target update route by setting `pricing_template_id` together with its two CAS fields. Public connection-level pricing-template mutation routes reject writes.

## Delete Terminal Target

```
DELETE /api/models/{model_config_id}/connections/{connection_id}
```

Response `200`: `{ "deleted": true }`.

Deletes the Terminal Target and its internal owner access-target row together, subject to enabled-model target validation. Public `DELETE /api/connections/{connection_id}` rejects mutation requests.

Rejected legacy mutation routes return `400` with guidance to use model-scoped Terminal Target routes instead: `POST /api/connections`, `PUT/PATCH/DELETE /api/connections/{connection_id}`, `PUT /api/models/{model_config_id}/connections/{connection_id}`, and `PATCH /api/models/{model_config_id}/connections/{connection_id}/priority`. None of these 400 stubs ever advances a runtime-cache generation, because they never return `2xx`.

## Model Target Routes

```
GET /api/models/{model_config_id}/targets
POST /api/models/{model_config_id}/targets
PUT /api/models/{model_config_id}/targets/{target_id}
PATCH /api/models/{model_config_id}/targets/{target_id}
PATCH /api/models/{model_config_id}/targets/{target_id}/position
DELETE /api/models/{model_config_id}/targets/{target_id}
```

Model target rows define a model's ordered access graph. Public authoring creates same-family model targets only; internal connection rows (Terminal Targets) share the same global mixed list and position space:

```json
{
  "target_type": "model",
  "target_model_id": "gpt-4o-backup",
  "position": 0,
  "is_enabled": true
}
```

Target semantics:

- Public `POST /api/models/{model_config_id}/targets` accepts `target_type="model"` with exact `target_model_id`, `position`, and `is_enabled`. Obsolete `weight` and `target_priority` keys reject on create, update, and patch payloads.
- Runtime routing consumes exact target-model IDs only. Target payloads do not accept regex matcher fields, capability-metadata expansion, weighted policy names, or hidden priority fields.
- Public target authoring rejects submitted `target_type="connection"`, `connection_id`, or `target_connection_id` values. Private connections are created and managed through `/api/models/{model_config_id}/connections`.
- `PUT` and `PATCH /api/models/{model_config_id}/targets/{target_id}` update target metadata within the owning model scope. For internal connection targets, `PATCH` accepts only `position` and `is_enabled`; pointer fields are immutable and obsolete weight fields must stay omitted.
- `PATCH /api/models/{model_config_id}/targets/{target_id}/position` is the dedicated move route and accepts `to_index`. `to_index` is the zero-based index of the complete mixed list, so an adjacent cross-type move is identical to a same-type move; the response returns the full reordered list.
- Existing internal `target_type="connection"` rows identify the source model that owns a private connection and provide the runtime terminal routing edge.
- Target positions are contiguous starting at `0` across both target types and determine routing order for that source model. Position is an ordering key only, not a priority, tier, or weight replacement. Enable/disable never moves a row; delete compacts positions across both types; creates append to the global mixed tail unless an explicit position inserts at that global index.
- Target validation is Default-profile scoped, same-family, enabled-target aware, and cycle-safe.

## Base URL Validation

On endpoint create (`POST`) and update (`PUT`), the `base_url` is:

1. **Normalized**: Trailing slashes are stripped (e.g., `https://api.example.com/` → `https://api.example.com`)
2. **Validated**: Rejected with HTTP 422 if scheme/host is missing or the URL includes a query string or fragment.
3. **Joined at runtime**: Path prefixes are allowed. Runtime appends the allowlisted operation path to the normalized endpoint path without version-segment de-duplication.

Valid examples:

- ✅ `https://api.openai.com`
- ✅ `https://api.openai.com/v1`
- ✅ `https://generativelanguage.googleapis.com`
- ✅ `https://generativelanguage.googleapis.com/v1beta`
- ❌ `https://api.openai.com/v1?timeout=30`
- ❌ `https://api.openai.com/v1#runtime`

# Model Configurations

[Back to management api](../management-api.md)

Wire field definitions and route names are owned by [the backend source](../../backend/internal/httpapi/management/models).

## List Models

```
GET /api/models
```

Response `200`: Array of model objects. Each item includes required
`direct_request_enabled`, `incoming_model_target_count`, and a non-persisted
`configuration_warnings` array. A non-entry model with no incoming Model Target
rows reports the explanatory `model_target_unreferenced` warning.

## Get Model

```
GET /api/models/{id}
```

Response `200`: Full model object with required `api_family` and
`direct_request_enabled`, optional `loadbalance_strategy_id`, ordered
`access_targets` (Model Target and Terminal Target rows share one global
`position` order), `incoming_model_target_count`, and non-persisted
`configuration_warnings`. Model create/update does not author access targets;
use `/api/models/{id}/targets` for mixed access-target authoring and
model-owned Terminal Target ownership edges. `direct_request_enabled=false`
does not remove the node from the graph; it only removes the client-entry
qualification.

## Get Models by Endpoints (Batch)

```
POST /api/models/by-endpoints
```

Request:

```json
{
  "endpoint_ids": [1, 2, 3]
}
```

Response `200`: `items[]`, where each item contains an `endpoint_id` and the models that can reach that endpoint through Terminal Targets. Endpoints are reusable and may be referenced by Terminal Targets owned by different models.

## Get Models by Endpoint

```
GET /api/models/by-endpoint/{endpoint_id}
```

Response `200`: Array of models that can reach the endpoint through Terminal Targets within the effective profile scope.

## Create Model

```
POST /api/models
```

Request:

```json
{
  "api_family": "openai",
  "model_id": "gpt-4o-public",
  "display_name": "GPT-4o Public",
  "loadbalance_strategy_id": 7,
  "direct_request_enabled": true,
  "openai_accepted_format": "dual_native",
  "is_enabled": false,
  "initial_terminal_target": {
    "endpoint_id": 1,
    "name": "Primary production key",
    "upstream_model_id": "provider/model-a",
    "openai_text_capability": "dual_native"
  }
}
```

`initial_terminal_target` is optional. Omitting it creates only the model; when
present, the model, endpoint if created inline, Terminal Target, and owner edge
are written in one transaction and the response includes the created target
summary with its non-empty `upstream_model_id`. Omitting only
`initial_terminal_target.upstream_model_id` writes the new entry `model_id` as
the concrete default. Explicit `null`, blank, or a value longer than 200
Unicode characters rejects the whole composite create with `422` and no model,
endpoint, connection, or owner-edge write.

Response `201`: Created model object and, when requested, its initial Terminal
Target summary.

Validation rules:

- `model_id` must be unique within the effective profile scope. A create request requires `loadbalance_strategy_id`; updates cannot explicitly clear it.
- `api_family` is required on every model contract and remains the authoritative runtime compatibility field.
- `direct_request_enabled` is optional on create (omitted defaults to `true`) and optional on update (omitted preserves the stored bit); explicit JSON `null` or a non-boolean is rejected with `422` before any write. It is the only persisted entry qualification—there is no three-state entry/outbound/both enum. A false model remains a valid recursive Model Target node and reports `model_target_unreferenced` when no incoming model-target row exists.
- `is_enabled` defaults to `false` when omitted. Enabling a model still requires at least one enabled access target in the stored graph.
- Create and update payloads reject `access_targets`, exact-facade fields, and retired model-owned context capability fields.
- Ordered same-profile, same-`api_family`, same-`openai_accepted_format` model targets are managed through `/api/models/{id}/targets`. Cross-mode target authoring is rejected with `422 target_openai_mode_mismatch` (disabled targets included).
- Model target self-reference and target cycles are rejected by the target management routes.
- Deleting a model referenced by another model target returns `409` until the target rows are removed or updated. Deleting an owner model deletes its Terminal Targets with the owning target rows.

## Update Model

```
PUT /api/models/{id}
```

Request (all fields optional):

```json
{
  "api_family": "openai",
  "model_id": "gpt-4o-public-updated",
  "display_name": "GPT-4o Public (Updated)",
  "loadbalance_strategy_id": 9,
  "direct_request_enabled": false,
  "is_enabled": true
}
```

Update payloads preserve existing access targets and private Terminal Targets. Manage those through the model-scoped target and connection routes. Response `200`: the updated model and its configuration warnings. Changing `direct_request_enabled` refreshes the planning snapshot before the next request.

Conflicts return `409` without changing the model. Disabled relations and inactive Terminal Targets count:

- `model_id` must remain unique within the effective profile.
- `api_family` cannot change while the model owns private Terminal Targets or other models target it.
- `openai_accepted_format` must remain equal across all incoming and outgoing relations.
- `openai_image_operations` follows [image containment](../runtime-api.md#openai-image-capability-independent-dimension-containment), not equality. Every outgoing Model Target and Terminal Target must serve all proposed image operations. The proposed set must still serve every referring model's requirements. Omission preserves the set; `null` clears it only when a text mode remains and no referring model needs images.

An image conflict has `code: "openai_image_operations_conflict"` and a `details` object listing only incompatible references: `referring_model_ids` and `target_model_ids` are arrays of client model names, and `terminal_targets` contains `{id, endpoint_name, position}` objects. The zero-based position in the mixed target list distinguishes connections that share an endpoint. Unaffected groups are empty arrays.

When both image and text changes would break relations, the image conflict is reported first. Clearing the last capability returns `409` if it breaks a persisted relation, otherwise `400` because an OpenAI model must retain at least one capability.

## Delete Model

```
DELETE /api/models/{id}
```

Response `200`: `{ "deleted": true }`. Returns `409` if other models still reference this model through model targets. When deletion succeeds, the owner model's private connection rows and their internal owning access-target rows are removed in the same operation.

---

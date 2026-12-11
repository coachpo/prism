# Bounded Batch Maintenance

[Back to management api](../management-api.md)

```text
POST /api/models/batch/model_limits/preview
POST /api/models/batch/model_limits/apply
POST /api/models/batch/model_strategy/preview
POST /api/models/batch/model_strategy/apply
POST /api/models/batch/target_pricing/preview
POST /api/models/batch/target_pricing/apply
```

All routes use Default profile `1`, management `M2`, and `private, no-store`. A request contains `items` (1–20 unique positive ids), `confirm_manual_overrides`, optional `preview_token` and action-specific inputs. `model_limits` uses model ids with explicit positive safe-integer `context_limit`/`output_limit` (`output <= context`); it accepts only omitted or `opencode` client and writes the existing models.dev overrides without changing Pi bindings. `model_strategy` uses model ids and a positive strategy `reference_id`. `target_pricing` uses Terminal Target ids and a positive pricing-template `reference_id`. Mixed-action fields reject.

Responses contain `action`, `preview_token`, `can_apply`, `applied`, and per-item `id`, `label`, `before`, `after`, `manual_override`, optional `error`. Preview hashes the normalized input and locked authoring facts, including owner identity, binding/update tokens and referenced policy/template revision. Apply revalidates the whole batch under deterministic owner locks, checks the token and explicit replacement confirmation, then executes all writes in one transaction. A stale preview is `409`; an invalid matching preview or unconfirmed manual replacement is `422`; neither partially writes. The returned applied values are authoritative transaction readback, and consumers invalidate related collections before continuing.

Pricing assignment shares the existing profile serialization lock before model/target locks, preserving the pricing writer lock order. It retains native text equality/image containment validation even for disabled targets, and increments pricing-reference generation in the same transaction. Strategy application invalidates planning and route-witness generations; pricing application invalidates planning; metadata-only limits are planning-neutral. No schema migration or history rewrite is involved.

---

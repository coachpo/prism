# Management API

Use the resource contract links below for caller-visible behavior. The [source contract](../backend/internal/platform/http/management_route_contract.json) is authoritative for registered routes, methods and scope.

The [shared HTTP reference](api-reference.md) defines profile context, request limits, and error envelopes. See the [observability API](observability-api.md) for statistics, history, audit, and retention endpoints.

## Resources and Settings

### Profiles

The profile management API is frozen. Prism preserves the `profiles` table and all `profile_id` storage columns, but no longer exposes `/api/profiles*` management routes. Profile-scoped management APIs are pinned to Default profile id `1`.

---

### Catalog Management

Prism exposes no standalone global catalog management surface (no catalog CRUD/navigation page); catalog management lives inside the per-model detail page (models.dev metadata, source-linked pricing, and the pi.dev template panel). Model compatibility is carried by each model's required `api_family`; catalog metadata does not participate in runtime routing.

---

### Model Configurations

[Read the Model Configurations contract](management-api/models.md).

### Model Catalog Metadata (models.dev)

[Read the Model Catalog Metadata (models.dev) contract](management-api/model-catalog.md).

### Client Model Configuration Export

[Read the Client Model Configuration Export contract](management-api/client-export.md).

### Bounded Batch Maintenance

[Read the Bounded Batch Maintenance contract](management-api/batch-maintenance.md).

### Endpoints (Profile-Scoped Credentials)

[Read the Endpoints (Profile-Scoped Credentials) contract](management-api/endpoints.md).

### Terminal Targets and Model Access Targets

[Read the Terminal Targets and Model Access Targets contract](management-api/targets.md).

### Static Routing Diagnostics

[Read the Static Routing Diagnostics contract](management-api/routing-diagnostics.md).

### Sampled Route Explanation

[Read the Sampled Route Explanation contract](management-api/route-explanation.md).

### Pricing Templates

#### List Pricing Templates

```
GET /api/pricing-templates
```

Response `200`: Array of pricing template list items in the effective profile scope.

#### Get Pricing Template

```
GET /api/pricing-templates/{id}
```

Response `200`: Pricing template object in the effective profile scope.
Returns `404` when the template does not exist in the effective profile.

#### Create Pricing Template

```
POST /api/pricing-templates
```

Request uses a strict discriminated shape. `template_kind` is required and the three variants are mutually exclusive:

```json
{
  "name": "GPT-4o Standard",
  "description": "Operator-authored pricing",
  "template_kind": "standard",
  "card": {
    "input_price": "5",
    "output_price": "15",
    "cached_input_price": null,
    "cache_creation_price": "0",
    "reasoning_price": "15"
  }
}
```

`tiered` uses `base_card` and `tier.input_tokens_above` plus `tier.card`; `peak_valley` uses `peak_card`, `offpeak_card`, and `schedule` (`timezone` is an IANA name and `windows` are `[start_minute,end_minute)` rows). Every card requires input/output and preserves the same configured/NULL specialty shape across the complete card set. `peak` and `offpeak` are role labels, not a price ordering. Zero windows are rejected; an all-week window is valid and means the peak card is always selected. Standard and tiered revisions cannot carry schedule fields or window rows.

Response `201`: Created typed pricing template object. The database source of truth is `pricing_template_cards` keyed by `(revision_id, card_role)` and `pricing_template_windows`; old revision price columns are removed by destructive migration `000023_pricing_template_kind_cards.sql`. `000023` is fresh-only: any retained pricing or currency-migration rows fail before DDL with a readable rebuild error and the transaction rolls back.

Explicit JSON `null` means an unconfigured specialty component; explicit `"0"` means configured free pricing. `MISSING_PRICE_DATA` never means zero. A kind change is a complete retype, requires the full target shape and `expected_updated_at`, and creates a new immutable revision.

#### Catalog Price Preview / Commit (models.dev)

```
POST /api/pricing-templates/catalog/preview
POST /api/pricing-templates/catalog/commit
```

Both routes answer `Cache-Control: private, no-store` with the auth/profile `Vary` set because a preview carries state-bound catalog, linked-template, and Terminal Target evidence that intermediaries must not retain. Any relevant pricing-state change invalidates the hash. Unchanged template-only reuse is deliberately idempotent with respect to template and target state, so the preview is not described as a server-enforced one-time token.

Source-linked pricing import from the fixed official models.dev catalog. Preview resolves the offering from a bound `model_config_id` or an explicit `provider_id` + `catalog_model_id` pair, builds the price plan outside any transaction, finds the single **live** source-linked template for that offering (partial unique index that excludes `deleted_at`), flags drift when the template's current shape differs from the planned shape, captures each requested Terminal Target's CAS state, and returns `preview_hash` over offering + revision + plan + template identity + target CAS columns. An optional `model_config_id` may accompany explicit coordinates; it is echoed as display-only `model` evidence and deliberately stays out of the hash because it cannot change what the commit writes. `connection_ids` may be empty, which previews and commits a template-only import that assigns nothing. The response also fixes the unit contract explicitly as `catalog_currency: "USD"` plus `pricing_unit: "PER_1M"`, never converted. The plan fails closed with stable reasons (`reporting_currency_not_usd`, `cost_missing`, `price_not_representable`, `audio_cost_present`, `multiple_tiers`, `tier_not_supported`, `legacy_tier_shape`, `tier_evidence_conflict`, `specialty_shape_mismatch`) and zero writes whenever prices are not losslessly representable; only an OpenAI single `context` tier maps its `size` verbatim onto `input_tokens_above`. A row without `cost.reasoning` plans that card's reasoning price at the row's output price, the models.dev consumer convention, while an explicit value, including zero, is kept. Representation, legacy-tier, and specialty-parity checks judge the raw rows before this fallback, so reasoning evidence on only one tiered row still fails closed as `specialty_shape_mismatch`. Commit replays everything inside one transaction against the cached snapshot (no remote I/O): a stale revision or moved state rejects with `409`; incompatible plans reject with `422` and zero writes; drift requires explicit `confirm_drift`; creating a linked template records its first `revision_source='catalog'` revision, confirmed price drift appends another carrying `catalog_revision`, and unchanged reuse creates no artificial revision. Terminal Target assignment enforces the existing double CAS (`updated_at` + `pricing_template_id`) under sorted row locks, rolling back any opened revision, mutation ledger, generation update, and earlier assignment when a later target conflicts. Template creation or drift advances `pricing_template_generation`; unchanged reuse does not. Independently, the platform route contract advances runtime planning-cache generations and schedules a refresh after every successful catalog commit, including a template-only reuse that leaves pricing state unchanged.

The template and revision read surfaces project that provenance instead of hiding it: `GET /api/pricing-templates`, `GET /api/pricing-templates/{id}`, and the bounded list page carry `catalog_provider_id` + `catalog_model_id` (both null on a manual template, and a half-populated pair fails closed as `pricing_template_catalog_evidence_incomplete`) plus the current revision's `revision_source`/`catalog_revision`, and `GET /api/pricing-templates/{id}/revisions` carries `revision_source`/`catalog_revision` per append-only revision. Because uniqueness is scoped to live rows, soft-deleting a source-linked template releases its coordinates: re-importing the same offering creates a **new** live template while the retired row, its revisions, cards, and historical references survive unchanged.

Successful catalog commits return both `template_id` and the authoritative stored `template_name`, including any collision suffix chosen during creation, so callers never announce an inferred coordinate as the saved template name.

#### Import Pricing Templates

```
POST /api/pricing-templates/import
```

The import envelope is schema-versioned (`schema_version: 3`) and contains the same typed template shapes as create. Unknown fields, missing card keys, blank prices, and legacy flat price fields are rejected. Preview returns each row's `template_kind`, action, current/next version, `template_kind_changed`, `pricing_structure_changed`, and a hash over the complete normalized payload plus current revision/CAS identity. Commit locks the profile, recomputes that same preview inside the write transaction, and accepts only the exact hash before writing the whole batch atomically. Failed or drifted rows do not advance the planning generation.

#### Update Pricing Template

```
PUT /api/pricing-templates/{id}
```

Update preserves the current kind when `template_kind` is omitted. A same-kind shape edit or a retype replaces the complete normalized card/window shape; omitted kind-specific fields are not silently merged into another kind. Retyping requires `expected_updated_at`; stale CAS returns `409`. Any kind/card/threshold/timezone/window change creates an append-only revision and bumps the pricing generation. Metadata-only name/description changes do not create a price revision.
Response `200`: Updated typed pricing template object.

#### Delete Pricing Template

```
DELETE /api/pricing-templates/{id}
```

Response `200`: `{ "deleted": true }`.
Returns `409` when the template is still referenced by Terminal Targets; response `detail` includes a compatibility `connections` array with dependency details.

#### List Terminal Targets Using Template

```
GET /api/pricing-templates/{id}/connections
```

Response `200`: Usage payload with `template_id` and `items[]` (`connection_id`, `connection_name`, `model_config_id`, `model_id`, `endpoint_id`, `endpoint_name`)
---

### Settings API

[Read the Settings API contract](management-api/settings.md).

### User-Agent Client Rules (System Global + User Profile-Scoped)

[Read the User-Agent Client Rules (System Global + User Profile-Scoped) contract](management-api/client-rules.md).

### Header Blocklist Rules (System Global + User Profile-Scoped)

[Read the Header Blocklist Rules (System Global + User Profile-Scoped) contract](management-api/header-blocklist.md).

### Removed Management Surface

The former CLIProxyAPI management control plane and runtime context-overflow promotion surfaces are not part of the current API.

---

## Loadbalance API

[Read the Loadbalance API contract](management-api/load-balancing.md).

## Auth API

[Read the Auth API contract](management-api/auth.md).

# Model Catalog Metadata (models.dev)

[Back to management api](../management-api.md)

Wire field definitions and route names are owned by [the backend source](../../backend/internal/httpapi/management/models/catalog_handlers.go).

Catalog metadata is management-only projection data sourced from the fixed official models.dev catalog (`https://models.dev/api.json`, MIT License). It never participates in `api_family` compatibility truth, capability gating, routing, or the runtime snapshot; metadata writes never invalidate planning. The backend client is restricted: HTTPS only, same-origin redirects only, a 10-second whole-request timeout, a 16 MiB body budget, ETag/304 revalidation, single-flight fetches, `json.Number` decoding, and fail-closed schema validation. Remote I/O always happens outside database transactions; commits verify the operator's previewed catalog revision so stale source data cannot be written.

The HTTP-neutral catalog boundary is owned by `backend/internal/domain/modelsdev/` for transport, schema, matching, and pricing-plan decisions. Management workflow ownership remains split between the models catalog read/bind/refresh/override/unbind routes and the connections catalog-pricing preview/commit/assignment routes; only cached catalog snapshots cross into write transactions.

## Get Model Catalog Binding

```
GET /api/models/{id}/catalog
```

Response `200`: `{ bound, match_source ("unique_match" | "manual"), provider_id, catalog_model_id, catalog_revision, fetched_at, updated_at, source, override, effective, auto_match? }`. `source` is the immutable snapshot refreshed only by explicit refreshes; `override` holds per-field manual values; `effective` merges override over source field by field. Unbound models return `bound: false` with null projections plus an `auto_match` hint computed from the cached catalog when available. `GET /api/models/{id}` embeds the same object as `catalog`. The source name never changes the model's `display_name`.

## Match Preview

```
POST /api/models/{id}/catalog/match-preview
```

Fetches the catalog outside any transaction and reports exact-id matches across the api_family's canonical providers (`openai`→`openai`, `anthropic`→`anthropic`, `gemini`→`google`). Response `200`: `{ committable, provider_id?, catalog_model_id?, candidates[], reason ("unique_match" | "ambiguous" | "no_match"), catalog_revision, fetched_at }`. A unique exact match is committable; ambiguous or missing matches are preview-only.

## Bind

```
POST /api/models/{id}/catalog/bind
```

Request: `{ provider_id?, catalog_model_id?, expected_catalog_revision, expected_prism_model_id, expected_api_family }`. With explicit coordinates both fields are required and must exist in the fetched catalog (`422 models_dev_offering_unknown` otherwise); without them the unique exact match is applied, while ambiguity or absence rejects with `409` plus the candidate list. A revision mismatch returns `409 models_dev_catalog_stale`. The write transaction takes the model row lock, re-verifies the confirmed Prism identity (`409 models_dev_model_changed` on a rename or family edit), then takes the binding row lock and re-resolves the carry-forward from the locked current row: a different offering clears prior manual overrides, the same offering keeps overrides and the original match source. After binding, refreshes never re-guess the coordinates.

## Refresh Preview / Commit

```
POST /api/models/{id}/catalog/refresh/preview
POST /api/models/{id}/catalog/refresh/commit
```

Preview fetches the current catalog revision, diffs it against the stored source snapshot field by field (`changes[]` with `added`/`removed`/`changed`), and publishes the binding CAS snapshot: `provider_id`, `catalog_model_id`, `binding_updated_at`, `catalog_revision`, `fetched_at`. Commit requires `expected_provider_id`, `expected_catalog_model_id`, `expected_binding_updated_at`, and `expected_catalog_revision`, locks the model and binding rows, rejects with `409 models_dev_binding_stale` when the coordinate or token no longer matches, then replaces only the source columns plus revision/fetch stamp (`409 models_dev_not_bound` when unbound; `409 models_dev_offering_missing` when the bound offering vanished from the catalog — fail closed, nothing is wiped).

## Manual Overrides

```
PUT /api/models/{id}/catalog/override
DELETE /api/models/{id}/catalog/override
DELETE /api/models/{id}/catalog
```

`PUT` accepts `{expected_provider_id, expected_catalog_model_id, override}`, where `override` is a sparse object of known metadata fields; each present key writes that override, and an explicit JSON `null` restores the field to its source value (per-field restore). Unknown fields, wrong types, out-of-range numbers, or non-enum statuses return `422`. The write confirms that the displayed coordinate is still bound, then merges over the locked current row and rewrites only the override columns plus the CAS token, so a stale draft cannot cross a rebind while concurrent same-offering sparse overrides of different fields never lose updates. `DELETE /override` clears every manual override only when the confirmed `{expected_provider_id, expected_catalog_model_id, expected_binding_updated_at}` snapshot still matches. `DELETE /catalog` uses the same snapshot to unbind (remove the binding row) without touching runtime identity, rejects `409 models_dev_binding_stale` when a concurrent rebind/refresh/override intervened, and stays idempotent once the row is gone. All are planning-neutral.

## Bounded Candidate Search

```
GET /api/models/{id}/catalog/candidates?q=&scope=family|all&limit=&offset=
```

Response `200`: `{ items[] (provider_id, provider_name, model_id, name), total, limit, offset, scope, catalog_revision, fetched_at }` — every page publishes the snapshot revision and fetch stamp it was computed from, without fabricating a freshness enum. `limit` clamps to 100; `scope=family` restricts to the api_family's canonical providers and `all` covers every catalog provider for manual binding. All `/api/models/{id}/catalog*` responses — including this one, the match preview, and every error — carry `Cache-Control: private, no-store`; the model-detail `GET /api/models/{id}` response also carries it while the legacy embedded models.dev catalog field remains.

---

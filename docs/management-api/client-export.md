# Client Model Configuration Export

Use [management routes](../management-api.md) for per-client source and render calls, and the [renderers](../../backend/internal/domain/modelexport) for output schemas. Each read is planning-neutral. Keep results and errors private and uncached.

## Client Readiness and Repair

Require an enabled direct entry and a statically routable primary text operation. Check the client's [readiness](../../backend/internal/httpapi/management/models/client_readiness.go). Pi also requires explicit ready status for every selection; OpenCode uses selectable entries not marked blocked. Dual-native uses Responses. Disabled or image-only rows do not become selectable via presets. Keep repair available and require explicit selection after repair. Ready means renderable, not healthy; a missing price is not free.

For Pi distinguish the last successful content fetch from the last check, including revalidation. Inspect [failure categories](../../backend/internal/domain/pidev/failure.go) for transport, timeout, format, size, version or checksum errors. Never echo remote bodies, headers or credential-bearing URLs. Live catalog failure cannot establish that a binding is missing.

## Pi discovery

The [backend catalog client](../../backend/internal/domain/pidev/client.go) uses bounded HTTPS, same-origin redirects and strict JSON outside database transactions. A new snapshot requires a compatible declared minimum version and a valid body SHA-256. ETag permits 304 revalidation, not content authentication. Keep the last valid snapshot stale on failure. Never bind from stale evidence.

Automatic candidates match the complete, case-sensitive ID and [final API](../../backend/internal/domain/modelexport/render_pi.go). Multiple coordinates require manual choice even for identical templates. [Directory search](../../backend/internal/domain/pidev/search.go) instead uses literal case-insensitive ID matching within that API. Rank exact, prefix and substring matches before paging, with deterministic provider and ID ties. Do not select even a single hit implicitly.

Only [safe fields](../../backend/internal/domain/pidev/compat.go) cross the boundary. Keep sorted evidence of dropped fields. Reject unsafe manual overrides rather than silently dropping them. Directory routing, fallback, headers, sampling, credentials and prices cannot replace Prism-owned choices.

## Persisted Pi Catalog Binding

Pi **0.84.3** (`prism-pi-models.json`, Pi `models.json` format) renders from the [frozen binding](../../backend/internal/httpapi/management/models/export_pi_binding_store.go), independent of [models.dev](model-catalog.md). Show live candidate evidence separately. A deliberate cross-directory match can be renderable even when exact discovery finds nothing.

- [Bind](../../backend/internal/httpapi/management/models/export_pi_binding_bind.go) with fresh revision, confirmed Prism ID and API. Accept a unique exact match or both coordinates of an existing same-API candidate. Resolve ambiguity or changed identity on 409. A missing or incompatible candidate is invalid (422).
- Repeating the same identity and coordinate is a no-op. Reconfirming a rename at the same coordinate advances the identity snapshot and edit stamp, preserving source and overrides. Changing coordinates clears overrides.
- [Refresh](../../backend/internal/httpapi/management/models/export_pi_binding_refresh.go) by confirming both coordinates, API, edit stamp and catalog revision. Reject drift without writing. Replace only source, dropped evidence and stamps. [Sparse overrides](../../backend/internal/httpapi/management/models/export_pi_binding_override.go) use null for per-field restore. Clearing overrides and unbinding are separate actions.

## Source, Render Fact Chain

Live template drift alone need not block rendering. A mismatch against the frozen Prism identity or API requires reconfirmation. [Pi render](../../backend/internal/httpapi/management/models/export_pi_render_route.go) reads no live or cached directory. Supply the source digest and one matching coordinate assertion per selected model. Missing, extra or incompatible assertions fail with 422.

The [digest](../../backend/internal/domain/modelexport/digest.go) binds version, model, route, price, coordinates, frozen identity, revision, effective template and dropped evidence. Identical templates at different coordinates are not interchangeable. Search results and live fetch outcome are independent. Refresh stale source on 409.

[Price export](../../backend/internal/domain/modelexport/pricing.go) requires compatible current USD per-million pricing across all statically reachable targets for the exported operations, all five components and reasoning equal to output. Keep explicit zero. Omit unrepresentable or conflicting prices with a warning. Pi can represent a single strict positive tier; [OpenCode](../../backend/internal/domain/modelexport/opencode_pricing.go) requires standard pricing. Neither accepts peak/valley schedules.

Use a nonempty selection and a bare HTTP(S) Prism origin without path, user info, query or fragment. Malformed or unknown fields return 400, invalid combinations 422. Omit credentials or supply a final trimmed, nonempty key. Do not send a key in omit mode. Never read stored endpoint keys or put the submitted value in source, URLs, persistence, caches, logs, errors or warnings. Pi omits the key in no-key mode; OpenCode references `PRISM_API_KEY`.

## OpenCode 1.18.27 Source and Render

[OpenCode source](../../backend/internal/httpapi/management/models/export_opencode_store.go) uses saved models.dev facts, not Pi bindings, live catalogs or Pi selection assertions. Keep source, overrides, effective values, provenance and invalid or missing reasons distinguishable.

[Metadata resolution](../../backend/internal/domain/modelexport/opencode_metadata.go) prefers Prism display name, valid effective catalog name, then complete ID. Invalid overrides stay invalid. Preserve false, empty modality lists and explicit zero. Require positive safe-integer context and output limits; optional input is nonnegative. Input and output individually must fit context, not necessarily their sum. An invalid group blocks the model.

Use [per-model SDKs and URLs](../../backend/internal/domain/modelexport/render_opencode.go) supported by [OpenCode](https://github.com/anomalyco/opencode/blob/4b7e19e315cca414121ba1d61523fef74bb3ae8b/packages/opencode/src/provider/provider.ts), never a provider-wide URL override. Keep the complete Prism ID. Slashes can survive body binding, not a Gemini single-segment path. Reject IDs that would change in transit. Use the reserved custom provider namespace in [Operations](../operations.md#client-configuration-export-quick-guide).

The [independent digest](../../backend/internal/domain/modelexport/opencode_facts.go) covers consumed model, routing, pricing and effective metadata facts including provenance and validity. Catalog availability, unrelated fields and shadowed source values cannot invalidate it. Refresh and regenerate after a stale-source conflict.

Preserve the exact UTF-8 bytes and single final newline covered by the returned SHA-256. [OpenCode expands variables before JSON parsing](https://github.com/anomalyco/opencode/blob/4b7e19e315cca414121ba1d61523fef74bb3ae8b/packages/opencode/src/config/variable.ts). Keep the escaped opening brace for literal `{env:…}` and `{file:…}` references, including in provider fragments.

Client inference can apply defaults even to an explicit zero input budget; it does not prove a custom reasoning configuration. See [real-client acceptance](../../backend/docs/client-export-e2e.md) for tested boundaries.

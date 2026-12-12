# Catalog Metadata, Pricing Import, and Client Export

Use the [metadata](management-api/model-catalog.md), [price import](management-api/pricing-templates.md#catalog-prices) and [client export](management-api/client-export.md) contracts for writes and recovery. See [Operations](operations.md#client-configuration-export-quick-guide) for loading and merging files.

## Catalog Metadata and Source-Linked Pricing (models.dev)

Discovery can propose a unique exact model match, not commit it. Resolve ambiguous or absent matches by explicitly selecting provider and model. Never pick the first or cheapest offering implicitly.

Keep source, manual overrides and effective values distinct. A first read failure needs retry, not an unbound verdict. Keep the last successful data visibly stale with its timestamp after a failed reread. Use the reporting timezone for fetch time. Refresh never rematches or clears overrides.

- From pricing, start with no target selected. Allow paged candidate discovery beyond the family when needed. A failed page is not an empty result. Importing prices must not bind metadata.
- From model detail, lock the current Terminal Target into the selection. Additional targets are opt-in. Re-preview after any selection change.

Confirm both identities, fetch time, USD per-million units, every component, thresholds and incompatibilities. Show zero as configured and absent cache prices as unconfigured. A reasoning fallback to output price can itself cause drift. Block lossy imports and confirm any manual overwrite. Refresh template, option and target views together. Show source coordinates and revision provenance with prices and time, not protocol hashes.

Only explicit operator actions refresh catalog facts. Accepted imports become ordinary pricing templates. Pi directory costs never supply prices.

### Client Model Configuration Export

Readiness is client-specific, not live upstream health. Use Prism's gateway origin, never an upstream URL. Keep repair available on blocked entries. Switching clients must cancel old reads and clear selection, credentials and results; discard late responses.

Pi uses [pi.dev](https://pi.dev/api/models) for discovery, not rendering. Keep catalog status, exact matches and the saved binding independent. Reconcile both detail and export actions by re-reading their respective sources. Live drift or outage does not erase compatible saved evidence. Only a shared client URL may be inherited across models; flag mixed URLs.

For 更换来源, offer exact candidates separately from bounded directory search. Leave every hit unselected until chosen. Show safe template fields, dropped paths and final identity before confirmation. Require fresh evidence. Distinguish 导出 Provider 键名 from 目录 Provider.

OpenCode uses saved models.dev facts. Expose provenance and invalid values, offer correction in place, then re-read before preserving valid selections. Do not infer custom variants, SDK options or reasoning adaptations from client defaults. A zero estimate after price omission is not proof of free service.

Never retrieve stored service keys. A manually embedded key makes the generated file sensitive. Reuse exact output bytes for full copy, download and new-tab viewing. Preserve escaping in merge fragments. Use the clipboard fallback on plain-HTTP LAN origins and show success only after copying. Clear results and revoke Blob URLs on replacement, dismissal, client change or exit.

## Catalog Data Attribution

[models.dev](https://models.dev) supplies [metadata and catalog prices](https://models.dev/api.json) under the [MIT License](https://github.com/anomalyco/models.dev/blob/dev/LICENSE), Copyright (c) 2025 models.dev. Retain the selected facts, not a redistributed catalog. Metadata does not establish runtime compatibility.

# API and browser infrastructure

- Keep `api.ts` and `types.ts` as public barrels; this layer does not import feature implementations.
- Reconcile resource mutations through `referenceDataRegistry.ts` and `referenceData.ts` so in-flight deduplication and revision invalidation stay shared.
- Keep `appVersion.ts` as the sole formatter for injected release and build identity.
- Preserve the container-scoped textarea fallback in `clipboard.ts` for LAN origins and modal focus; never turn a failed copy into a download.

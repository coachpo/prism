# Typed management clients

- Keep `profileScope.ts` as the sole header matcher and verify [route-contract alignment](../../../../backend/CONTRIBUTING.md#contract-changes).
- Use typed `buildQuery()` inputs and forward caller abort signals.
- Keep resource-specific validation in the owning client and runtime requests out of management recovery.
- Reject missing entry qualification, incoming references or warning arrays rather than inventing defaults.
- Keep Pi discovery and bindings in `modelExport.ts`, including every refresh `expected_*` field.
- Keep `opencodeExport.ts` independent; [both clients](../../../../docs/management-api/client-export.md) require no-store transport and uncached credentials and output.
- Observe reads preserve explicit attribution scope, and model metrics retain their three named scope blocks.
- Keep endpoint errors in `endpointErrors.ts`; preserve resource-specific preflights and concurrency guards.

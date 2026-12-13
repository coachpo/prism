# Costing save and migration protocol

- `costingForm.ts` owns defaults/normalization; normalize before dirty comparison and save.
- Save currency symbol and timezone together against the saved timestamp; change an established currency code only via [migration](../../../../../docs/management-api/settings.md#currency-migration-owner-handoff).
- On save adopt the response, prime timezone and shared currency, fence older reads and bump revision. After cutover or same-currency repair invalidate pricing and model references even if the parent costing refresh fails.
- Preserve paged inventory identity, generations, operation IDs, settings and epoch guards, and sealed draft and preview hashes through `currencyMigrationProtocol.ts`; re-preview stale evidence.
- Leave repair steps to the billing dialog; retain every role card and distinguish missing from pending prices.
- Archive unused FX separately without changing the active epoch, template prices or FX authoring.

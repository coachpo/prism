# Costing save and migration protocol

- `costingForm.ts` owns defaults/normalization; normalize before dirty comparison and save.
- Save currency symbol and timezone together against the saved timestamp; change an established currency code only via [migration](../../../../../docs/management-api/settings.md#currency-migration-owner-handoff).
- On save clear timezone cache, prime shared currency, adopt the saved response and bump revision; use the parent costing hook to refresh after migration.
- Preserve paged inventory identity, generations, operation IDs, settings and epoch guards, and sealed draft and preview hashes through `currencyMigrationProtocol.ts`; re-preview stale evidence.
- Leave repair steps to the billing dialog; retain every role card and distinguish missing from pending prices.
- Archive unused FX separately without changing the active epoch, template prices or FX authoring.

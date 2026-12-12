# Terminal Target and Pricing Guidance

Reject global connection mutations; use model-owned [Terminal Target writes](../../../../../docs/management-api/targets.md#terminal-target-writes) and leave mixed order to [models](../models/AGENTS.md).

- Validate new fields in both independent create paths (`CreateOwnerConnection` and `CreateOwnerScopedConnectionTx`), requiring an existing or inline endpoint, never both.
- Use shared upstream-ID validation; default only on create, preserve omitted edits and copies, reject null or blank and never cascade owner renames.
- Apply nullable text equality and image containment on individual and composite writes and every copy destination, including disabled ones.
- Mask sensitive headers and return redacted names; restore sentinels only from existing values, never persist them.
- Validate whole-overlay replacement in the shared domain and return field locators without values.
- Batch-hydrate window children separately and always project `RoutingScheduleStateFor` alongside the configuration.
- Return transaction-owned warnings and targets; copy atomically with sorted locks, default-disabled edges and no live state.
- Reject incomplete or malformed [pricing revisions](../../../../../docs/management-api/pricing-templates.md) rather than projecting empty cards.
- Preserve unconfigured versus free prices and distinguish list completeness from setup and archival readiness.
- Keep role, threshold and window digest in schema-3 preview identity and invalidation; import atomically.
- Fetch catalog data outside transactions; apply confirmed drift and target guards with ordered locks, preserving private responses, provenance, live uniqueness and idempotent reuse.
- Feed currency migration bounded owner pages with every required current card role, not legacy evidence.

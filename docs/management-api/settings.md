# Settings API

[Authentication](auth.md), proxy keys and [retention](../observability-api/retention-settings.md) are global. Costing and [audit policy](../observability-api/audit-settings.md) belong to Default.

## Update Auth Settings

Distinguish desired from effective [settings](../../backend/internal/httpapi/management/auth/auth_settings_read.go). Send an operation ID and expected revision. Preserve or explicitly update the operator account; an account without a password requires one on update. When enabling, bind the current [proxy readiness generation](../../backend/internal/httpapi/management/auth/proxy_key_readiness_fence.go), evaluated at one server instant with a 30-second safe-active horizon. Acknowledge zero safe keys, permissive disable and session invalidation as applicable.

[Staging](../../backend/internal/httpapi/management/auth/auth_settings_transaction.go) alone is not activation: publication requires the final proof. Replay the same intent for its durable result, then read effective state. Honor the returned session action. Disablement and active-account changes invalidate stale sessions. A disabling transition retains enforcement; enabling and rollback blockers close ordinary management. Check [operation status](auth.md#transition-operation-status) before another mutation.

## Proxy API Keys

Use [proxy-key responses](../../backend/internal/httpapi/management/auth/proxy_key_routes.go) with capacity, not a bare list or deletion flag. Only creation and rotation return the raw key, once. Keep it private and uncached. Deletion reports the deleted ID and preserves historical attribution.

Supply a nonempty name on update. For [expiry](../../backend/internal/httpapi/management/auth/types.go), omission preserves it, JSON null clears it, and an RFC3339 instant sets a future expiry.

Inactive but unexpired keys count toward capacity. Rotate only an active unexpired key. Rotation needs no spare slot: it preserves identity, metadata and expiry, increments rotation history and clears the retired secret's last-use observations.

[Setup readiness](../../backend/internal/httpapi/management/auth/proxy_setup_readiness.go) combines that same activation test with a route-witness generation. Refresh stale witnesses on conflict. This read can initialize missing witness state.

## Costing and timezone

Preserve decimal epoch and generation strings in [costing responses](../../backend/internal/httpapi/management/settings/types.go). Save timezone through the same optimistic update. Display and Custom input interpretation change; stored UTC instants and day-based retention do not.

## Currency Migration Owner Handoff

With an existing epoch use [currency migration](../../backend/internal/httpapi/management/settings/currency_migration_cutover.go), not a direct currency-code update. Use bounded inventory pages, signed cursors and complete role-keyed prices. Seal the draft before preview.

The preview covers all active templates, even when only the first page is visible. Compare current and proposed prices by card role. For [later pages](../../backend/internal/httpapi/management/settings/currency_migration_draft_routes.go), send the same draft ID and preview hash with the returned cursor. Retry a transient read failure with that cursor. If a migration or FX archive preview is stale, discard it and reread costing before building the next preview. Bind the settings timestamp, epoch and inventory to that review. A new preview needs a new confirmation.

The commit applies the entire sealed draft atomically. If the commit succeeds but the settings refresh fails, retry only the settings read.

Historical FX is read-only. [Archiving unused FX](../../backend/internal/httpapi/management/settings/currency_migration_archive.go) records evidence without changing the active epoch, template prices or source mappings. Archive only if unused FX is the sole inventory issue and no FX evidence has dependents. Every active template must belong to the current currency and epoch, with input and output prices on every required card and schedule evidence for peak/valley pricing. Zero is a price; specialty prices are optional.

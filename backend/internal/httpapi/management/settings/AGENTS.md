# Settings Guidance

Keep [auth transitions](../auth/AGENTS.md) outside settings, and profile costing and audit separate from global retention acceptance.

- Share one costing and timezone guard; change an active reporting currency through [migration](../../../../../docs/management-api/settings.md#currency-migration-owner-handoff) only.
- Preserve bounded snapshots, chunked sealed drafts, signed cursors and complete current role cards in atomic cutover; archive unused FX without cutover or repricing.
- Require complete family replacement under one audit revision with replay identity and writer admission.
- Keep fresh retention policies unset and legacy problems explicit; use the complete owner coverage projection, not clamping or guesses.
- Require fresh [destructive preflight](../../../../../docs/observability-api/retention-settings.md) with keyword, owner, principal and revision checks; resolve durable replay before rejecting a spent token.
- Queue manual jobs without deleting or revoking coverage inline; reserve final floor and epoch publication for the platform executor.
- Keep operation identity and typed settings errors shared across branches.

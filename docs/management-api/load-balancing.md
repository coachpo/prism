# Loadbalance API

Use [strategy types](../../backend/internal/httpapi/management/loadbalance/types.go) for fields and [routing semantics](../load-balancing.md) for what happens to a live attempt.

## Strategies and defaults

Creating [built-in strategies](../../backend/internal/httpapi/management/loadbalance/routes.go) distinguishes created from existing rows. A conflicting noncanonical name returns 409. Keep an existing explicit default; otherwise the built-in fill-first strategy becomes the default.

Updates replace the mutable strategy, not just changed fields. Use a unique profile-local name and the [policy validator](../../backend/internal/httpapi/management/loadbalance/policy.go) for modes, timing bounds and status sets.

Failure and reroute codes must be unique and disjoint. Reroutes accept 4xx except 429. Omission selects 400 unless failure already owns it; an empty set disables status rerouting. A reroute does not count as a target failure.

Retry-cycle and cumulative ban thresholds are independent and inclusive. A ban threshold cannot precede cycle exhaustion. Off requires zero threshold and duration; only temporary bans have a positive duration.

Review attached models before deletion. Both attachments and being the current default block deletion with 409. Reassign models and select a replacement default as needed.

When selecting the default, send `expected_default_strategy_id` even when expecting no default (null). An already selected target is a successful no-op. On conflict reload and confirm; restart a stale impact list at page one.

## Current state and reset

[Current state](../../backend/internal/httpapi/management/loadbalance/current_state_observability.go) is process-local and independent of the events window. The optional public model name filters directly owned targets, not descendants. An unmatched filter yields no configuration, not a path-resource 404.

An unobserved configured target has unknown runtime values, not zero counters. Restart at page one on a stale configuration cursor.

Use [live counters](../../backend/tests/contract/loadbalance_observe_contract_test.go) only for the target; admission counters advance under the corresponding positive limit. Policy thresholds belong to event-time strategy snapshots. Temporary bans and retry waits have deadlines; until-reset bans need an explicit reset.

A [cooldown reset](../../backend/internal/domain/loadbalance/service.go) clears retry timing and bans only. It preserves admission counters and rotation position. Use the returned snapshot; nothing to clear is a successful outcome. Restart loses process state, not retained history.

## Events and incidents

First obtain a [signed event context](../../backend/internal/httpapi/management/loadbalance/event_query_context_routes.go) for a preset or custom half-open window. Supply it on both [list and detail](../../backend/internal/httpapi/management/loadbalance/event_routes.go). Model is optional. Follow cursors rather than offsets, preserving filters, ordering and page size. Renew the context if retention invalidates it.

Read [event-time evidence](../../backend/internal/domain/loadbalance/event_dto.go) for retry, admission and ban transitions. Never explain old events using current thresholds or renamed targets.

[Incidents](../../backend/internal/httpapi/management/loadbalance/incident_routes.go) combine active bans now with recent incident events. The lookback does not constrain live state.

Event reads are profile-scoped. [Retention](../log-retention.md) is global. A manual cleanup job's acceptance is not completion.

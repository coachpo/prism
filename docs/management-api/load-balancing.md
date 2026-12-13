# Load balancing API

[Management API](../management-api.md) · [Registered routes](../../backend/internal/httpapi/management/loadbalance/service.go) · [Routing and Ban Policy](../load-balancing.md)

All routes use Default profile id `1`. The compatibility header `X-Profile-Id` does not select another profile. See [shared HTTP behavior](../api-reference.md) for authentication and write requirements. Path IDs are positive integers. Resources outside the profile return `404`.

## Strategies and defaults

The [strategy list](../../backend/internal/httpapi/management/loadbalance/routes.go) puts the default first, then orders by ID. Creation does not select a default. Updating replaces the policy without changing default status.

### Write and response fields

Use the [request and response types](../../backend/internal/httpapi/management/loadbalance/types.go) and [policy rules](../../backend/internal/httpapi/management/loadbalance/policy.go) for fields, bounds and defaults. Send a unique nonblank name and strategy type. Omitted options reset to defaults **even on update**. Invalid or unknown fields return 400, duplicate names 409. If routing writes are unavailable, expect `503 routing_owner_unavailable`.

Failure and reroute codes must be disjoint. Failures count toward retry and ban thresholds; a reroute only advances the current request. A null or empty failure list restores defaults. For reroutes, null selects defaults minus failure codes, but an empty list disables rerouting. Both lists are sorted. Cycle and cumulative ban thresholds are inclusive; a ban cannot precede cycle exhaustion. Only temporary bans have a duration.

Deletion checks direct attachments first. An attached strategy returns `409` with `detail.message` and `detail.attached_model_count`; reassign those models first. An unattached default returns `409 default_strategy_replacement_required` with `detail.default_strategy_id`; select another default before deleting it.

### Built-in strategies

Creating missing [canonical strategies](../../backend/internal/domain/loadbalance/canonical_strategies.go) preserves an existing default, otherwise it selects fill-first. A canonical name occupied by a different policy aborts the whole operation with `409 canonical_strategy_conflict`; resolve the conflicting names before retrying. Completeness covers only the three built-ins. Read the strategy list for custom strategies and full policies.

### Select the default

Supply the expected default ID explicitly, using null when expecting none. Omission is invalid. Selecting the current default is a successful no-op even with an obsolete expectation. Otherwise a mismatch returns `409 default_strategy_changed`; reload and reconfirm. Changing the default never reassigns existing models.

### Inspect attached models

Direct attachments include disabled models, ordered by case-insensitive display name then config ID.

Keep the same strategy and page size. Invalid or mismatched cursors return `422 cursor_scope_mismatch`. A changed profile planning generation returns `409 impact_cursor_stale`, even if the attached models have not changed. Restart from page one.

### Preview retry behavior

The [preview](../../backend/internal/domain/loadbalance/retry_preview.go) normalizes a draft without requiring a name, saving it or sending traffic. It projects consecutive failures from clean state. Distinguish cycle exhaustion or a ban transition from truncation: only reaching the five-step display cap with further steps sets `has_more`.

## Current state and reset

[Current state](../../backend/internal/domain/loadbalance/current_state_global.go) is local to this process and independent of the event window. The configured cohort follows enabled access-target edges from enabled models. Filter by the owning model's public ID, not an ancestor's. No matches give an empty successful page.

State filters narrow rows, not coverage. Unobserved runtime values are unknown, not zero or available. Partial coverage cannot supply complete aggregate counts. Scheduling is independent and can be present without an observation. Use event-time policy thresholds for historical decisions.

Keep object filters and page size stable. Restart pagination on `422 cursor_scope_mismatch` or `409 current_state_cursor_stale` after a configuration change.

### Reset a connection's cooldown

[Reset](../../backend/internal/domain/loadbalance/service.go) clears retry counters, timing, last failure and bans, preserving QPS, in-flight counters, last success, latency and round-robin position. A no-op reports `cleared:false`. A known connection without local state returns null state; an unknown connection returns 404.

## Events and incidents

### Freeze the window

Issue a [signed context](../../backend/internal/httpapi/management/loadbalance/events_query_context.go) for both list and detail reads. The start is inclusive and the end exclusive. All history starts at the retention floor. A custom RFC 3339 window must be positive and no longer than 30 days. Use the context within 15 minutes.

### List and inspect events

[List and detail](../../backend/internal/httpapi/management/loadbalance/event_routes.go) require the same context. An event outside its window returns 404. Filter on the event-time public model ID, not its label. Sort by creation time then event ID.

Event types, failure kinds and admission reasons accept repeated or comma-separated values. Preserve the normalized value order, filters, window, sort and limit across pages. A malformed cursor, a scope mismatch or a changed planning generation returns `422 cursor_scope_mismatch`. Start again without the cursor.

A missing context or invalid filter returns `400`; an invalid context returns `422 invalid_query_context`. Obtain a fresh context after `410 query_context_expired` or `410 dataset_snapshot_revoked`. Retry after cleanup for `503 event_purge_in_progress` or `503 request_log_purge_in_progress`.

### Timeline evidence

Retention coverage and recording completeness differ. Delivery is best effort even for a fully covered window; an unknown drop count is not zero. Treat [timeline IDs](../../backend/internal/domain/loadbalance/event_dto.go) as decimal strings and render the versioned summary according to its evidence state. Do not infer missing historical fields from today's configuration.

An `unbanned` event is recorded once when an [attempt](../../backend/internal/domain/loadbalance/runtime_local_admission.go) lifts an expired temporary ban, not on reads or retry expiry alone. Its mode and end time describe the lifted ban; retry state reflects refresh. A missing historical mode or end time is incomplete evidence.

A public model ID alone identifies a model without proving current configuration. Missing model or endpoint identity is unattributed, not evidence of deletion. A recorded target remains identifiable after deletion. An unnamed or ownerless target can still be configured.

Nearby requests are contextual, not exact matches. The ±15-minute window is clipped to the request retention floor and current time. Without overlap there are no filters; report `request_retention_no_overlap`.

### Incidents

[Incidents](../../backend/internal/httpapi/management/loadbalance/incident_routes.go) combine current process-local bans with recent ban, unban, recovery and retry-exhaustion events, newest first. The history limit and window do not restrict active bans. Do not decode [flat incident events](../../backend/internal/domain/loadbalance/event_service.go) as timeline items: they use numeric IDs and text summaries.

See [log retention](../log-retention.md) for global policy and one-time cleanup. A cleanup job's acceptance is not completion.

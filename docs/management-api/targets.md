# Terminal Targets and Model Access Targets

A Terminal Target is a model-private service binding within a profile. Many can share one [endpoint](endpoints.md), not one ownership edge. [Compatibility routes](../../backend/internal/httpapi/management/connections/service.go) and [wire types](../../backend/internal/httpapi/management/connections/types.go) call them connections.

A valid connection has one owner. Model and batch reads include disabled owner edges in target order; a listed target need not be eligible.

## Terminal Target writes

Use the owning model's connection resource. Provide an existing endpoint **or** create one inline. Family comes from the immutable owner; `auth_type` chooses upstream credentials, not model compatibility.

On creation an omitted [upstream model ID](../../backend/internal/httpapi/management/connections/upstream_model_id.go) stores the owner's current public name. Preserve case, slashes and internal characters. Do not send null, blank or overlong values. PATCH omission preserves it, and owner renames do not rewrite it.

Use target position, not priority. Optional positive limits govern admission per connection; null is unlimited. Validate [OpenAI text equality and image coverage](../runtime-api.md) independently. Reject incompatible authoring with 422 and changes that would break existing relations with 409.

PATCH omission preserves both of the following fields. Changes replace the entire value atomically:

- [Request parameters](../../backend/internal/domain/terminaltarget/custom_request_parameters.go) are a shallow top-level overlay. Null or an empty object clears it. Respect protected keys, safe numbers and size and nesting limits. Correct field validation failures separately from malformed or unknown request fields.

- [Routing schedules](../load-balancing.md#routing-schedule-per-terminal-target) use the target's own clock. Wire windows have no stable identity for merging. Null clears all windows; an all-week union is invalid. [Validation](../../backend/internal/httpapi/management/connections/routing_schedule.go) distinguishes invalid schedules (422), overlong timezone names (400) and server timezone data failures (503).

Treat [redacted header values](../../backend/internal/httpapi/management/connections/custom_header_redaction.go) as placeholders. On update, round-tripping the sentinel for a known masked name preserves the stored value. A new or unknown header cannot use it (422).

Only send `pricing_template_id` to change [pricing](pricing-templates.md). Include both `expected_connection_updated_at` and `expected_pricing_template_id`, explicitly null for an unpriced target. Missing guards return 422; refresh stale evidence on 409.

Global connection writes, owner-scoped PUT and priority writes are rejection routes (400), not substitutes for owner-scoped PATCH.

[Copies](../../backend/internal/httpapi/management/connections/copies.go) preserve the exact upstream name and schedule. Validate the entire batch before writing, including disabled copies: same profile, family and text mode, with image coverage for the destination. Copied edges default to disabled. Report the upstream identity without disclosing secrets.

Deleting a Terminal Target removes its owner edge too, subject to enabled-model validation.

## Model Target Routes

Public model-edge creation requires an exact same-profile, same-family model ID. Check enabled targets and cycles. Never send connection pointers, patterns, priority or weights. On an internal connection edge patch only position or enabled state.

[Positions](../../backend/internal/httpapi/management/models/access_target_ordering.go) form one zero-based, contiguous sequence. Append unless inserting at an explicit index. Use the complete mixed index in `to_index` for moves and adopt the returned order. Deletion compacts the sequence; toggling does not move an edge.

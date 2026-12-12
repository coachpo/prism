# Model Configurations

[Models](../../backend/internal/httpapi/management/models/types.go) distinguish enablement from direct client entry. A non-entry remains a valid Model Target; no incoming references warrants a configuration warning. Inspect both kinds of [target](targets.md) in one ordered list.

[Endpoint lookup](../../backend/internal/httpapi/management/models/endpoint_model_lookup.go) reports reachable models, individually or in batches. It does not establish that all [direct references](endpoints.md) have been removed.

## Creation

Without an explicit enabled flag, [creation](../../backend/internal/httpapi/management/models/composite_create.go) enables the model only when an initial Terminal Target is supplied. An enabled model needs an enabled target. Inline service, target and owner edge are atomic with the model. Omitted upstream identity freezes the new model name; invalid input rejects the entire write.

Supply a profile-unique model name, native family and strategy. Updates cannot clear the strategy. Direct entry defaults to true on creation and is preserved on omission during update. Null and non-boolean values are invalid. Changing entry qualification invalidates routing; do not treat it as display metadata.

## Updates and deletion

Model updates preserve access targets. Use owner-scoped target routes to change them. Reject self-reference and cycles. Enforce [native compatibility](../runtime-api.md) even on disabled edges. Resolve duplicate names and updates that would break existing relations before retrying a conflict. A family change returns 409 while private Terminal Targets or incoming Model Targets remain, even if disabled. Outbound targets must still resolve under the proposed family.

An image capability update preserves the existing set on omission. Every outgoing Model Target and Terminal Target must serve the proposed set, and the proposed set must still serve every referring model's requirements. A conflict returns `409 openai_image_operations_conflict` without changing the model. The `details` object contains `referring_model_ids` and `target_model_ids` (client model names) and `terminal_targets` (`{id, endpoint_name, position}` objects). The position is zero-based in the mixed target list. Each group lists only incompatible references and is empty when unaffected.

If both image and text changes would break relations, the image conflict is reported first. Clearing the last capability returns `409` if it breaks an existing relation, or `400` otherwise; an OpenAI model must retain at least one capability.

Incoming model edges block deletion (409). Reassign or remove them first. Deleting the owner also removes its private Terminal Targets and their internal edges.

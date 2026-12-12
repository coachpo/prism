# Model Configurations

[Models](../../backend/internal/httpapi/management/models/types.go) distinguish enablement from direct client entry. A non-entry remains a valid Model Target; no incoming references warrants a configuration warning. Inspect both kinds of [target](targets.md) in one ordered list.

[Endpoint lookup](../../backend/internal/httpapi/management/models/endpoint_model_lookup.go) reports reachable models, individually or in batches. It does not establish that all [direct references](endpoints.md) have been removed.

## Creation

Without an explicit enabled flag, [creation](../../backend/internal/httpapi/management/models/composite_create.go) enables the model only when an initial Terminal Target is supplied. An enabled model needs an enabled target. Inline service, target and owner edge are atomic with the model. Omitted upstream identity freezes the new model name; invalid input rejects the entire write.

Supply a profile-unique model name, native family and strategy. Updates cannot clear the strategy. Direct entry defaults to true on creation and is preserved on omission during update. Null and non-boolean values are invalid. Changing entry qualification invalidates routing; do not treat it as display metadata.

## Updates and deletion

Model updates preserve access targets. Use owner-scoped target routes to change them. Reject self-reference and cycles. Enforce [native compatibility](../runtime-api.md) even on disabled edges. Resolve duplicate names and updates that would break existing relations before retrying a conflict. A family change returns 409 while private Terminal Targets or incoming Model Targets remain, even if disabled. Outbound targets must still resolve under the proposed family.

Incoming model edges block deletion (409). Reassign or remove them first. Deleting the owner also removes its private Terminal Targets and their internal edges.

# Model Guidance

Keep graph authoring separate from [private bindings](../connections/AGENTS.md) and strategy CRUD.

- Preserve the [direct-entry flag](../../../../../docs/management-api/models.md) across omission-sensitive writes while retaining non-entry traversal, incoming counts and structured warnings.
- Validate exact, ordered model targets for profile, family, depth and cycles; reject priority and weight substitutes.
- Enforce strict text equality on incoming and disabled edges as well as direct ones, independently of image containment.
- Validate the initial private target in the model transaction; derive non-persisted warnings from the final proposed graph.
- Use the shared graph analyzer and runtime’s model-bound registry projection without a second catalog or invalidation on diagnostic reads.
- Keep both binding families private, uncached and planning-neutral.
- Fetch outside transactions; lock model before [models.dev binding](../../../../../docs/management-api/model-catalog.md), recheck preview identity and never refresh over manual overrides.
- Verify fresh revision and Prism identity under lock for [Pi binding](../../../../../docs/management-api/client-export.md#persisted-pi-catalog-binding); allow cross-directory choices only within the final API and never auto-bind a search hit.
- Preserve overrides on confirmed refresh, clear them only on coordinate change or explicit reset, and do not refresh frozen source when reconfirming a rename.
- Render from saved Pi bindings with selections as assertions, excluding live and last-good discovery from render and digest.
- Read OpenCode facts in a repeatable read-only snapshot independent of Pi or live data; enforce valid limits, addressable IDs and a consumed-facts-only digest.
- Compare frozen Prism identity and final API, not directory name; separate live evidence on single-model reads without loading export graphs.
- Use the operator’s gateway and optional final key, never endpoint URLs or secrets; omit unrepresentable price groups with a warning instead of dropping entries or fabricating zero.

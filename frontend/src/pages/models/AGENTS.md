# Model forms and collection

- Keep collection, dialogs, bulk enablement, deletion, defaults and metrics in separate lifecycles; pass state and callbacks to tables.
- Non-OpenAI create payloads omit every OpenAI-only key.
- Keep one mixed order by position then ID; address moves by persisted row ID and connection actions by connection ID, never by draft index.
- Use server recursive counts and summaries rather than counting direct connections.
- Use direct-entry qualification for the URL inventory with server counts and warnings, not to exclude enabled non-entry target options.
- Follow the entry name only until first upstream edit; reuse `../model-detail/upstreamModelIdField.ts` for validation and field errors.
- Load the [three scopes](../../../../docs/statistics.md#three-scope-observability) in one batch apart from CRUD. Select the local scope block by URL; show observation count, completion or success rate, and P95 latency.
- Keep dialog session fencing when strategy defaults refresh or a modal closes; an old dialog result must not update the current form.

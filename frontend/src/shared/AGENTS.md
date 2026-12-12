# Cross-route helpers

- Keep feature payloads, schemas and mutations local to features; expose shared operator components via [design-system](design-system/AGENTS.md).
- Separate global and Default-profile query keys and invalidation from runtime traffic; do not infer cache scope from a compatibility header.
- Preserve backend field paths through `forms/serverValidation.ts`.
- Commit pager rows, source-qualified revision and evidence in one generation; deduplicate appends, preserve good rows on retry and let adapters own selection and copy.
- Share pure sort and page calculations through `table/operationalTableState.ts`; export cross-route helpers via `index.ts`.

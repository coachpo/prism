# Model features and external catalogs

- Project counts, search and identity filters from the URL-selected direct-entry, non-entry or full inventory.
- Preview direct exits in mixed order without recursion or guessing a missing provider ID.
- Isolate models.dev and Pi loading, last-good, revision and mutation state so a failure cannot hide the other panel.
- Use `catalog/pi/usePiBindingController.ts` for both hosts; re-read the full export source or individual detail binding after writes instead of patching locally.
- Never preselect exact or search candidates; bind only the chosen fresh revision and verified [Prism identity](../../../../docs/management-api/client-export.md#persisted-pi-catalog-binding).
- Reset the shared append pager on model or dialog change; preserve good rows on retry and clear selection until revision rollover is acknowledged.
- Preserve sparse override omission, null restore and explicit values; live drift alone cannot invalidate frozen rendering.

- Initialize OpenCode from eligible direct entries; on every Pi selection path require both selectable and ready, intersect on refresh, and leave repaired rows for explicit selection.

- Use the selected gateway and exported provider key, not directory provider identity, upstream URLs or service secrets.
- Repair OpenCode from persisted models.dev metadata and re-read limits in context; missing prices are warnings, not free use.
- Keep optional final-dialog keys and results outside caches and storage; invalidate even late renders on dismissal or client switch.
- Reuse rendered bytes and preserve [merge escaping](../../../../docs/management-api/client-export.md#opencode-11827-source-and-render) under Pi `providers` or OpenCode `provider`.
- Confirm shared clipboard success against the current content hash and release result bytes and Blob URLs on replacement or exit.

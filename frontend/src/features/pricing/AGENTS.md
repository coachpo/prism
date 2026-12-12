# Pricing templates and catalog import

- Keep collection, editing, usage/history and import preview lifecycles separate.
- Use complete [typed price cards](../../../../docs/management-api/pricing-templates.md) with consistent optional components; distinguish zero from missing.
- Treat the tier threshold as strict above; leave schedule and DST evaluation to the server without assuming peak costs more.
- Separate rate, usage and history panels; require edit impact before saving and actual conflict rows before reporting blockers.
- Preserve roles and windows in summaries; show retry on first history failure or stale revisions on refresh failure.

- Bind preview and drift acknowledgement to the source and selected targets; discard and re-read on changes or rejection.
- Require explicit choice unless discovery has one exact match; use the [entry-specific target defaults](../../../../docs/catalog-and-export.md) and never auto-commit or bind a model on import.
- Share `catalog/CatalogPricingDialog.tsx`, show blockers alongside discovery, lock during commit and display the stored template name.
- Refresh pricing and connection references together; preserve component order and show unknown blocker codes with the shared explanation.

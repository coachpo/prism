# Model Catalog Metadata (models.dev)

[Catalog metadata](../catalog-and-export.md) is management-only, not runtime identity, capability or route state. [Remote reads](../../backend/internal/domain/modelsdev/client.go) use bounded HTTPS with same-origin redirects, ETag revalidation and strict validation. Keep them outside transactions; only verified snapshots may enter writes. [Price import](pricing-templates.md#catalog-prices) is a separate action.

[Read](../../backend/internal/httpapi/management/models/catalog_read_projection.go) source, manual overrides and effective values separately. A match hint is not a binding. Source names never replace the Prism display name.

## Match and bind

[Automatic matching](../../backend/internal/domain/modelsdev/match.go) uses the complete model ID and the family's canonical providers. Only a unique exact match is committable without explicit coordinates. [Bind](../../backend/internal/httpapi/management/models/catalog_binding.go) against the previewed revision, model ID and family. Supply both coordinates for manual choice; an unknown offering returns 422. Re-preview on 409. Keeping the same offering preserves overrides and match source; changing it clears overrides.

## Refresh and overrides

[Refresh](../../backend/internal/httpapi/management/models/catalog_refresh.go) previews source changes, not a rematch. Confirm the provider, catalog model, binding timestamp and catalog revision together. Replace only source facts and stamps. If the offering vanished or state changed, preserve existing data and re-read.

[Sparse overrides](../../backend/internal/httpapi/management/models/catalog_override_write.go) confirm the displayed coordinates. Merge only supplied fields with current overrides; null restores the source value. Reject invalid or unknown fields. Clearing all overrides and [unbinding](../../backend/internal/httpapi/management/models/catalog_unbind.go) also require the confirmed update stamp. An already absent binding stays absent.

[Candidate search](../../backend/internal/httpapi/management/models/catalog_read_routes.go) can widen beyond family providers. Follow the returned page window and revision. Keep catalog reads, previews, errors and model detail containing catalog metadata private and uncached.

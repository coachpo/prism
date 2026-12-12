# Pricing templates

Use [management routes](../management-api.md) and [template types](../../backend/internal/httpapi/management/connections/pricing_templates.go) for methods and fields. A template prices a Terminal Target only after assignment.

## Price cards

Creation requires one [complete shape](../../backend/internal/httpapi/management/connections/pricing_template_shape.go). Standard uses one card. For generation, tiered pricing switches only **above** the input threshold. Peak/valley uses half-open windows in a named IANA timezone; require at least one window. All-week peak is valid. The roles imply no price ordering.

Provide input and output on every card and the same configured specialty components across cards. Explicit null means unconfigured, an explicit zero price means free. A missing required price is not zero. Select one card for the entire request; see [cost attribution](../statistics.md).

## Update Pricing Template

Omitting the kind keeps it. A shape edit replaces the entire card and window set; a retype requires the complete new shape and `expected_updated_at`. Refresh stale state on 409. Kind, price, threshold or schedule changes append a revision; a metadata-only rename or description edit does not.

## File import

[File import](../../backend/internal/httpapi/management/connections/pricing_template_import.go) uses the versioned create shapes, not legacy flat prices. Reject unknown or missing fields and blank prices. Preview first, review replacements and structure changes, then use the separate commit route with the exact preview hash. Changed inputs or revisions require a new preview; the batch is atomic.

## Catalog prices

Resolve the offering by binding or explicit provider/model coordinates. With explicit coordinates the accompanying model is display evidence, not part of the write identity. No selected connections means a template-only import.

[Catalog pricing](../../backend/internal/domain/modelsdev/pricing.go) is USD per million without conversion. Reject non-representable plans before writing. Only the single OpenAI context tier maps directly to the input threshold. Test raw tier and specialty parity **before** defaulting a missing reasoning price to that card's output price. Preserve explicit zero.

Keep previews and commits private and uncached. Use the same catalog revision, live template, plan and target states. Confirm drift explicitly; on 409 refresh the preview, on 422 correct the incompatibility. [Assignment](../../backend/internal/httpapi/management/connections/pricing_catalog_assignment.go) checks the timestamp and current template of every selected target. A later conflict rolls back earlier assignments and any new revision.

Creation and confirmed drift record catalog provenance. An unchanged template-only commit can be idempotent; its hash is not a one-use token. Use the returned stored name, including any collision suffix. Manual templates have no catalog coordinates; partial coordinates are invalid.

## Retirement

Inspect usage before deletion. A 409 reports referencing connections. Retirement preserves revisions and historical references but releases the offering for a **new** live template on re-import.

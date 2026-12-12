# Bounded Batch Maintenance

[Batch actions](../../backend/internal/httpapi/management/models/batch_types.go) are private and non-cacheable. Select 1–20 unique positive IDs for one action only. Limits and strategy assignment take model IDs; pricing takes Terminal Target IDs. Use positive safe-integer limits with output no larger than context. Limits change models.dev overrides for OpenCode, not Pi bindings.

[Preview](../../backend/internal/httpapi/management/models/batch_routes.go) every item, including previous values and errors. Submit the same batch and token with explicit confirmation of manual replacements. Re-preview stale state on 409. Correct invalid or unconfirmed replacements on 422. Neither partially writes. Use the applied readback and refresh affected collections.

[Price assignment](../../backend/internal/httpapi/management/connections/batch_pricing.go) serializes profile before target changes and preserves native compatibility checks even on disabled targets. Strategy changes affect route witnesses and planning; pricing affects planning, metadata-only limits do not.

# models.dev Domain

This boundary serves management and must not affect runtime routing or capability checks.

- Keep HTTPS, pinned-origin redirects, time and size bounds, singleflight and ETag revalidation in `Fetch`; inside transactions use only memory snapshots or revision checks.
- Parse prices losslessly with `json.Number`, preserving zero and rejecting a malformed catalog as a whole.
- Only auto-bind a unique exact canonical-provider match, never an arbitrary aggregator result.
- [Reject unrepresentable price plans](../../../../docs/management-api/pricing-templates.md#catalog-prices), including non-USD, audio, unsupported tiers or inconsistent specialty evidence, without conversion.
- Test raw rows before defaulting missing reasoning to the same card’s output price; keep explicit zero.
- Update affected local catalog tests with fixtures independent of the live service.

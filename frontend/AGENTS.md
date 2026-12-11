# Frontend Guide

- Use the typed management API with Default profile id `1`. Runtime self-tests have a separate client and a runtime `401` never starts operator auth recovery.
- Use the shared reference cache and auth epoch invalidation rather than page-local lookup caches. Preserve backend-attributed metrics and wire nulls.
- Type-check this unit with `pnpm exec tsc -b` or `pnpm run build`; the root tsconfig contains project references only. Select the affected runner in [dashboard contribution commands](CONTRIBUTING.md#tests-checks-and-build).

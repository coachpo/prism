# Frontend Guide

- Use the typed management API with Default profile id `1`. Runtime self-tests have a separate client and a runtime `401` never starts operator auth recovery.
- Invalidate shared references on auth epoch changes; preserve backend metric scope and wire nulls as [dashboard boundaries](CONTRIBUTING.md#dashboard-boundaries).
- From `frontend/`, use `pnpm exec tsc -b` or `pnpm run build`, not a root-only type check; select the [affected runner](CONTRIBUTING.md#tests-checks-and-build).

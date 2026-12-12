# Management API Guidance

Mount package routes through `MountManagementRoutes` to preserve platform admission, auth order, transition guards, browser checks and cache effects.

- Resolve scoped objects with `profiledomain.ResolveEffectiveProfile`, retaining storage predicates without scoping global resources.
- Reuse `responseutil` for the owning [error envelope](../../../../docs/api-reference.md#error-responses), profile errors and private headers.
- Declare route tiers and cache effects in the [platform registry](../../../CONTRIBUTING.md#contract-changes); invalidate routing only on success and keep catalog metadata planning-neutral.

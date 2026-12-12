# Operator design system

- Expose the [operator design system](../../../docs/design.md) through `index.ts`.

- Take localized copy and state from callers; keep API reads, routes, polling, profile state and feature forms or columns outside this layer.
- Check `foundation.ts`, CSS and documented token pairs with `pnpm run test:lib` from `frontend/`.
- Reuse `OperatorMissingValue`/`OperatorValue` for absent evidence, `OperatorStalenessBadge` for stale evidence, and `OperatorErrorState` for failed reads.
- Keep required primitive labels, focus behavior, and keyboard composition intact.
- Extract components shared by actual surfaces, not wrappers for every primitive.

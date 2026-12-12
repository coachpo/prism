# Load-Balance Management Guidance

Shared Ban Policy behavior belongs to `../../../domain/loadbalance/`.

- Normalize all writes and imports; serialize [default selection](../../../../../docs/management-api/load-balancing.md#strategies-and-defaults), compare expected state and block deletion of default or attached strategies.
- Preserve private current-state reads with instance, configuration, completeness and cursor identity; resetting cooldown must not mutate strategy.
- Validate event context and retention ownership instead of substituting current state for historical facts.
- Keep previews side-effect-free and Requests reads with [statistics](../stats/AGENTS.md).

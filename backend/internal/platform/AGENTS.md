# Platform Ownership

- Production wiring must pass each service its own pool and protect proxy, telemetry, feedback, management, cache and background lanes. Do not add a direct or inline fallback for scheduled or durable side effects.
- Keep retention horizon maintenance in the log-retention owner; management jobs own execution and publication of manual reclaim. Preserve retained-state guards in the migration runner.
- New resources need an explicit close or drain owner in the [startup and shutdown sequence](../../ARCHITECTURE.md#process-lifecycle).

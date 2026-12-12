# Platform Ownership

- Protect separate [database lanes](../../../docs/priority-enforcement.md); never substitute inline work for a scheduled or durable handoff.
- Keep horizon maintenance separate from management-job execution and publication of manual reclaim.
- New resources need an explicit close or drain owner in the [startup and shutdown sequence](../../ARCHITECTURE.md#process-lifecycle).

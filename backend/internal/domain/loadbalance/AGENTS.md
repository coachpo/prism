# Loadbalance Domain

`retry_preview.go` must use the same policy as runtime feedback.

- Keep deterministic profile/connection transitions and inclusive [retry and ban thresholds](../../../../docs/management-api/load-balancing.md); local state and UNLOGGED tables are not history.
- Preserve event types and their operator summaries together.
- Preserve explicit missing evidence rather than deriving UI state from absent events.
- Provider transport and feedback dispatch stay in [runtime](../../httpapi/runtime/AGENTS.md).

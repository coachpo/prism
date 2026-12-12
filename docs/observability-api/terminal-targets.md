# Endpoint Terminal Targets

Select one endpoint and choose final execution or route attempt. [Terminal Target statistics](../../backend/internal/domain/stats/terminal_targets.go) distinguish coverage of usage, attempts and recorded routing events. A missing event window is not evidence that a target was never banned. Reserve the cost segment selector for final execution; do not charge attempts.

Use the [endpoint summary](../../backend/internal/domain/stats/terminal_target_summary.go) across all targets, not a sum of the page. A 2xx stream can still fail or lose its client after HTTP success. A cancelled hedge loser is neither a success nor a failure.

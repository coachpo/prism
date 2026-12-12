# Priority Enforcement And Operator-Facing Failure Modes

Use [Operations](operations.md#diagnose-routing-and-observability) to identify the delayed or saturated owner.

Assign [trusted priority](../backend/internal/platform/priority/priority.go) before acquiring shared resources. Proxy, tiered management and scheduled work use different budgets; callers cannot elevate themselves. See [priority regression ownership](../backend/tests/AGENTS.md).

Keep [database lanes](../backend/internal/platform/db/pools.go) isolated. Management and background saturation must not consume protected proxy capacity. Diagnose execution, telemetry, feedback and cache pressure separately.

Honor `Retry-After` on management overload instead of increasing concurrency. [M3 work](../backend/internal/platform/admission/controller.go) also consumes shared M2 capacity while preserving its reservation. The [startup admission budget](../backend/internal/platform/http/startup_config_runtime.go) does not impose a global proxy count. Target-level capacity still applies.

[Scheduler lag](../backend/internal/platform/background/scheduler.go) can delay dashboard and telemetry materialization, management side effects, cache warming and key-usage flushing. Do not bypass queueing, coalescing, retries or drain policy with inline work, unmanaged timers or borrowed database handles.

A [management outbox](../backend/internal/platform/managementsideeffects/outbox.go) event commits with the mutation. Later invalidation or dispatch failure may retry or become permanent; it does not roll back the mutation. [Incident alerts](../backend/internal/platform/alerting/outbox.go) enqueue with the load-balancing event, not as inline webhook calls.

## Runtime handoffs

- Successful forwarded 2xx responses require [durable handoff](../backend/internal/httpapi/runtime/response_write_handoff.go). Buffering commits completed evidence before output. Passthrough and SSE accept a row before flushing and finalize after capture.
- Non-2xx activity and eligible planning or terminal failures first enter a bounded [scheduled queue](../backend/internal/httpapi/runtime/runtime_side_effects.go). Rejection, terminal failure or shutdown can lose them.
- [Materialization](../backend/internal/httpapi/runtime/telemetry_outbox.go) commits request, audit, usage and proxy-key evidence with the outbox acknowledgement. [Feedback](../backend/internal/httpapi/runtime/feedback_pipeline.go) is separately lossy under pressure; account for drops without blocking responses.

Transport exhaustion and the launch cap preserve real attempts separately from the finalized gateway result. A zero-launch execution failure can produce a diagnostic row, not a fabricated provider attempt. Registry, unknown or non-entry model, family and malformed-body rejections before eligible handoff produce no request history.

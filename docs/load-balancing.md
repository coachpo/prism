# Load Balancing and Failover

## Unified Model Access Routing

Apply each model's [strategy](management-api/load-balancing.md) once to its enabled, mixed Model and Terminal Target order. A Model Target occupies one peer slot. Resolve its child using that child's own strategy and cursor, keeping the resulting attempts contiguous **in the plan**. At execution [defer waiting targets](runtime-api.md#routing-failures) behind nonwaiting candidates, including later parent peers.

- `single` considers only the first enabled peer. A closed window on that peer can take the entire model offline.
- `fill-first` follows authored order.
- `round-robin` [rotates direct peers](../backend/internal/httpapi/runtime/proxy_selector_helpers.go) before eligibility checks. A changed enabled set or order starts a new cursor; an identical returning set can reuse one.

A closed or otherwise unavailable peer still occupies its rotation slot. With N peers and k consecutive closed slots, the next eligible peer gets (k+1)/N of first choices over complete rotations if availability otherwise stays fixed. Filtering first would restart rotation at window changes. For timed alternatives prefer fill-first or round-robin.

A launch is bound to the selected target path; the request can still move on to another candidate before downstream commitment.

## Load Balancing & Failover

- Qualifying transport errors and configured failure statuses trigger failover and Ban Policy feedback.
- [Reroute statuses](management-api/load-balancing.md) reject only this request on the current target. Continue without changing retry counts, bans or cooldown. If no later response supersedes it, return the last rejection with its original status and bounded body. Keep `reroute` distinct from `failover` in history.
- Other client errors must not clear existing Ban Policy state.

Qualifying HTTP failures and transport errors use the same retry-window policy on the private connection. Ban thresholds apply to cumulative retries. [Successful feedback](../backend/internal/domain/loadbalance/runtime_local_feedback.go) clears local retry and ban state.

A [first SSE error](runtime-routing.md#runtime-request-streaming) can trigger request-scoped rerouting independently of HTTP status policy. Never switch upstreams after committing headers, a flush or bytes.

### Terminal Target Request Health

Separate live Ban Policy observations, [retained success rates](observability-api/connection-success.md) and actual probes. A currently available target may be outside its routing window. The latest successful response-header latency is one sample, not TTFT or a percentile.

Distinguish read failure, partial or paged evidence, nonparticipation, an unevaluated schedule and a genuinely unobserved target. An unmetered in-flight count is absent, not a measured zero.

[Cooldown reset](management-api/load-balancing.md#current-state-and-reset) preserves QPS, in-flight counts, last success, header latency and rotation.

### Routing Schedule per Terminal Target

[Weekly windows](../backend/internal/domain/terminaltarget/routing_schedule.go) use the target's IANA timezone, not display settings. Each half-open window starts on its selected weekday (Monday is bit zero). An end above 1440 continues into the next day; the mask still names the opening day. Adjacent windows meet without overlap. To allow all times omit the schedule, not an all-week union.

Evaluate once at planning time after ban filtering. Skip closed targets; exclude an unresolved timezone rather than release traffic at an unintended time. Do not interrupt an in-flight request or recalculate windows during failover. See [schedule-only and mixed errors](runtime-api.md#routing-failures); unknown timezone evidence cannot establish a reopening time.

Compare local wall time. Missing or repeated local minutes at clock changes affect windows that include those minutes.

A window can open or close without a configuration change. Different server clocks or timezone databases can disagree at the boundary.

Static diagnostics describe schedule coverage, not whether a window is open now. Use the server's live verdict only until the reported boundary. Downgrade stale evidence instead of recomputing it in the browser.

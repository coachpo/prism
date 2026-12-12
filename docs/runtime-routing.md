# Runtime Routing

Use the [runtime API](runtime-api.md) for wire and error behavior. Freeze Default configuration once per request. Expand a direct entry to ordered candidates; rejected inputs are not attempts. `X-Prism-Ingress-Request-Id` is server-owned. Accepted proxy operations carry the canonical ingress ID, but early rejections and the local model list have only branch correlation. A header does not prove [retention](statistics.md).

## Runtime Request (Streaming)

For Gemini, [resolve the path model and select candidates once](../backend/internal/httpapi/runtime/runtime_planning.go) before deciding whether to stream or buffer the body. A JSON overlay or generation-parameter inspection must not advance routing a second time or mix in a newer configuration. If all planned candidates are excluded before launch, report the exclusion rather than an upstream transport failure.

Before the first downstream byte, Prism can still select another candidate. After the stream commits, no retry or replay can start. Cancellation and completion release admission; accepted telemetry is finalized when possible.

Only inspect a bounded prefix of a 2xx SSE response when another candidate remains. Pass through unchanged bytes unless the [first event signals a provider error](../backend/internal/httpapi/runtime/stream_start_inspection.go). Do not inspect the last candidate. Abandon a rejected stream without retaining a fallback or applying Ban Policy feedback, regardless of configured HTTP reroute codes. Record the stream failure and next launch as a reroute, not failover. See [ADR 0001](adr/0001-keep-stream-start-rejections-request-scoped.md).

For streamed Chat Completions, [request a usage chunk](../backend/internal/gateway/provider/openai/adapter.go) when the caller has not specified `include_usage`. Replace missing or null `stream_options`, but preserve an explicitly supplied member, including false. A final usage-only chunk is visible to the client. Other protocols have independent usage signals. [Responses](runtime-api/responses.md) can supply usage even on incomplete terminal events.

## API Family Routing

Native operation and credential scheme are separate. On Gemini, omitted `auth_type` or `gemini` uses Bearer; `gemini_api_key` selects `x-goog-api-key`. See [provider credentials](../backend/internal/providerauth/providerauth.go).

## Custom Header Injection

Use the [header policy](../backend/internal/httpapi/runtime/upstream_header_policy.go) for exact names. Responses use an allowlist: preserve backpressure signals, not upstream cookies, private identity or CORS decisions.

Requests preserve ordinary caller headers to retain native client behavior. Exclude hop-by-hop and transport-controlled headers, all caller credential forms regardless of family, and provider-controlled names. Recompute transport headers: forwarding compression negotiation can leave usage and stream parsers with unreadable bytes.

The [seeded Cookie rule](../backend/internal/platform/startup/defaults.go) is switchable, not a hard transport exclusion. On shared upstream credentials, forwarding cookies can carry one caller's session across that boundary.

Pass through the caller's User-Agent unless blocked or explicitly overridden. An endpoint-specific requirement belongs in target custom headers. Keep caller and upstream attribution distinct; suppress Go's default agent when neither supplies a value.

Custom headers override ordinary names case-insensitively, not controlled auth or version headers. Apply the blocklist again after overrides. Withholding is not erasure: [audit](audit.md) accounts for caller and sent headers. Configured rules may strengthen but never weaken fixed redaction.

## Custom Request Parameter Overlay

After native model/path rewriting apply each target's [validated overlay](../backend/internal/domain/terminaltarget/custom_request_parameters.go) only at the top level. Preserve other fields; replace nested values wholesale. A null member is literal, not a deletion. In particular a configured `stream_options` overrides the Chat usage request.

On re-encoding discard stale body-dependent headers from all sources and recompute length. Non-identity encoding fails on overlaid Gemini requests with 415; body-bound operations can instead fail JSON parsing with 400.

One configured candidate requires a replayable body for the request. A Gemini path probe must not validate or overlay an unread body. Apply [body limits](runtime-api.md#unsupported-routes-and-methods) per attempt; retries, failovers and reroutes must not share mutable bodies.

Invalid persisted parameters block an initial snapshot; on refresh retain the last good one. Do not echo values in validation errors or logs. Capture audit and generation evidence from each final upstream body under the applicable [capture limits](audit.md).

## Planning and execution

A target lease precedes a provider launch. The [runtime transport](../backend/internal/httpapi/runtime/service.go) adds no strategy timeout or active connection cap. `runtime.sideEffects.attemptTimeout` budgets activity handoff, not provider requests.

Freeze a single planning instant across probes, schedule evaluation and pricing. Recheck admission and bans at execution time. Select operation hooks by their registered collection, not a name heuristic: count and compact operations have dedicated handling. See [routing failures](runtime-api.md#routing-failures) for partial versus exclusive exclusions. Retry waits defer a candidate; bans exclude it.

Retry and ban state, capacity, leases and rotation cursors are process-local. Restart loses these observations; retained SQL compatibility tables are not the current provider. Use durable events for history.

Apply each model's [strategy](load-balancing.md) to one mixed [target sequence](management-api/targets.md) using the [native gates](runtime-api.md).

Only active owner-backed targets enter the runtime snapshot. A missing upstream identity invalidates the replacement; keep the last good generation. Rewrite the provider request body or Gemini path with that target's frozen upstream ID. Preserve logical model attribution for routing, capabilities and pricing. Do not rewrite the provider's returned model name. During a model-only [JSON rewrite](../backend/internal/gateway/provider/request_body.go), preserve other member values, including nested schema property order and large integer literals. Do not promise byte-identical whitespace or top-level ordering.

## URL Path Joining

Configure [endpoint prefixes](management-api/endpoints.md#base-url-validation) for the actual upstream. Runtime appends the registered operation path without deduplicating version segments; a base ending in `/v1` can therefore produce `/v1/v1/…`.

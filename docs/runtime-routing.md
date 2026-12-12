# Runtime Routing

This document follows a request through the exact operation match, frozen routing plan, target selection, and provider attempt. See the [Runtime API](runtime-api.md) for supported routes and wire behavior.

## Request Flow

The [runtime registry](../backend/internal/httpapi/runtime/operations.go) determines the operation and how it binds the caller's model. The request freezes Default configuration once. A direct entry expands into ordered Model Targets and Terminal Targets; a terminal launch sends that target's upstream model ID using the bound Endpoint. Planning precedes provider transport; rejected inputs do not become attempts. `X-Prism-Ingress-Request-Id` is server-owned. Accepted proxy operations carry the canonical ingress ID; early rejections and the local models list carry only a branch correlation token and produce no durable ingress row. The header alone never proves retention. Follow [retained history](statistics.md) for finalized evidence.

### Runtime Request (Streaming)

Before the first downstream byte, Prism can still select another candidate. After the stream commits, no retry or replay can start. Cancellation and completion release admission; accepted telemetry is finalized when possible.

Prism inspects a bounded prefix only for an upstream `2xx` SSE response and only while another candidate remains. If the prefix contains no recognizable first-event error, Prism forwards the buffered bytes unchanged. The final candidate is not inspected. A recognized error is an SSE `error` event, JSON `type: "error"`, or a top-level `error` object or non-blank string.

A recognized first-event error closes the rejected stream and moves to the next candidate without writing shared Ban Policy feedback. The configured HTTP reroute-status list does not govern this check; unlike a reroute HTTP response, the abandoned stream is not retained as a fallback. The record uses `attempt_result = stream_error`, `stream_outcome = provider_incomplete` and `failure_stage = stream`; the next launch records `attempt_trigger = reroute`. See [first-event inspection](../backend/internal/httpapi/runtime/stream_start_inspection.go) and [ADR 0001](adr/0001-keep-stream-start-rejections-request-scoped.md).

Streaming OpenAI usage instrumentation: for `openai.chat_completions` requests whose body sets `stream: true`, the OpenAI adapter injects `stream_options.include_usage = true` into the upstream body before transport. OpenAI-compatible upstreams emit the final usage chunk only when the caller asks for it, so without the injection every streaming attempt persists NULL token components and `pricing_status = unpriced` / `unpriced_reason = MISSING_TOKEN_USAGE`. Caller intent wins: a client-supplied `stream_options` object that already declares `include_usage` is forwarded unchanged; a missing key or an explicit JSON `null` is treated as unset and receives the injected object. The injection is scoped to Chat Completions - `openai.responses` reports usage in its terminal `response.completed`, `response.incomplete`, or `response.failed` event, and Anthropic and Gemini streams carry usage natively, so none of them are modified. The injected upstream body is what audit body capture stores, and the extra `choices: []` usage chunk is forwarded to the client verbatim.

### API Family Routing

Native request and response shape stays with the [resolved operation](runtime-api.md). Runtime routing does not translate sibling operations and is independent of the management profile header. For a Gemini Terminal Target, omitting `auth_type` or choosing `gemini` sends the Endpoint key as Bearer; `gemini_api_key` sends it in `x-goog-api-key`. See [provider credentials](../backend/internal/providerauth/providerauth.go).

### Custom Header Injection

When a connection has `custom_headers` configured, they are injected into the upstream request after all other headers:

```
build_upstream_headers():
  1. Start with the caller's headers, withholding only hop-by-hop headers and host, transport-controlled headers (accept-encoding, content-length), the caller's own credential headers (authorization, x-api-key, x-goog-api-key), and names the provider auth profile controls
  2. Apply blocklist sanitization to client-supplied headers
  3. Add api-family auth headers
  4. Add api-family extra headers (e.g., anthropic-version)
  5. Apply connection custom_headers (from `connections.custom_headers` JSON), skipping proxy-controlled auth/version header names
     -> Same-name ordinary headers from earlier steps are overwritten
  6. Apply final blocklist pass (with api-family auth/version headers protected)
     -> Blocked headers cannot be reintroduced by custom headers
  7. Return final header dict
```

Upstream response headers are filtered by a fixed allowlist before relay: `content-type`/`content-length`/`content-encoding`/`content-disposition`, `cache-control`, `date`, `etag`, `last-modified`, `vary`, `retry-after`, `request-id`, and any header starting with `x-ratelimit-`, `anthropic-ratelimit-`, or `openai-`. `set-cookie`, `server`, vendor-private `x-*` headers and upstream `access-control-*` decisions are never relayed: Prism owns this response.

Outbound client headers are governed by a blocklist, and the Header Blocklist is part of it. The caller's headers reach the upstream as sent, except for four categories that are wrong to copy rather than merely revealing:

| Category | Headers | Why |
| --- | --- | --- |
| Hop-by-hop | `connection`, `keep-alive`, `te`, `trailers`, `transfer-encoding`, `upgrade`, `proxy-authenticate`, `proxy-authorization`, `host` | They describe this connection, not the next one (RFC 7230 §6.1) |
| Transport-controlled | `accept-encoding`, `content-length` | Prism recomputes them; the runtime transport sets `DisableCompression`, so a forwarded `gzip` would return a body the streaming parsers cannot read, breaking usage, token, and output-rate extraction |
| Caller credentials | `authorization`, `x-api-key`, `x-goog-api-key` | Prism authenticates with the connection's own key; forwarding these leaks a client credential to a third party and can collide with the header Prism sets. Checked as a full set, because the auth profile's controlled names only cover the active api family |
| Provider-controlled | The active auth profile's `AuthHeader` and `ExtraHeaders` | Prism sets them downstream in the same pipeline |

A blocklist rather than an allowlist because the goal is that the upstream cannot tell a gateway is there at all. A request stripped down to a handful of protocol headers is itself an anomaly — no real client sends an empty User-Agent and nothing else — so reproducing what the caller sent is what keeps Prism from announcing itself. Which of the remaining headers are undesirable is a deployment question, not a protocol one, and it is answered by the Header Blocklist at runtime rather than by this list at compile time.

`cookie` is withheld by a seeded system rule rather than by the code above, because it is the one caller header whose forwarding is a question about the deployment rather than the protocol. On a shared instance several callers authenticate through one upstream key, and a forwarded `Cookie` would carry one caller's session into requests the others also make. A deployment where the upstream genuinely needs it can disable the rule: system rules cannot be deleted or repatterned, but `enabled` is mutable, so the safe default keeps its escape hatch.

`user-agent` is forwarded, and is worth calling out because it was previously withheld. Withholding it was a negative trade for the gateway-invisibility goal: an empty User-Agent is a stronger signal that a proxy is present than any real client string is, and it made acceptance depend on Prism rather than on the caller. An upstream that only accepts particular User-Agents is still stating a fact about that endpoint, so `connection.custom_headers` remains the way to pin one value for that endpoint; it overrides the forwarded one, and `request_logs.user_agent_overridden` records that the upstream value differed from the caller's. Only when neither the caller nor `custom_headers` supplies one does Prism send an empty User-Agent, to keep net/http from substituting its `Go-http-client` default and naming the gateway's implementation outright.

Withholding a header does not erase it. The audit trail records the headers the caller actually sent unioned with the headers Prism actually forwarded, so an operator can answer both "did my client leak something" and "what did Prism send" from the same record. The Header Blocklist applies twice over: it stops a matching header from being forwarded, and it is fed to the audit scrubber as extra sensitive-name rules so the value is redacted in diagnostics and audit as well. It can only make either stricter — it never weakens the fixed `safediag` bottom line.

Custom headers are a power-user feature and the supported way to pin a header for one upstream regardless of what the caller sent. They can override ordinary forwarded headers, but they cannot override Prism-controlled authentication or provider-version headers and cannot re-add headers blocked by the Header Blocklist. This is enforced by skipping proxy-controlled custom header names and applying the blocklist last in the header construction pipeline.

### Custom Request Parameter Overlay

Terminal Targets can carry an optional static top-level JSON object (`connections.custom_request_parameters`). When any planned candidate for a request has a non-empty configuration, Prism must buffer the ingress body, verify it is a JSON object, and materialize a per-attempt upstream body before provider transport:

```
build_planned_terminal_attempts():
  1. For each candidate attempt, build the provider-native upstream request (adapter model/path rewrite)
  2. If the Connection has no custom_request_parameters: use the existing body unchanged
  3. Otherwise overlay O onto the native body B:
       R = deep_copy(B)
       for k in sorted(top_level_keys(O)): R[k] = deep_copy(O[k])
       re-encode R and enforce the 20 MiB effective-body limit
  4. Re-extract the attempt's generation-parameter snapshot from its own final body
  5. Mark the plan as requiring a replayable body (streaming request-body fast path disabled)
```

Overlay rules: non-conflicting client top-level fields are preserved verbatim; matching top-level keys are replaced wholesale (nested objects are never recursively merged); configured `null` is sent as literal JSON null; there is no delete-member syntax. `model`, `models`, `stream`, `messages`, `input`, `contents`, `instructions`, `system`, and `systemInstruction` are protected and can never appear in the configuration.

The overlay runs after adapter body construction. Configured `stream_options` replaces the value Prism injected for streaming Chat Completions. Setting it to JSON `null` sends a literal null; it does not omit the field. The overlay has no delete-member syntax.

Body-dependent headers (`Content-Encoding`, `Content-MD5`, `Digest`, `Content-Digest`) are stripped from client headers, provider auth extras, and Connection `custom_headers` whenever an overlay re-encodes the body; `Content-Length` is recomputed from the merged body. Non-identity `Content-Encoding` cannot be re-encoded: Gemini path-bound operations with a configured candidate reject it with `415`, while body-bound OpenAI/Anthropic operations keep the existing `400` malformed-body path.

Buffering decisions:

- If any candidate has non-empty parameters, `requiresReplayableRequestBody` becomes true and `canStreamIncomingRequestBody` returns false; Gemini `streamGenerateContent` then uses the two-phase planning boundary (probe with `rawBody == nil` only decides the replayable requirement, never overlays or 400s; the second full plan reads the body and materializes the merged body).
- With no configured parameters anywhere, the existing request-body streaming fast path is preserved unchanged.
- Each attempt owns an immutable merged body; failover, retry, or reroute candidates never share mutable maps, slices, or buffers.

Fail-closed boundaries: non-object ingress fails with `400` before admission/transport; planning-snapshot compilation fails on invalid persisted data (cold start fails, hot refresh keeps the last-good snapshot); validation errors and logs never echo configuration values. Audit body capture stores each attempt's final merged body; request-log generation parameters are extracted per attempt from its final body.

## Routing Strategies and Runtime Health Signals

### Routing policy contract

- Models attach one Default-profile explicit loadbalance strategy.
- Strategies carry the routing family field `legacy_strategy_type` (`single`, `fill-first`, or `round-robin`).
- Strategies also carry explicit Ban Policy fields for failure status codes, retry delay, backoff, jitter, retry-window limits, `cycle_retry_attempt_limit`, `ban_cumulative_retry_attempt_threshold`, ban mode, and ban duration.
- Retry-cycle exhaustion is inclusive at `cycle_retry_attempts >= cycle_retry_attempt_limit`.
- Ban creation is inclusive at `cumulative_retry_attempts >= ban_cumulative_retry_attempt_threshold`; the runtime never derives this threshold from the cycle limit.
- `ban_mode` accepts `off`, `temporary`, and `until_reset`. The `until_reset` mode keeps a terminal target's current connection row banned until the current-state reset endpoint clears it.
- The loadbalance strategies page exposes a `Create Defaults` action that explicitly creates `Default single routing`, `Default fill-first routing`, and `Default round-robin routing` for Default profile id `1`.
- Outbound provider requests carry no connection or timeout limits; `runtime.sideEffects.attemptTimeout` applies to scheduler-owned runtime activity handoff work, not to per-strategy timeout fields.

### Runtime execution pipeline

1. The operation registry resolves the exact runtime operation and hook collection before the request body is consumed.
2. Request setup resolves the frozen Default profile id `1` model by exact direct-entry lookup (`DirectModelsByID`), then uses the all-enabled `ModelsByID` graph index for ordered access targets, recursive Model Targets, the attached strategy, and one immutable effective strategy snapshot for the request.
3. Planner and runtime-state helpers use the production `LocalRuntimeStateStore` to build the current candidate set from admission counters, leases, round-robin cursors, and Ban Policy retry-window state. A connection carrying a routing schedule is additionally required to be inside one of its windows at the planning instant; the window check runs after Ban filtering, so a target excluded by its schedule is one already known to be otherwise usable.
4. The shared execution core claims per-attempt local leases before any client-visible bytes are committed; outbound provider calls use the limit-free runtime HTTP client, while scheduler-owned runtime activity handoff work uses `runtime.sideEffects.attemptTimeout`.
5. Operation request, response, and stream hooks interpret provider-native payload details by `HookCollectionID`, not necessarily operation name. Token-count and compact operations use their dedicated collections; passive outcomes feed back into process-local connection state while durable `loadbalance_events` retain transition history and model-policy snapshots, including `cycle_retry_attempt_limit` and `ban_cumulative_retry_attempt_threshold` when Ban Policy evaluation produced the event.

Runtime request bodies are capped at `20 MiB`; oversized supported-operation requests return JSON `413` with `error: "request_body_too_large"` and `limit_bytes` as documented in the [request size contract](runtime-api.md#unsupported-routes-and-methods). Candidates inside their retry window are tried after the other candidates instead of being skipped; if every candidate is banned, the gateway returns `503` with routing-availability detail. If all otherwise available candidates are blocked by admission limits, runtime returns `503` with `error: "admission_exhausted"` plus route-reason metadata before upstream transport. If every evaluated candidate was excluded solely by its routing schedule, runtime returns `503` with `terminal_target_schedule_closed` or `terminal_target_schedule_unresolvable` (see [Routing Failures](runtime-api.md#routing-failures)). Exact facade routing, context-window preflight filtering, regex matching, capability-metadata expansion, hidden weight or tier semantics, and response-body model rewriting are retired. Request logs and usage events keep the existing requested-model and resolved-target fields.

### Runtime State Residency

Production creates a fresh `LocalRuntimeStateStore` for every process. It owns connection-level Ban Policy state, admission counters, in-flight lease counts, connection round-robin cursors, and model-target round-robin cursors. A normal restart resets this hot state safely.

The SQL tables `routing_connection_runtime_state`, `routing_connection_runtime_leases`, and `loadbalance_round_robin_state` remain compatibility schema, not the runtime hot path. Prism does not rely on startup reconciliation or persistent SQL leases for active routing. Durable `loadbalance_events` remain the historical record of routing transitions and incidents.

## Unified Model Access

### Unified Access Concept

Models resolve through ordered access targets. Public target authoring points only to other same-profile, same-`api_family` models. Terminal Targets are the product-facing model-private endpoint bindings. They remain in `model_access_targets` as internal `connection` ownership and terminal routing edges backed by `connections` rows. Model targets can chain until a Terminal Target is reached, and the runtime records requested model, final target model, selected terminal target, and endpoint for observability. The requested model enters planning by exact `model_id`, not by regex, capability metadata, facade policy, or context-window preflight matching.

### Unified Access Rules

- Access targets must stay in the same profile and same `api_family`.
- Compatibility connection targets are terminal and are presented as Terminal Targets in product-facing routing surfaces.
- Model targets can chain, but cycles and self-targets are rejected.
- Endpoints are reusable. Terminal Targets are created and managed from model detail through model-scoped connection routes while retaining `connections` and `connection_id` compatibility names.
- Every access target carries explicit ordering metadata.
- Access-target `position` orders all rows of both types in one global mixed sequence and is not priority, tier, or weight; Model Target and Terminal Target rows are type-neutral peers and no target type holds a hidden priority.
- `single`, `fill-first`, and `round-robin` run once over the enabled mixed rows. A Model Target row is an atomic parent peer whose child attempts stay one contiguous block; child models keep their own strategy and round-robin cursor.
- Model IDs are unique within a profile.
- The gateway may normalize provider request payloads before forwarding. Every selected Terminal Target carries an explicit persisted `upstream_model_id`, and every upstream attempt rewrites the provider model identity to that target's frozen value instead of the final logical target model ID. Runtime snapshots load only active owner-backed connections; a missing or blank identity on such a row makes the replacement snapshot invalid so hot refresh retains its last-good generation, while orphan connections are excluded. The entry `model_id` the client addressed stays the logical identity for attribution, capability checks, routing, and pricing; only the actual upstream body/path uses the frozen upstream ID. A body rewrite replaces only the top-level `model` member and forwards every other member's JSON verbatim, so nested key order (such as Structured Outputs schema properties) and large integer literals reach the upstream unchanged. Prism does not rewrite response-body model identity on the client-facing way back out.

Model contracts require `api_family`; OpenAI operations also apply the separate text and image capability gates described in [OpenAI text mode equality](runtime-api.md#openai-native-mode-equality-strict) and [OpenAI image capability](runtime-api.md#openai-image-capability-independent-dimension-containment).

### Unified Access Resolution

```
resolve_access(profile_id, model_id):
  config = lookup(profile_id, model_id)
  authored_peers = ordered_enabled_targets(config)   // mixed rows, sorted by (position, id)
  effective_peers = order_for_strategy(strategy, authored_peers)

  first_compatibility_error = nil
  for peer in effective_peers:
    candidate = resolve_peer(peer)                  // Terminal row -> direct attempt
                                                     // Model row -> recursive child resolution
    if candidate is a compatibility miss:
      remember first miss in effective order
      continue
    if candidate has no eligible terminal attempts:      // includes Ban filtering
      continue
    if candidate's connection has a routing schedule and is outside it:
      continue                                             // evaluated after Ban filtering
    append candidate attempts as one contiguous block

  if resolved has terminal attempts and connections:
    return resolved
  if first_compatibility_error exists:
    return first_compatibility_error
  return no_eligible_target
```

The three strategies act on the same enabled mixed rows: `single` keeps only the first enabled row, `fill-first` walks the authored mixed order, and `round-robin` rotates the direct mixed rows once per request (each row occupies one cursor slot; a child model's expanded attempts do not enlarge the parent modulus, and the child claims its own cursor keyed by its own source model, strategy, and target-set hash). An enabled but currently unavailable or incompatible row still consumes its round-robin slot; eligibility is judged after rotation. Reordering, adding, removing, or toggling rows changes the target-set hash, and a new hash starts a fresh cursor while a reappearing identical hash may continue its existing cursor. Cursors are process-local.

Because eligibility is judged after rotation, a routing schedule shifts which row wins the first attempt rather than removing a cursor slot. A row that is outside its window still consumes its slot, so the first in-window row following a run of `k` consecutive out-of-window rows receives `(k+1)/N` of the first-attempt share for as long as that run lasts. This is a deliberate trade: the alternative filters before rotation, which would change the target-set hash whenever a window opens or closes and restart the cursor from zero each time. The skew matters most under the intended usage of switching upstreams by time of day, where most rows go out of window together — five rows with three of them scheduled for the night leave the remaining two splitting first attempts four to one throughout the day. Availability is unaffected: every in-window row is still attempted in order on failure.

### Default profile and active runtime separation

Profile-scoped management APIs are frozen to Default id `1`. They accept `X-Profile-Id` for frontend compatibility, but the backend ignores the header value. Runtime proxy traffic ignores that management header and resolves through the frozen Default profile id `1` runtime snapshot.

## Request-Derived Metrics

Use [three-scope observability](statistics.md#three-scope-observability) for ingress, final-execution and attempt identity and cost. Retained telemetry does not establish manual probe health.

### URL Path Joining

Endpoint `base_url` values may include an upstream path prefix such as `/v1` or `/v1beta`. On create and update, Prism strips trailing slashes, requires a scheme and host, and rejects query strings or fragments. Runtime joins the normalized endpoint path with the allowlisted operation path for the selected request; do not assume overlapping segments are deduplicated.

Prism does not document or apply version-segment de-duplication. Operators should configure endpoint paths to match the operation path shape expected by that upstream.

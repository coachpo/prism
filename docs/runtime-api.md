# Runtime API

> **读取时机**：更改运行时方法、路径、原生能力、流或非流协议行为之前。
>
> **适用路径**：`backend/internal/httpapi/runtime/**`、`backend/internal/gateway/provider/**`

Prism supports only the [registered operations](../backend/internal/httpapi/runtime/operations.go), not entire vendor route groups. Runtime traffic uses Default profile 1 regardless of `X-Profile-Id`. See [routing and execution](runtime-routing.md) and [shared HTTP behavior](api-reference.md).

[HTTP admission and authentication](../backend/internal/platform/http/runtime_branch.go) can reject a request before operation matching. With auth enabled, use an active, unexpired [proxy key](management-api/settings.md#proxy-api-keys). Bearer takes precedence over `X-API-Key`, then `X-Goog-Api-Key`. Missing and invalid keys both yield 401. Published rotations, disabling and expiry affect new requests. With auth disabled supported operations are open.

## Supported Runtime Operations

- OpenAI [Models](runtime-api/models.md), [Chat Completions](runtime-api/chat-completions.md) and [Responses](runtime-api/responses.md).
- Responses [input tokens](runtime-api/responses-input-tokens.md) and [compaction](runtime-api/responses-compact.md); image [generations](runtime-api/image-generations.md) and [edits](runtime-api/image-edits.md).
- Anthropic [Messages](runtime-api/messages.md) and [token count](runtime-api/anthropic-token-count.md).
- Gemini [generate content](runtime-api/generate-content.md), [stream content](runtime-api/stream-generate-content.md) and [count tokens](runtime-api/gemini-count-tokens.md).

The registered operation name is the telemetry identity, not a family alias. Gemini model bindings accept a single nonempty path segment without `/` or `:`.

## Unsupported Routes and Methods

An unregistered operation returns 404; a wrong method returns 405 with `Allow`. [Registry rejection](../backend/internal/httpapi/runtime/ingress.go) precedes body reads, planning, target admission, provider calls, telemetry, audit and feedback.

Forwarded operations share the [request-size limit](../backend/internal/platform/bodylimits/body_limits.go). Oversize returns `413 request_body_too_large` with the byte limit. A known oversized length fails before planning. For an unknown-length Gemini upload, routing precedes size detection. A directly streamed body can already have reached the provider when the limit is hit. The cancelled attempt remains visible; the final 413 does not count as a provider failure.

If any planned candidate has [request overlays](management-api/targets.md), require a JSON object (400) and identity encoding for Gemini (415). Recheck the merged size per attempt (413). Reject before Terminal Target admission, failure counting, provider transport and audit-body capture.

## Routing Failures

Only enabled direct entries qualify as roots. A non-entry returns 404 without request history, but an enabled child may serve a parent. [Strategy and availability](load-balancing.md) determine which leaves remain. A retry delay lowers priority, not eligibility. [Try waiting targets](../backend/internal/httpapi/runtime/request_execution_loop.go) in planned order after nonwaiting candidates. A ban still excludes a target. With no eligible target, no attempt starts and the gateway returns 503. If admission blocks all otherwise eligible attempts, the response is `503 admission_exhausted`.

If all launched transports fail with no response to return, the [gateway](../backend/internal/httpapi/runtime/request_execution.go) returns `502 transport_error`. Exhausting the launch budget returns `503 attempt_budget_exhausted`. Neither final error adds a fictitious upstream attempt.

[Schedule errors](../backend/internal/httpapi/runtime/planning_schedule_codes.go) are 503 only under exclusive schedule attribution: `terminal_target_schedule_closed` when all evaluated targets were closed, `terminal_target_schedule_unresolvable` if any timezone could not resolve. Mixed causes keep the ordinary error with a partial exclusion count. Respect truncated identity lists and unknown next-open times; do not infer missing timestamps.

[Request detail](observability-api/request-detail.md) separates ingress, attempted model, selected target and actual execution.

## OpenAI native mode equality (strict)

[Text modes](../backend/internal/httpapi/runtime/operation_capability_gate.go) must match exactly, including absence. Dual-native is not a wildcard. Responses adjunct operations need Responses support. A model rejecting the requested operation returns `400 openai_operation_not_supported` before target selection; skip incompatible connections when trying alternatives.

Enforce equality even on disabled or inactive relations. Reject mismatched authoring with 422 and mode changes breaking existing relations with 409.

The read-only [startup check](../backend/internal/platform/startup/service.go) blocks startup on persisted text mismatches; it does not validate image coverage.

[Diagnostics](management-api/routing-diagnostics.md) cannot authorize translation. Distinguish a reachable but wire-incompatible terminal (`400 openai_request_translation_unsupported`) from absent or statically excluded compatible routes (503). Dynamic unavailability and model-only paths without leaves are not translation errors. Native requests, responses and streams preserve their operation; historical translation evidence remains readable.

## OpenAI image capability (independent dimension, containment)

An OpenAI row needs text or image capability, or both. Neither implies the other. A model with no text operations may show full text coverage vacuously; keep its text mode absent.

A Model Target or Terminal Target must cover every image operation the owner accepts and may support more. A narrower Model Target returns `400` with `target_openai_image_uncovered` in `routing_plan_issues`; a narrower initial Terminal Target in a composite create returns `422` with that issue, and owner-scoped Terminal Target writes return `422` with validation detail. A new Terminal Target inherits omitted image capability from its owner. A [model update](management-api/models.md#updates-and-deletion) that breaks an existing relation returns `409`. Runtime checks the specific operation, rejecting an unsupported model with `400 openai_operation_not_supported` and skipping incompatible targets.

## Streaming

Use native body flags for OpenAI generation and Anthropic Messages. Gemini selects streaming by path alone. Count operations and Responses Compact do not stream. See [stream hooks](../backend/internal/httpapi/runtime/operation_stream_hooks.go) for each terminal signal.

## Token Usage Extraction

Use the [normalization rules](../backend/internal/httpapi/runtime/provider_usage_rules.go), not repeated sums of nested provider fields. For generation, keep base input/output, cache reads, cache creation and reasoning disjoint. Subtract included cache and reasoning details from OpenAI text parent counts. Anthropic reports separate components. Preserve a supplied total; derive it from components only when permitted. Aggregate cached tokens are not a sixth stored component.

[Token counts](../backend/internal/httpapi/runtime/response_token_count.go) use top-level evidence rather than generation usage. Keep output absent and price the observed input and cache only. Gemini's top-level count is used as input and total; retain separately reported cache evidence.

Image input details do not create separately priced components. Use a weighted input rate for the combined text and image input. Without usage, report missing usage rather than free generation.

For [Gemini generation](../backend/internal/gateway/provider/gemini/adapter.go), subtract cache reads from prompt input. Candidate output and thoughts are parallel, not nested. Reject negative components and totals below their sum as normalization failures, not ordinary absence.

[Gemini streamGenerateContent](../backend/internal/gateway/provider/gemini/stream.go) returns SSE events with `alt=sse` or a JSON array, forwarded without rewriting the response bytes. For an array, use the last element carrying top-level `usageMetadata`: it is a cumulative snapshot, not an amount to add to earlier chunks. A null or non-object snapshot invalidates earlier counts. Interrupted or malformed arrays and explicit provider errors supply no final usage. Reported counts and their derived total must be integers from 0 to 2,147,483,647; an invalid final snapshot leaves tokens and cost null without preventing telemetry from being stored.

Unavailable token fields remain null. Distinguish `MISSING_TOKEN_USAGE` on a completed stream from `STREAM_USAGE_UNAVAILABLE` when an interrupted or unterminated stream prevents the required measurement.

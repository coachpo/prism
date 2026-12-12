# Model and Terminal Target Configuration

Use the [glossary](glossary.md) for identity and the [management API](management-api.md) for wire contracts.

## Entry and route

Choose a native family and [model](management-api/models.md). Enablement requires an enabled target. Direct entry is separate: an enabled non-entry can serve a parent, but cannot be addressed directly or offered by model discovery, export, setup roots or self-tests.

Keep one mixed sequence of same-family Model Targets and private Terminal Targets. Reject cycles and self-reference. Apply [native capability gates](runtime-api.md): OpenAI text modes must match exactly, including absence, while image operations require containment.

Preserve the destination's text mode on prefill. Hide text controls for image-only owners; even a name-only edit must leave that dimension absent.

Distinguish the client's model name from the [upstream identity](management-api/targets.md). Default the latter only at creation. Show the stored identity on edit and copy; renaming an entry does not retarget providers. Report missing historical identity as unavailable in Requests and export rather than inferring it.

## Service and target settings

Share an [endpoint](management-api/endpoints.md) across models in one profile, not their target settings. Check all direct references before deletion. Assign [pricing](management-api/pricing-templates.md), admission limits and an optional [routing schedule](load-balancing.md#routing-schedule-per-terminal-target) at the Terminal Target.

Target headers may override ordinary client headers, not controlled authentication, provider version or the [header blocklist](management-api/header-blocklist.md).

Keep exact service parameter names and typed values in 服务附加设置. Correct incomplete inputs before saving. [Request overlays](runtime-routing.md#custom-request-parameter-overlay) apply after native rewriting on forwarded operations, including images, not the local model list. Check [protected fields and limits](../backend/internal/domain/terminaltarget/custom_request_parameters.go).

Only use non-secret parameters: management returns their plaintext and body capture can store them. Successful validation does not establish that an upstream recognizes a vendor or honors a setting.

[Scope](api-reference.md#profile-context-semantics) is fixed for model configuration. Global settings follow their own contract and historical profile attribution remains immutable.

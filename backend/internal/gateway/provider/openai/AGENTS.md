# OpenAI Adapter

- Keep Chat and Responses native without sibling conversion, attempt reordering or fallback.
- Require Responses support for counting and compaction independently of [image capability](../../../../../docs/runtime-api.md#openai-image-capability-independent-dimension-containment).
- Bind image models from JSON rather than introducing a separate adapter media type.
- Default `include_usage` only on streamed Chat when undeclared; preserve every declared value including false.
- Leave terminal usage orchestration with runtime hooks and check `operation_response_hooks_test.go` and `operation_hook_residency_test.go` there.

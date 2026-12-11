# Get Request Log Detail

[Back to observability api](../observability-api.md)

```
GET /api/stats/requests/{request_id}
```

Response `200` (v2 exact detail; old un-scoped `status_code`/`response_time_ms` and `priced_flag`/`billable_flag` are not part of this contract):

```json
{
  "summary": {
    "request_log_id": "1327",
    "created_at": "2025-01-15T10:30:00Z",
    "model_id": "gpt-4o",
    "model_label": "GPT-4o",
    "resolved_target_model_id": "gpt-4o",
    "resolved_target_model_label": "GPT-4o",
    "upstream_model_id": "provider/model-a",
    "api_family": "openai",
    "row_kind": "upstream",
    "upstream_status_code": 429,
    "gateway_status_code": null,
    "legacy_status_code": null,
    "attempt_duration_ms": 842,
    "legacy_duration_ms": null,
    "ttft_ms": null,
    "completion_duration_ms": null,
    "is_stream": false,
    "stream_outcome": "not_streaming",
    "stream_error_kind": null,
    "attempt_number": 1,
    "attempt_trigger": "initial",
    "attempt_result": "http_error",
    "is_winner": true
  },
  "request": {
    "operation_name": "openai.chat_completions",
    "upstream_operation_name": "openai.chat_completions",
    "operation_translation_mode": "none",
    "request_path": "/v1/chat/completions",
    "upstream_request_path": "/v1/chat/completions",
    "ingress_request_id": "ingress_req_42",
    "provider_correlation_id": "req_upstream_abc123",
    "proxy_api_key_id": null,
    "proxy_api_key_name_snapshot": null,
    "caller_user_agent": "codex/1.0",
    "upstream_user_agent": "OpenAI/Python 1.0",
    "caller_client_display": "Codex",
    "upstream_client_display": "OpenAI SDK",
    "user_agent_overridden": false,
    "request_generation_params": {"temperature": 0.7},
    "request_generation_params_status": "captured",
    "metadata_redacted_fields": ["authorization"],
    "metadata_truncated_fields": [],
    "url_scrub_provenance": "runtime_scrubbed"
  },
  "routing": {
    "profile_id": 1,
    "endpoint_label": "Primary OpenAI",
    "endpoint_id": 12,
    "terminal_target_id": 1,
    "selected_terminal_target_id": 1,
    "endpoint_base_url": "https://api.openai.com",
    "endpoint_description": "Primary OpenAI",
    "audit_enabled_at_request": false,
    "audit_capture_bodies_at_request": false
  },
  "usage": {
    "input_tokens": 15,
    "output_tokens": null,
    "total_tokens": null,
    "success_flag": false,
    "cache_read_input_tokens": 0,
    "cache_creation_input_tokens": 0,
    "reasoning_tokens": 0
  },
  "failure": {
    "category": "upstream_http",
    "source": "upstream",
    "stage": "upstream_response",
    "code": "rate_limit_exceeded",
    "detail": "{\"error\":{\"message\":\"Rate limit reached...\"}}",
    "detail_redacted": false,
    "detail_truncated": false,
    "detail_source": "error_detail",
    "evidence_state": "authoritative",
    "upstream_request_started": true,
    "response_headers_received": true,
    "first_body_or_stream_event_seen": true,
    "stream_outcome": "not_streaming",
    "stream_error_kind": null,
    "stream_error_detail": null
  },
  "terminal_target": {
    "kind": "terminal_target",
    "terminal_target_id": "23",
    "owner_model_config_id": "42",
    "name": "OpenCode Go / GPT-5.6",
    "name_source": "current",
    "deleted": false,
    "configured": true
  },
  "endpoint": {
    "kind": "endpoint",
    "id": "7",
    "name": "OpenCode Go",
    "name_source": "current",
    "deleted": false,
    "configured": true
  },
  "routing_provenance": {
    "initial_terminal_target": {"kind": "terminal_target", "terminal_target_id": "19", "owner_model_config_id": "42", "name": "Initial Target #19", "name_source": "snapshot", "deleted": null, "configured": null},
    "differs_from_actual": true
  },
  "pricing": {
    "pricing_status": "ineligible",
    "unpriced_reason": null,
    "pricing_resolution_kind": null,
    "missing_price_components": null,
    "pricing_evidence_trust": "trusted",
    "total_cost_user_currency_micros": null,
    "total_cost_original_micros": null,
    "currency_code_original": "USD",
    "fx_rate_used": "1",
    "fx_rate_source": "DEFAULT_1_TO_1",
    "report_currency_code": "USD",
    "report_currency_symbol": "$",
    "reporting_currency_epoch": 3,
    "currency_attribution": "identified",
    "cost_segment_key": "e.3",
    "pricing_template_id_used": 41,
    "pricing_template_name_snapshot": "GPT-5.6 Standard",
    "pricing_template_revision_id_used": "901",
    "pricing_config_version_used": 4,
    "pricing_version_effective_at": "2026-08-01T12:00:00Z",
    "pricing_snapshot_unit": "PER_1M",
    "pricing_snapshot_input": "33.333333",
    "pricing_snapshot_output": "17.857143",
    "pricing_snapshot_cache_read_input": "0",
    "pricing_snapshot_cache_creation_input": "0",
    "pricing_snapshot_reasoning": "0",
    "evidence_state": "authoritative"
  },
  "legacy_pricing_evidence": null,
  "current_pricing_template": {
    "template_id": 41,
    "deleted": false,
    "current_revision_id": "944",
    "current_version": 6,
    "current_effective_at": "2026-08-08T09:00:00Z",
    "matches_request_revision": false
  }
}
```

Failure projection semantics:

- `category` is one of `planning`, `admission`, `upstream_http`, `transport`, `provider_stream`, `client_disconnect`, or `unknown`, derived from typed row facts. Normal success returns `failure=null`.
- The projection picks detail from `error_detail` by default and from `stream_error_detail` only when error detail is absent (with `detail_source="stream_error_detail"` and the stream redacted/truncated flags); it never writes stream detail back into `error_detail`.
- Legacy failed rows without detail keep known source/stage values and return `detail=null, evidence_state="unavailable"`.
- `legacy_pricing_evidence` is non-null only when `pricing_evidence_trust=legacy_untrusted` (shape `{raw_total_cost_original_micros, raw_total_cost_report_micros, raw_component_cost_micros, raw_price_snapshots, original_currency_code, report_currency_code, warning_code:"historical_unverified"}`); canonical cost stays null for those rows.
- `current_pricing_template` is an optional read-only comparison; deleted/out-of-scope templates return `deleted=true` with the availability state, never a current-configuration substitute.

Request-log detail uses the same canonical disjoint token components as runtime persistence: base input, base output, cache-read input, cache-creation input, reasoning output, and provider or derived total. Pricing snapshots store the five strings from the selected card only. Detail also exposes independent template kind, selection state, card role, generic tier evidence, and peak/valley decision-time evidence. Explicit `"0"` prices are configured free pricing and produce zero component cost without marking the row unpriced. Public request-log detail exposes `terminal_target_id` as the actual attempt exit and `selected_terminal_target_id` as the planning-primary identity; it does not expose a second `routing.connection_id` alias.

The retained request-log list and ingress-chain views accept independent `pricing_card_role` and `pricing_selection_state` row filters. `cost_segment_key` is validated as `e.<positive epoch>`, `l.<AAA>`, or `l.__unknown__`, reuses the canonical classifier for filtering, and does not by itself replace the retained-row ingress source.

Request-log detail keeps ingress and upstream attribution separate. `request.operation_name` and `request.request_path` are ingress-led. `request.upstream_operation_name`, `request.operation_translation_mode`, and `request.upstream_request_path` describe the provider-facing operation selected for the attempt. Current OpenAI attempts use `operation_translation_mode = "none"` and keep ingress and upstream operation shapes equal. Historical rows retain and expose any translation mode recorded before sibling conversion was removed.

Ordinary target-graph attempts preserve the top-level requested and resolved model fields without rewriting client-visible response-body identity. Request-log detail exposes resolved model and selected Terminal Target attribution.

Response `404`: returned when the request ID is missing or out of scope for the effective profile.

Stream telemetry values are stable strings. `stream_outcome` is one of `not_streaming`, `completed`, `provider_incomplete`, `client_disconnected`, `upstream_read_error`, `upstream_ended_without_terminal`, or `unknown`. `stream_error_kind` is nullable and, when present, is one of `client_write_failed`, `request_context_canceled`, `upstream_read_failed`, or `missing_terminal_event`. `stream_error_detail` appears only on exact request-log detail responses (via the failure projection); it is sanitized diagnostic text, not provider content, headers, or secrets.

The request-log sheet consumes this grouped detail contract as overview-only data. Linked audit payload resolution is isolated to the dedicated `/observe/requests/{request_id}/audit` page, which uses `request_log_id` plus a UTC window derived from `summary.created_at`. The derived frontend window is `created_at` minus 12 hours through `created_at` plus 12 hours, serialized explicitly as canonical audit `from` and `to` query parameters.

The request-history, spending, throughput, usage-snapshot, model-metrics, connection-success-rate, and dashboard aggregate APIs in this section remain product-facing PostgreSQL-backed surfaces. Prism no longer starts metrics or tracing exporters and does not surface a backend-local `/metrics` compatibility route.

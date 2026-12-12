# List Request Logs / Ingress Chains

[Back to observability api](../observability-api.md)

```
GET /api/stats/requests?view=attempts
GET /api/stats/requests?view=ingress_chains
```

The Requests page explicitly sends `view=ingress_chains` as its default. The API's omitted-view form remains the flat attempts read used by existing direct callers.

Attempt-view query parameters:

| Parameter | Type | Default | Description |
| --- | --- | --- | --- |
| `ingress_request_id` | string | — | Exact incoming-request grouping ID shared by per-attempt rows |
| `ingress_model_id` | string | — | Filter by requested entry model ID |
| `attempt_target_model_id` | string | — | Filter by the resolved leaf model used by the attempt |
| `api_family` | repeated string | — | Attempt API-family filter; repeated and comma-separated values are equivalent |
| `row_kind` | repeated string | — | Retained row kind (`planning`, `admission`, `upstream`, `legacy_unknown`); route-attempt Observe links pin `upstream` |
| `status_family` | string | — | Filter by scoped status family (`2xx`, `4xx`, or `5xx`) |
| `status_code` | integer | — | Exact scoped status-code filter |
| `error_text` | string | — | Case-insensitive substring match against `error_detail`/`error_code`/`stream_error_detail`/`stream_error_kind` |
| `pricing_status` | string | — | Four-state pricing filter: `priced`, `unpriced`, `ineligible`, `unknown` (the old `priced` boolean alias is rejected with `422 unknown_query_key`) |
| `unpriced_reason` | string | — | Exact unpriced reason filter: `PRICING_DISABLED`, `MISSING_TOKEN_USAGE`, `STREAM_USAGE_UNAVAILABLE`, or `MISSING_PRICE_DATA` (only valid with `pricing_status=unpriced`) |
| `time_range` | string | `24h` | Server-resolved owner window: `1h`, `6h`, `24h`, `7d`, `30d`, `all`, or `custom`; `all` uses actual owner earliest coverage |
| `from_time` / `to_time` | datetime | — | ISO 8601 half-open time range `[from_time,to_time)` |
| `endpoint_id` | integer | — | Filter by endpoint ID |
| `terminal_target_id` | integer | — | Filter by actual Terminal Target ID |
| `client_rule_id` | integer | — | Filter by caller client, matched against `caller_user_agent` only through enabled User-Agent Client Rules |
| `limit` | integer | 50 | Result limit; must be positive |
| `offset` | integer | 0 | Pagination offset (attempt view) |
| `sort_by` | string | `created_at` | One of `created_at`, `display_status`, `ttft_ms`, `total_tokens`, or `total_cost_user_currency_micros` (attempt view); other values return `422 sort_unsupported` |
| `sort_order` | string | `desc` | `asc` or `desc`; any other value is rejected with `422 sort_unsupported` |

Chain-view query parameters (`view=ingress_chains`):

| Parameter | Type | Default | Description |
| --- | --- | --- | --- |
| `chain_limit` | integer | 20 | Ingress count per outer page (max 50) |
| `chain_row_limit` | integer | 50 | Retained-row inner page per ingress (max 200) |
| `chain_cursor` | string | — | Signed opaque outer cursor binding the frozen window and complete cohort; never splits an ingress across pages |
| `row_cursor` | string | — | Signed opaque inner cursor binding one exact ingress, frozen window, filters and row page size |
| `anchor_request_log_id` | string | — | Exact BIGINT row anchor within one exact ingress selector; returned as a separate `anchor_item` in the same batch |
| `time_range` | string | `24h` | Same server-resolved owner window as attempts; `custom` requires `from_time` and `to_time` |
| `sort_by` | string | `created_at` | `created_at`, `elapsed_ms`, or `total_cost_user_currency_micros` |
| `sort_order` | string | `desc` | Metric direction within a comparable group; missing values remain last in either direction |
| Cohort filters | — | — | Tokenless `confirmed_failover`/`ingress_final_result`; finalized pricing/cost-segment/model selectors; retained-row target/status/client filters |

Ranked chains use the same retained cohort as totals and chain CSV. `elapsed_ms` is the floored nonnegative millisecond difference between the retained finalized event's ingress start and completion, never the sum of attempt durations. Cost is the latest retained finalized event's known `priced`/`trusted` report-currency cost, once per ingress. Comparable cost groups are the canonical `cost_segment_key` plus currency code; group ordering is an identity order, not a comparison of amounts across currencies or epochs. Each chain carries `ranking: {metric,value,group,state}`, where missing-finalized, missing-elapsed, untrusted-cost and unknown-currency states remain explicit.

The envelope's `ranking` contains `metric`, `rankable_ingress_count`, `unrankable_ingress_count` and `unrankable_reasons` (`missing_finalized`, `missing_elapsed`, `untrusted_cost`, `unknown_currency`) for the **entire filtered cohort**, including on an empty outer page. It is not a count of rows currently rendered. Cursor identity includes the metric, nullable value, comparable group and deterministic time/ingress tie-breakers alongside the existing window/filter/retention identity. Chain CSV selects that same cohort and follows its group/metric order before retained-row order, without adding synthetic parent costs or making per-attempt charges additive.

The `/observe/requests` route uses these signed chain cursors and derives its default 24-hour window in the page state. The request attempts, ingress-chain list, and CSV export send the selected `time_range` to the server; the server resolves it against the Requests actual-coverage owner rather than trusting a browser-generated timestamp. CSV export is server-side over the selected bounded result set at `GET /api/stats/requests/export`; responses include the digest, exact content length and coverage callout rather than treating an incomplete retained window as true-empty.

Attempt-view response `200`:

```json
{
  "filter_options": {
    "endpoints": [{ "endpoint_id": 12, "endpoint_label": "Primary OpenAI" }],
    "ingress_models": [{ "ingress_model_id": "gpt-4o", "model_label": "GPT-4o" }],
    "clients": [{ "client_rule_id": 7, "client_label": "Codex" }],
    "attempt_target_models": [{ "attempt_target_model_id": "gpt-4o", "model_label": "GPT-4o" }]
  },
  "coverage": {
    "requested_from_time": "...",
    "requested_to_time": "...",
    "effective_from_time": "...",
    "effective_to_time": "...",
    "retention_from_time": "...",
    "complete": true,
    "gaps": [],
    "state": "known|legacy_unknown",
    "source_revision": "request_logs-v1:..."
  },
  "items": [
    {
      "request_log_id": "1327",
      "row_kind": "upstream",
      "ingress_request_id": "018f...",
      "attempt_number": 1,
      "attempt_trigger": "initial",
      "attempt_result": "http_error",
      "is_winner": true,
      "attempt_duration_ms": 842,
      "legacy_duration_ms": null,
      "upstream_status_code": 429,
      "gateway_status_code": null,
      "legacy_status_code": null,
      "error_source": "upstream",
      "error_code": "rate_limit_exceeded",
      "failure_stage": "upstream_response",
      "failure_detail_preview": "{\"error\":{\"message\":\"Rate limit...",
      "failure_detail_source": "error_detail",
      "failure_detail_preview_truncated": true,
      "failure_detail_redacted": false,
      "stream_outcome": "not_streaming",
      "stream_error_kind": null,
      "ingress_model_id": "gpt-4o",
      "model_label": "GPT-4o",
      "attempt_target_model_id": "gpt-4o",
      "attempt_target_model_label": "GPT-4o",
      "upstream_model_id": "provider/model-a",
      "api_family": "openai",
      "endpoint_id": 12,
      "endpoint_label": "Primary OpenAI",
      "terminal_target_id": 1,
      "terminal_target_label": "Primary OpenAI Connection",
      "terminal_target_configured": true,
      "ttft_ms": 320,
      "completion_duration_ms": null,
      "is_stream": false,
      "output_tokens": null,
      "total_tokens": null,
      "total_cost_user_currency_micros": null,
      "pricing_status": "ineligible",
      "pricing_evidence_trust": "trusted",
      "unpriced_reason": null,
      "reasoning_effort": "low",
      "report_currency_symbol": "$",
      "caller_client_display": "Codex",
      "upstream_client_display": "OpenAI SDK",
      "user_agent_overridden": false,
      "created_at": "2025-01-15T10:30:00Z"
    }
  ],
  "total": 150,
  "limit": 50,
  "offset": 0
}
```

`terminal_target_label` is resolved from the current connection catalog: `null` means the connection row no longer exists; a label with `terminal_target_configured=false` means the connection exists but is inactive; a catalog read failure always returns `5xx` and never downgrades to `configured=false`. `total` is capped at 10000 with `total_is_exact=false` above the cap (`has_more` is then also true), so the UI can render "10,000+".

Chain-view response `200`:

```json
{
  "query_context": null,
  "source_ingress_total": 3,
  "retained_ingress_total": 3,
  "retained_upstream_attempt_total": 4,
  "retained_request_log_row_total": 4,
  "legacy_unknown_row_total": 0,
  "page_ingress_count": 2,
  "items": [
    {
      "ingress_request_id": "018f...",
      "started_at": "2026-08-08T19:13:00Z",
      "completed_at": "2026-08-08T19:13:12Z",
      "elapsed_ms": 12400,
      "elapsed_evidence_state": "authoritative",
      "finalized_evidence_state": "authoritative",
      "finalized_summary": {
        "request_log_id": "1329",
        "final_status_code": 200,
        "final_result": "completed",
        "final_error_code": null,
        "requested_model": {"id": "agent", "label": "Agent"},
        "resolved_model": {"id": "gpt-5.6", "label": "GPT-5.6"},
        "final_upstream_model_id": "provider/gpt-5.6-2026-08",
        "terminal_target": {"id": 23, "label": "OpenCode Go / GPT-5.6", "configured": true, "owner_model_id": "gpt-5.6"},
        "endpoint": {"id": 7, "label": "OpenCode Go"},
        "ttft_ms": 320,
        "output_rate_tps": 48.2,
        "total_tokens": 1840,
        "total_cost_user_currency_micros": "23100",
        "report_currency_code": "USD",
        "report_currency_symbol": "$",
        "reporting_currency_epoch": 3,
        "currency_attribution": "identified",
        "cost_segment_key": "e.3",
        "final_pricing_status": "priced",
        "final_unpriced_reason": null,
        "final_pricing_resolution_kind": null,
        "missing_price_components": null,
        "final_pricing_evidence_trust": "trusted",
        "pricing_template_id_used": 41,
        "pricing_template_name_snapshot": "GPT-5.6 Standard",
        "pricing_template_revision_id_used": "901",
        "pricing_config_version_used": 4,
        "pricing_version_effective_at": "2026-08-01T12:00:00Z",
        "pricing_snapshot_unit": "PER_1M",
        "pricing_snapshot_input": "2.5",
        "pricing_snapshot_output": "10",
        "pricing_snapshot_cache_read_input": null,
        "pricing_snapshot_cache_creation_input": "0",
        "pricing_snapshot_reasoning": "3",
        "attempt_count": 3,
        "final_attempt_number": 3,
        "final_attempt_trigger": "initial",
        "final_target_entry_trigger": "initial"
      },
      "expected_attempt_count": 3,
      "expected_request_log_row_count": 3,
      "retained_upstream_attempt_count": 3,
      "retained_request_log_row_count": 3,
      "legacy_unknown_row_count": 0,
      "chain_complete": true,
      "same_target_retry_occurred": false,
      "hedge_occurred": false,
      "failover_occurred": true,
      "routing_evidence_complete": true,
      "retained_rows_loaded_count": 3,
      "retained_rows_page_complete": true,
      "next_row_cursor": null,
      "retained_rows": [
        {
          "request_log_id": "1327",
          "row_kind": "upstream",
          "attempt_number": 1,
          "attempt_trigger": "initial",
          "attempt_result": "http_error",
          "is_winner": false,
          "upstream_model_id": "provider/gpt-5.6-a",
          "upstream_status_code": 429,
          "gateway_status_code": null,
          "legacy_status_code": null,
          "attempt_duration_ms": 842,
          "pricing_status": "ineligible",
          "pricing_evidence_trust": "trusted",
          "created_at": "2026-08-08T19:13:00Z",
          "is_current": false
        }
      ]
    }
  ],
  "has_more_chains": true,
  "next_chain_cursor": "signed-chain-cursor-2"
}
```

Chain semantics:

- Outer page never splits an ingress identity; `retained_rows` are ordered `created_at ASC, id ASC` and the immutable `attempt_number` carries upstream launch order.
- `started_at`/`completed_at`/`elapsed_ms` come only from finalized usage evidence (`ingress_started_at`/`ingress_completed_at`); without finalized evidence all three are null with `elapsed_evidence_state=unavailable`.
- `retained_upstream_attempt_count` counts `row_kind=upstream` only; `retained_request_log_row_count` counts all retained row kinds; legacy rows are counted separately in `legacy_unknown_row_count`.
- `chain_complete` expresses retention/evidence reconciliation (expected vs retained), not the current API row page.
- Whole-chain counts, retained-row pages, and full-cohort totals read retained rows inside the requested window widened by one day on each side. A chain whose retained rows straddle that boundary contributes only the rows inside it. The bound exists because `request_logs` and `usage_request_events` are range-partitioned on `created_at` and only prune when the window constrains the scanned relation directly; one day is far beyond the span of a single client request and its retries.
- The outer page walks `usage_request_events` in `(profile_id, created_at)` order and merges the chains that have retained rows but no usage event, resolved over the same page span. Both sources carry the same `(created_at, ingress_request_id)` key, so an ingress is never split across pages and never appears twice.
- Items are keyed by the finalized event; the full-cohort totals and the CSV export are keyed by retained rows. The two agree on every chain that finalized inside the window. A chain still in flight at the window's upper edge — rows retained before `to_time`, finalization landing after it — is counted by the totals and exported, and appears as an item on the window that contains its finalization. This is the same incompleteness the coverage projection already reports for the live edge, not a cohort-selector difference.
- Keep the same filters, sort, page size and time selection when continuing. The cursor freezes the effective bounds of a rolling window. To continue an item's retained rows, omit `chain_cursor`, provide that item's exact `ingress_request_id` and `row_cursor`, and keep the original `chain_row_limit`.
- Malformed cursors return `400 chain_cursor_invalid` or `row_cursor_invalid`; mismatched scope returns `422 chain_cursor_scope_mismatch` or `row_cursor_scope_mismatch`. A retired outer ordering returns `410 chain_cursor_version_retired`; retention changes can return `410 request_snapshot_revoked` or `request_snapshot_stale`. Discard the stale page position and restart from the first page with the same filters.
- `finalized_summary` fields come only from the finalized `usage_request_events` row; attempt rows never carry `final_*` facts.
- Each attempt/list/chain/exact-detail row exposes its stored `upstream_model_id`. `finalized_summary.final_upstream_model_id` comes only from the winner usage event. A missing historical or diagnostic value stays `null`; the server and UI never substitute a current Terminal Target value or a logical model ID.
- `finalized_summary.currency_attribution` comes from persisted usage-event provenance; `cost_segment_key` remains independently canonicalized as epoch first, then legacy code, then unknown.
- `attempt_budget_exhausted` etc. gateway terminal codes appear in `final_error_code`.
- All Requests list/detail/chain/export responses send `Cache-Control: private, no-store` and preserve auth/profile-sensitive `Vary`.

The attempts route is the slim browse contract and keeps one retained row per attempt, while the chain envelope keeps one selected ingress with its complete retained-row counts/pages. Both envelopes require `filter_options.endpoints`, `filter_options.ingress_models`, `filter_options.clients`, and `filter_options.attempt_target_models`; empty option sets are `[]`. Rows include requested and attempt-target labels, `stream_outcome`, `stream_error_kind`, and a failure preview. `client_rule_id` matches caller User-Agent only and never matches `upstream_user_agent`. Requested, attempt-target, and signed final-owner identities remain distinct, and BIGINT row IDs are positive decimal strings rather than JavaScript numbers. The attempts UI offers page sizes 100, 300, and 500, with 100 as its default; this retained-history route is an investigation surface, not a dashboard aggregate.

Ordinary Requests triage (`ingress_final_result`, `confirmed_failover`) needs no query token. Observe analysis links use `view=attempts`, an opaque signed `query_context`, and explicit repeated/comma-equivalent selectors. Same-key values are OR, different keys are AND, and `__null__` matches a normalized unattributed value without forcing finalized usage evidence for attempt-only selectors. A server-generated bounded `final_exclude=<facet>,<visible>...` expresses the exact complement behind ingress/final Errors Other; its facet is closed, values are parameterized, and it is rejected without the signed context. Exact `ingress_request_id` without an explicit window resolves against owner-retained `all` bounds for attempts, chains and CSV. Every cohort mutation clears cursors; signed outer and row cursors also bind the normalized cohort/window, profile, ordering, page size and retention generation.

Exact single-request investigation now lives on `GET /api/stats/requests/{request_id}` (v2 detail) instead of the paginated list-query surface.

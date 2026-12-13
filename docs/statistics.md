# Request Statistics and Dashboard Reads

## Request Statistics

[Retention](log-retention.md) and [runtime handoff](priority-enforcement.md#runtime-handoffs) determine which facts can survive. Materialized history is not a ledger of every ingress. Query the [observability API](observability-api.md) for the applicable coverage.

A request ID identifies a stored row. An ingress ID groups [retained chains](observability-api/request-logs.md) including retries and failovers. Planning and admission diagnostics are not upstream launches. Keep actual execution distinct from a selected route. Read [status and duration](observability-api/request-detail.md) by row kind: upstream completion timing takes precedence over attempt timing. A header sample does not prove a stream completed.

Use the server's [cost segments](../backend/internal/domain/stats/cost_segments.go), separating reporting epochs from legacy currency groups. Only priced, trusted evidence contributes to amounts, and only within one epoch segment (`e.N`) or one legacy currency-code segment (`l.AAA`). A trusted zero is a sample, not missing evidence. The `l.__unknown__` segment and its selected-card roles keep counts but have null amounts. Individual requests and finalized chains retain their own costs.

## Dashboard And Analytics REST Polling

[Observe](../frontend/docs/dashboard.md#dashboard-and-statistics) uses [independent fragments](observability-api.md#observe), not the separate dashboard aggregate's revision or activity watermark. Now is rolling, Window KPIs and Activity are ingress-based, and Trend and Errors use the selected scope. The completion rate is finalized completions divided by requests, unavailable without a denominator; HTTP success alone does not establish completion.

Use the shared [outcome and pricing classifications](../backend/internal/domain/stats/classifier.go). Keep each fragment's bounds, scope, coverage, samples and missing counts, including on export. Return empty collections, not null lists; keep absent measurements null. Top-N and Other retain the full denominator. Report truncation only when a remainder exists.

## Token usage and cost

Apply [native usage normalization](runtime-api.md#token-usage-extraction). Keep missing components null unless the operation establishes zero. One reported component is not proof of the rest.

Use [persisted delivery evidence](../backend/internal/httpapi/runtime/stream_output_evidence.go) for output rate, not total duration or a browser estimate. Only completed progressive output with sufficient visible text or tool-output events and span qualifies. Buffered bursts, non-streaming and image responses, failures and missing historical evidence do not supply a rate. Average measured rates with equal weight per request and keep the sample count alongside it.

Apply one [price card](management-api/pricing-templates.md) from the selected Terminal Target. For tiered generation use the upper card only strictly above the disjoint input threshold. [Count operations](../backend/internal/httpapi/runtime/runtime_pricing_card.go) use the base tier without generation output. For peak/valley use the frozen planning instant and pricing timezone; unresolved evidence is not an off-peak selection.

Use the same input/output readiness basis across template, setup and currency checks. Check specialty prices separately. Invalid card, schedule or digest evidence cannot establish zero cost. Review edit impact and use historical revision prices and windows.

Cache-read share is cache reads divided by base input plus cache reads and creation. Use the same [eligible cohort](../backend/internal/domain/stats/observe_usage_summary.go) for all components: input, cache reads and operation must be known, while missing cache creation contributes zero. Exclude Anthropic and Gemini counts and OpenAI images. Distinguish genuine zero from no denominator, no comparable rows, empty windows, partial coverage and failed reads.

Non-2xx is ineligible. Preserve unpriced reasons and separate unknown or untrusted legacy evidence from trusted cost. Keep historical currency, symbol, FX provenance, template and component evidence instead of repricing from current settings. Legacy raw values belong only in exact detail.

## Retention Coverage And Analysis Windows

Keep analysis presets available independently of retention length. Flag effective bounds, published floors and missing intervals with a link to instance retention settings. Read event coverage separately. Deleted history is neither zero traffic nor restorable by extending policy.

Pricing coverage describes cost trust, not retained time. Preserve both axes.

## Three-Scope Observability

Select one [metric scope](../backend/internal/domain/stats/scope.go):

- Ingress counts a finalized request once by requested model. Latency is TTFT.
- Final execution groups the same fact by resolved leaf and actual winning target. Join latency to the matching final attempt. Expired log evidence reduces samples, not finalized requests.
- Route attempt counts each real upstream launch against its attempted target and uses attempt duration. It makes no cost claim.

Ingress and final-execution sample counts describe served-final evidence from different perspectives. The [usage summary](observability-api/usage-summary.md) reports amounts only within ingress cost segments.

A missing metric selects the scope default. Normalize unknown or incompatible browser links before the first series read. Explicit unknown or incompatible API inputs fail with `422 metric_invalid`, not an implicit alias. Keep signed drilldowns bound to the returned cohort. Activity links to one ingress without forwarding the current time preset or context so lookup uses all retained evidence.

Treat non-positive retained identifiers as unattributed. Do not repair history from current model or endpoint settings.

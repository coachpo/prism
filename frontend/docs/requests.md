# Requests Workflow Contract

> **读取时机**：更改请求浏览、审计查看、比较或相关深链接之前。
>
> **适用路径**：`frontend/src/pages/request-logs/**`、`frontend/src/pages/RequestLogsPage.tsx`、`frontend/src/features/observe/*RequestSearch.ts`

This specification covers retained ingress and attempt investigation. Use the [Observability API](../../docs/observability-api.md) for wire fields and the [design system](design.md) for UI patterns.

`/observe/requests` opens retained ingress chains for the Default profile. Keep the chain envelope, slim attempt rows and exact detail separate. Use `ingress_request_id` to investigate the attempts for one incoming request, `request_id` for one exact row and `selected_request_id` for a selection within a list. A request row ID is a positive decimal int64 string, never a JavaScript number. Saved content belongs on the dedicated audit page or in an explicit comparison.

## URL State Contract

Use [page state](../src/pages/request-logs/useRequestLogPageState.ts) to replace, not append, history entries on filter changes. [URL normalization](../src/pages/request-logs/queryParams.ts) and the [wire projection](../src/pages/request-logs/requestLogQuery.ts) own supported parameters, view-specific sorting and defaults.

Omit defaults, obsolete `detail_tab` and ambiguous model aliases. Normalize endpoint, status-family and attempt-offset aliases without changing the cohort. Use an offset for attempts, an opaque signed cursor for whole ingress chains. A new cohort must clear page anchors, not reuse them with another window, sort, page size, profile or retention generation. For an exact ingress, only an omitted time selection searches all retained history. Preserve explicit `time_range=24h` across reload, list and CSV. Signed analysis supplies its own bounds; custom bounds take precedence over a preset.

When a [chain or retained-row cursor is rejected](../../docs/observability-api/request-logs.md#chain-pagination), notify the operator, clear pagination history and reload the first page with the same filters and order. Other read failures retain their normal retry surface.

## Data And API Requirements

Keep the server's cohort intact: `ingress_model_id` names the requested model, `attempt_target_model_id` a retained attempt and signed `final_target_model_id` the finalized owner. Translate the route's endpoint, status and attempt cursor to their wire forms; client and server errors mean 4xx and 5xx respectively. Use `pricing_status`, never the boolean `priced`; send `unpriced_reason` only for unpriced rows.

Reject stale fetches. Download the [full server CSV](../../docs/observability-api/request-export.md), never the visible page or a partial file.

Use the current chain or attempt response for filter options, including empty sets; do not make a hidden attempt request. Offer only enabled client labels and IDs. A client rule matches the caller's User-Agent, not the upstream client's.

Ordinary triage needs no token. Failure means the finalized ingress failed, confirmed failover requires a retained failover trigger, and unpriced excludes ineligible and unknown. Clear only the shortcut's conditions, preserving More Filters, including price-card role and selection state. A contradictory filter is a validation error, not a successful empty read.

In exact mode fetch only the target. Provide an exit in the focus banner and a return action even if the request no longer exists.

### Table Workflow

Virtualize large results without hiding focus or pagination. Keep headers sticky and let the body fill the remaining viewport as the only scroll container.

Show non-priced states beside the amount in chains and Activity, without a separate pricing column. Never coalesce statuses across row kinds: upstream, planning/admission and legacy rows use upstream, gateway and legacy evidence respectively.

Use the view-specific [page sizes](../src/pages/request-logs/queryParams.ts) and [column registry](../src/pages/request-logs/columns.tsx). Preserve distinct caller and upstream client, requested and resolved model, service and API-family attribution. Keep previous/next actions available.

Resolve the selected window on the server. Show retention or actual coverage gaps; `legacy_unknown` cannot establish a true empty state. A page count does not establish coverage.

Rank the same filtered ingress cohort across pages, detail and export. Put missing durations or costs last and show full-cohort ranked/unranked counts and reasons. Compare costs only within the same historical currency and epoch; count the trusted winner once. Missing evidence is not zero. On narrow screens retain result, model, measured duration and known cost, with access to full chains, attempts, audit and the desktop table. Collapsing filters must not change them.

### Detail Sheet Workflow

Explain requested versus actual model, service, attempt sequence and result without internal correlation IDs. Always link a loaded request to its content page; do not load audit data in the sheet.

Failed rows lead with what is known from the scoped status and stream outcome, what remains uncertain, and an actionable next step. The shared recovery section links to the relevant model and service when those identities can be resolved; missing historical references fall back to an exact model-name search. Raw error text, failure codes, internal paths, and implementation-stage fields do not appear in the sheet or request-content page.

Summarize latency, tokens, cost and timestamp above request, routing, usage and cost groups. Show known cost with currency and components. Explain historical or untrusted amounts without promoting diagnostics to cost, showing raw pricing enums or exposing internal paths, operation names, translation mode or provider details.

### Dedicated Audit Resolution

At `/observe/requests/:requestId/audit`, resolve request detail first. A missing request or invalid timestamp prevents linked audit reads even if orphaned audit records survive.

- Use request-time capture settings, not body presence. Disabled means no audit call; metadata-only differs from missing or incomplete body capture.
- Query ±12 hours UTC around request creation, 20 records per page, independently of the sheet and list. Select the first record by default; an unknown `audit_id` on that page is a missing selection, not permission to load another detail.
- Keep the audit cursor in the URL. Next follows the returned cursor; Previous clears it to return to the first page.

### Payload Views And Copy

Use the [audit detail contract](../../docs/observability-api/audit-detail.md) for capture provenance and byte evidence. Raw downloads are API-only.

Show readable messages with roles and tool-activity notices. Never display or copy tool arguments/results, headers, raw JSON or SSE. Preserve incomplete streams, missing bodies, unsupported or binary data and truncation as distinct states, with byte limits, time bounds and retention gaps. Copy only readable text and role labels; disable copy without text and use the local fallback on clipboard failure.

### Request Comparison

Allow two retained records across pages, resolving metadata independently. Read a selected audit detail only on explicit action; it contains both directions. Compare readable text for the chosen direction, preserving source, completeness and byte evidence. Exclude images, attachments, tool parameters and raw envelopes. Disclose the [positional display limits](../src/pages/request-logs/requestComparison.ts). Never reconstruct missing content, replay captured requests or execute tools.

Preserve [private, non-cacheable reads](../../docs/observability-api.md) and [saved-view transfer boundaries](dashboard.md#portable-personal-preferences).

## Cross-Route Integrations

- Dashboard links must retain exact or grouped request identity. Validate `return_to` as a local Requests destination restoring filters, paging and selection.
- Link [Routing Health events](../src/features/observe/eventRequestSearch.ts) using the supplied ±15-minute window and connection identities. The event's model owns the attempted connection, not necessarily the entry or winner. Report retention cropping, not a unique causal relationship. Choosing a preset replaces both custom bounds but retains object filters.
- [Observe Errors](../../docs/observability-api/usage-errors.md) opens a fixed analysis window. A nonzero Other row links directly to Attempts only with its current server-supplied filter conjunction and signed context. Keep that cohort for CSV; exiting analysis clears its filters and pagination before returning to ordinary browsing.
- Use the pricing action matrix for model and template links. Missing usage alone does not justify a pricing action.

See [Requests acceptance](requests-e2e.md) for scenario selection and evidence.

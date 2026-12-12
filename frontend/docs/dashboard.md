# Dashboard Contract

> **读取时机**：更改控制台路由、登录、管理表单或刷新归属之前。
>
> **适用路径**：`frontend/src/app/**`、`frontend/src/context/auth/**`、`frontend/src/pages/**`

Use the [route tree](../src/app/router/appRouter.tsx) and [URL normalization](../src/app/router/rewriteRoutes.ts) for paths and query keys, the [management client](../src/lib/api.ts) for calls, [design](design.md) for shared presentation and [Requests](requests.md) for investigation.

## Dashboard URLs

Preserve existing links: legacy model routes open the corresponding model list or detail under `/route`. Observe overview and analytics links open Trend; events open Routing Health.

The [scope matcher](../src/lib/api/profileScope.ts) separates global requests without a profile header from Default-profile calls pinned to `X-Profile-Id: 1`. The backend ignores the header value; it cannot switch [runtime traffic](../../docs/runtime-api.md).

## Sign In And Session Bootstrap

Make one landing decision. Send enabled anonymous sessions directly to login without business reads or an expiry warning; authenticated and confirmed open-access sessions go to Observe. Block stale protected UI during bootstrap, recovery, logout, expiry or an unresolved transition. Show open access in the shell and on the login route with console and settings actions. Issued proxy keys do not mean access is protected in this mode.

[Bootstrap](../src/context/AuthContext.tsx) reads public status before checking an enabled session. Only the session check may interpret a 401 as anonymous. A failed status read is neither disabled access nor an empty business page. Identify the failed source and allow bounded recovery.

Keep the operator's selected session length. For invalid credentials flag both fields with a general localized error, retain the username and clear and focus the password. Use the server's retry time for a locked countdown, with a specific fallback if unavailable. Distinguish temporary failures from credential errors. Return to the [validated local path](../src/app/router/authGates.ts), including query and hash, or fall back to `/observe`.

- Share a single protected-management refresh, replaying each request at most once for the same subject. A refresh or replay 401, or a valid enabled-but-anonymous refresh, expires the session once across tabs. Forbidden, rate limited, unavailable or malformed refreshes are not logout. Require a strict disabled-and-anonymous result before clearing identity into open access.

- On a [session epoch change](../src/context/auth/sessionCoordinator.ts), purge queries and reference data and fence late responses. Broadcast expiry and auth changes by non-secret generation, never by credentials. Do not rebroadcast received events.

- Purge on logout intent. Confirm only on a strict 204 or authoritative anonymous/disabled bootstrap. Otherwise preserve the unknown outcome for manual retry without restoring protected UI.

- A management 401 under open access requires one shared public-status verification and the fixed ordinary Models probe, not login or refresh. Bound failures to the incident generation.

- Treat typed enabling and rollback blockers as fail-closed. Recheck status, never repeat a mutation on a lost response. Keep transition polling within 12 checks or 60 seconds per epoch, generation and operation.

Keep Models before Services in [shell navigation](../src/components/layout/app-layout/useShellNavigation.ts). Use Simplified Chinese. Keep sign-out under the authenticated account and expose authentication state, its settings link and a copyable build ID in the sidebar footer.

## Dashboard And Statistics

The rolling Now strip is independent of the analysis preset. Window KPIs use one finalized-ingress context, not the selected chart scope. Count completed outcomes, not HTTP successes. Show token and price coverage alongside known values. Follow the [statistics definitions](../../docs/statistics.md) for measured output rates, cache-read share and sample counts: absent, inapplicable, failed and partially measured data are not zeros. Preserve gaps in lines and distinguish requests from attempts in charts and exports.

Window KPI amounts and their selected-card breakdown come from the first currency segment; pricing counts cover the window.

Trend, Errors, Activity and Terminal Targets share the selected window. Trend and Errors use the same [scope-specific metric catalog](../src/features/observe/observeSearch.ts); withdraw stale data on cohort changes, not silently alias metrics. Carry the signed error cohort into Requests. Activity opens finalized ingress chains; Terminal Targets belongs to the selected endpoint and distinguishes final execution from route attempts. Open exact Activity chains without a new time preset or query context.

Open an Errors remainder only with its [server-supplied filter set](../../docs/observability-api/usage-errors.md). Each expanded service pages through its own [Terminal Target results](../src/features/observe/useTerminalTargetDetails.ts); a retry requests the failed page. These are rolling reads, not a frozen ranking. Use the service summary, not a sum of the visible rows.

Read on entry, URL changes, refresh and retry. Automatic refresh is opt-in. Pause in hidden tabs, prevent overlapping cycles and cancel work on exit or identity change. Keep fragment failures independent. Mark stale data; show a separate observation time for stale or differently timed fragments. Complete the current read cycle before a page refresh. Reissue signed contexts and keep an error selection only if the new response still owns it, refreshing its filters and context together.

Setup groups model access, cost reporting and client access. Only direct entries qualify as roots. Combine readiness facts from one route-witness generation and distinguish configured routes from observed model responses. Preserve a verification action and accessible disclosure; defer collapsing fresh completion until focus leaves. Hide the completed setup card when the selected window already contains a completed request.

Routing Health is separate. Its process-local state is independent of the event window; page the retained timeline within its signed bounds and disclose coverage gaps.

Use the server summary across all matching targets for the endpoint's observation count, not a sum of the visible page.

## Model Management, Model Detail, And Client Export

Offer model creation with a preselected or sole service, inline service creation, or a disabled model to connect later. For [atomic model creation](../../docs/management-api/models.md), open detail after enabled success. Start the service model name from the client model name only until edited. Never rename existing upstream identities implicitly. Omit OpenAI-only fields for other families and validate compatibility even for disabled copies; copied targets default to non-participating.

The authoring controls follow [native OpenAI text mode equality](../../docs/runtime-api.md#openai-native-mode-equality-strict) and [independent image capability containment](../../docs/runtime-api.md#openai-image-capability-independent-dimension-containment). Text-mode selectors filter Model Target candidates and lock Terminal Target capability to the owner's mode. An omitted image capability is derived from the owner model.

Default to direct entries; scope counts and search to the URL-selected inventory. Show incoming references and unreferenced warnings for non-entries. Preserve one selected metric scope with its attribution. Filter actual direct target and truncation facts, not model-name equality. [Exit previews](../src/features/models/modelExitMapping.ts) follow direct mixed order, keep disabled rows visible and never substitute the owner for a missing upstream identity. Show a lone remaining item rather than replacing it with a count. Link longer lists to detail.

Keep Model and Terminal Targets in one continuous position sequence with cross-type adjacent moves, including after reload. Model detail owns private service bindings and independent models.dev and pi.dev panels: a failed panel cannot hide the other panel or block target editing.

When adding a binding from a service, keep that service selected and use the owning model's current capability. A committed edit and a failed reload are separate outcomes: refresh the target order and diagnostics before another mutation rather than resubmitting a successful write.

Keep request limits, custom headers and structured service settings editable on validation errors. Preserve typed values including empty, nested and list values. Routing schedules govern eligibility and are not request overlays.

Separate three claims:
- [Static diagnostics](../../docs/management-api/routing-diagnostics.md) reflect configuration, not bans or a successful call. Identify missing upstream evidence and distinguish direct service counts from Model Targets. Refresh the server summary and detail after mutations instead of counting browser rows.
- [Route explanation](../../docs/management-api/route-explanation.md) samples candidates, ordering, exclusions, schedules and observations without sending requests, consuming capacity, advancing rotation or changing bans. Evidence can be missing and cannot promise a next route.
- The [connection card](../src/features/models/detail/ModelClientConnectionCard.tsx) offers the address, model, key entry and selected-model verification. OpenAI uses the effective origin plus `/v1`; Anthropic and Gemini use the origin. Only explicit verification sends a request.

For [batch maintenance](../../docs/management-api/batch-maintenance.md), review one bounded action and each selected item's before/after state. Require explicit replacement of manual values. Keep inputs on conflict, re-preview, and refresh affected views from the authoritative atomic result. Pi metadata is separate.

[Client export](../../docs/management-api/client-export.md) defaults to Pi. Only ready direct entries are selectable; unready rows stay repairable. Use backend directory reads for Pi candidate search, binding, refresh and overrides, not browser requests to pi.dev. OpenCode uses independent persisted models.dev metadata. Correct limits in context and preserve valid selections after re-reading. Refresh replaces source facts only; overrides distinguish omission, null restore and explicit values including empty strings.

Refresh source after binding changes or a stale digest. Ask for the key only at final confirmation. Keep source and render private and uncached; expose exact output bytes for copy, download and viewing only until the result is dismissed or replaced.

## Endpoints, Loadbalance Strategies, And Pricing Templates

Saving and verification are separate outcomes: retry verification without recreating a service. Offer to configure an existing or new model with the saved service. Carry only the action and service ID in links, never keys or fingerprints. Require fresh, complete zero-reference evidence before deletion. Replace stale previews with authoritative blockers and keep ownerless cleanup separate.

Gemini offers Bearer and API-key authentication on the [metadata probe](../../docs/management-api/endpoints.md#changes-and-verification), the first model binding and the Terminal Target editor. Retrying a probe keeps its selected scheme. Saving a probe choice does not change traffic on any binding.

Ban Policies owns reusable strategy preview, assignment, defaults and attached-model impact. Show authoritative replacement or blocking information on deletion. Inspect live state and history in Routing Health.

Use [typed pricing](../../docs/management-api/pricing-templates.md). Show the trusted reporting currency and prices per million tokens. Block saves on currency-read failure and keep failed drafts editable. Preserve explicit null for unconfigured optional components; explicit zero means free. A request selects one whole card; unresolved schedules or missing required prices must not produce valley or zero cost.

Preview JSON imports with an explicit add-only or name-based update choice. Require confirmation and a fresh hash before commit. Explain blocked previews without implying writes; allow retry or discard. Creating a template does not assign it or reprice history. Offer assignment to a service connection, and refresh usage blockers on deletion conflicts.

## Settings And Access Control

Use the [section allowlist](../src/pages/settings/settingsNavigation.ts) for both display groups and discard legacy tab selectors. The display and access groups do not determine API scope.

Display the current reporting currency, not internal epochs. Use [migration preflight](../../docs/management-api/settings.md#currency-migration-owner-handoff) for an existing currency change and keep historical costs read-only. Compare current and proposed cards by role across the sealed preview pages. Preserve zero versus unset; retry a failed page with its own cursor, but restart a stale preview. Archiving unused FX must not change currency or prices. After either write succeeds, retry only a failed settings read. Timezone shares the costing concurrency check. Preview the offset without changing displayed timestamps. Only a successful save publishes the returned preference to mounted views and Custom input interpretation. Two writes can share the same second-precision settings timestamp.

- For [destructive retention changes](../../docs/log-retention.md) and manual cleanup, require a fresh preflight, impact precision, remaining coverage and keyword confirmation. A blank custom duration is not a one-day policy. Cancelling a preview discards the keyword and does not submit the change. Explain UTC boundaries, irreversible deletion, delayed space reclamation and possible query interruption. Keep internal table and generation names out of product copy.
- Retention jobs are a snapshot. Refresh loaded pages serially with new cursors and replace them together. Keep progress and cleanup results independently pageable. Allow queued manual cancellation, not cancellation of running manual purges. Automatic cancellation can remain pending.
- Distinguish disabled, metadata-only and body capture in [audit settings](../../docs/audit.md). Show bounded storage and capture limits; distinguish exact, estimated and unavailable evidence.

5. Startup settings are maintained through the [bootstrap file](../../docs/operations.md#startup-config-file).

Require the applicable acknowledgements for no safely active key, permissive access or session invalidation. Broadcast a new generation and re-bootstrap after a successful change. Redirect to login on the server's clear-and-login instruction.

Keys are global and optional under open access. Use one readiness instant and the activation safety horizon before enabling auth. Require acknowledgement of one-time secret storage or explicit confirmation to leave without saving. Leaving does not revoke a key. Keep recoverable mutation errors with the draft.

[Verification](../src/features/runtime-self-test/useRuntimeSelfTest.ts) offers enabled direct entries and defaults to no key only under confirmed open access. The test sends text; for an image-only model keep the client address and model name available without sending a text request. A single explicit send may incur charges. Stopping the wait does not promise cancellation. Keep a received ID even on body interruption. Distinguish a response from confirmed execution: resolve matching finalized evidence and detail before presenting an exact link and final cost, even for HTTP 200 or multiple attempts. Explain missing records, offer recent model requests with the time to check, and retry reads without resending.

## Portable Personal Preferences

Use browser-owned, versioned [export presets](../src/lib/preferences/exportPresets.ts) and [saved request views](../src/pages/request-logs/requestViewTransfer.ts) with [bounded file transfer](../src/lib/preferences/storage.ts). Exclude keys, generated configurations, captured bodies, signed contexts, cursors and exact selection. Reject unknown fields and versions, damaged files and lossy filter normalization. Explain name conflicts and missing references.

Recheck semantic model identities and current render gates for the selected client. Reconcile numeric filters and currency segments explicitly with current-instance references, even when IDs happen to match. A failed storage write leaves only a tab-local copy; allow recovery by download.

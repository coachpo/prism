# Prism Design System

> **读取时机**：修改界面、交互、文案、无障碍或视觉约定之前。
>
> **适用路径**：`frontend/src/**/*.tsx`、`frontend/src/index.css`、`frontend/src/i18n/**`、`frontend/docs/design.md`

Apply these requirements even where existing screens differ.

Use [Prism’s shared operator components](../src/shared/design-system) before composing [UI primitives](../src/components/ui). Keep primitives feature-free; do not add compatibility wrappers in `@/components`.

## Product Character

Organize navigation and actions around connecting a model and service, connecting a client, reviewing usage and cost, and recovering from failed requests. Internal entity dependencies do not define the user journey.

Four rules, in priority order:

1. **Honesty over tidiness.** See Honesty Contract. This outranks every aesthetic consideration.
2. **Task clarity before density.** Show current state and the next useful action before supporting detail. Recent usage and cost precede the trend chart. Empty installations show a direct connection path instead of an empty statistics table. Preserve compact, scannable presentation once data exists.
3. **State must be scannable.** Anomalies are always more prominent than normal, and are never conveyed by color alone.
4. **Numbers are the subject.** Metrics, identifiers, and timestamps use the mono family with tabular numerals so columns compare vertically.

## Honesty Contract

Show these states separately:

| Situation | Rendering |
| --- | --- |
| Genuinely zero | `0`, normal numeric styling |
| Value absent | `—` (em dash) in `text-muted`. Never `0`, never blank |
| Read failed | Replace the whole block with `OperatorErrorState` plus a retry action. **Never degrade to an empty state** |
| Clipped or truncated | Render normally plus an explicit badge (`保留期外`, `载荷已截断`, `覆盖不完整`) |
| Still loading | A skeleton, or `指标仍在读取中`. **Never the reason a value would be absent** |

- **`?? 0` in a render path is a defect.** Absent goes to `—`; failed goes to an error surface.
- **Stale data is labelled stale, not repainted as fresh.** On a failed refresh keep the last successful data and attach the staleness badge carrying the last success time and the failure reason. Exactly one staleness badge design exists site-wide.
- **Every data block answers "when is this from".** Pages with a time window carry a freshness bar. Its timestamp is when the data was **observed** (the read model's `generated_at`), never when some configuration row was last edited; with no successful read yet it renders `OperatorMissingValue`, never `刚刚`. A refresh control must actually refresh — all of the reads that feed the page, not a third of them — and it shows its pending state. A block under the freshness bar does not repeat a timestamp read in the same refresh; a block read at another time, or shown stale, keeps its own.
- **Columns and KPIs with a time window consume the backend's `coverage`.** When the declared window is clipped by retention, the header states the window actually in effect and carries the `保留期外` badge. A 30-day column that only holds three days of data is not a 30-day column.
- **Basis must be labelled.** When one column is a window total and another is the last bucket, say so in the column header. When a block uses a different time window than the page, say so on the block.
- **Never leak enum keys.** `priced`, `unpriced`, `healthy`, `stream_outcome` and friends pass through a Chinese label dictionary before display. Dotted registry identifiers such as `anthropic.messages` are enum keys too: brand nouns like Anthropic and Gemini stay untranslated, the identifier around them does not reach the screen. A label dictionary needs a named fallback for the key it has not learned yet, never the key itself.

### Observability Attribution

Follow the [three attribution scopes](../../docs/statistics.md#three-scope-observability): 入口请求 for the requested entry, 最终承载 for the winner, 路由尝试 for each actual launch. Attempts make no cost claim. Never add child costs to the parent or infer price completeness from routing completeness.

- Every URL-backed metrics scope switch — the models list's three scopes, the model detail's two — is the same controlled single-select segmented control (never tabs), with the same keyboard model: an arrow key selects, it does not merely preview. It carries a visible label, shows a fixed attribution-basis note for the active scope, sits adjacent to the columns it re-bases, keeps the selection URL-backed, and re-selecting the active scope never clears it. A scope a page cannot serve is rendered disabled **with its reason**, not omitted.

## Visual Direction

- Use one primary blue per theme for primary actions, active navigation, links and focus.
- Reserve the six-hue spectrum for categories in charts, legends and group tags. Runtime status uses its own palette, shape and label. Shared hues are safe only when their contexts are distinct.
- Design light-first and specify both themes. Use 1px outlines for depth and shadows only for floating overlays. No decorative gradients, blur blobs or marketing hero layouts.

## Tokens

Keep these named color pairs synchronized with [foundation.ts](../src/shared/design-system/foundation.ts) and the [CSS](../src/index.css). The [token contract](../tests/lib/design_token_contract.test.mjs) checks the marked names and both theme values.

### Primary

| Role | Light | Dark |
| --- | --- | --- |
| `primary` | `#1E4FD8` | `#9FBEFF` |
| `on-primary` | `#FFFFFF` | `#04266E` |
| `primary-soft` | `#E4EBFF` | `#1B2E63` |
| `on-primary-soft` | `#123A9E` | `#CFDDFF` |

### Surfaces — three tiers plus an inset

`canvas`, `panel`, and `raised` form the surface tiers; `inset` marks contained sub-blocks. Express layering with a 1px outline. Dark mode makes shadows nearly invisible, so shadow can never be the only layering device.

| Role | Light | Dark | Use |
| --- | --- | --- | --- |
| `canvas` | `#F6F7F9` | `#0F1319` | Page ground |
| `panel` | `#FFFFFF` | `#161B22` | Cards, tables, sidebar |
| `raised` | `#FFFFFF` | `#1C232C` | Dialogs, popovers, drawers, tooltips |
| `inset` | `#F0F2F5` | `#11161D` | Nested blocks, code blocks, table headers |
| `border` | `#DDE1E7` | `#2A323D` | Default outline |
| `border-strong` | `#C3C9D2` | `#3A4552` | Inputs, emphasized dividers |

### Text — two informative tiers only

Use the third grey only for disabled controls and decorative glyphs, never for information.

| Role | Light | Dark | Use |
| --- | --- | --- | --- |
| `text` | `#11161D` | `#E6E9EE` | Body, values, headings |
| `text-muted` | `#5A6472` | `#98A2B3` | Labels, table headers, help text, axes, breadcrumb non-leaf |
| `text-disabled` | `#8A93A1` | `#6E7885` | **Disabled controls and ≥24px decorative icons only** |

### Runtime status — four tiers

`operatorStatusTiers` declares the four mutually exclusive tiers below. Notice severity is a separate axis: `OperatorCallout` uses `info`, `success`, `warning`, `danger`, or `muted`; those intents do not add runtime status tiers.

| Tier | Meaning | Light | Dark | Shape |
| --- | --- | --- | --- | --- |
| `healthy` | Serving normally | `#0F7B4F` | `#66D9A0` | ● |
| `degraded` | Retrying, partial failure, nearing a limit | `#8C5200` | `#F5C063` | ◐ |
| `failing` | Banned, consecutive failures, unreachable | `#C0342B` | `#FF8A80` | ▲ |
| `idle` | Idle, not enabled, no data | `#5B6370` | `#8A93A1` | ○ |

Runtime status always combines color, shape and text. Use the [shared badge geometry](../src/shared/design-system/status.tsx).

Reserve `destructive` for irreversible operations; it is not the runtime `failing` state. Pair it with `on-destructive` rather than white, which is unreadable on the dark theme’s light background.

### Spectrum — categorical palette

Chart series and provider/model group tags, taken in order. Beyond six series, fall back to neutral grey and merge the remainder into `其他` in the legend.

In both themes require CIE76 ΔE ≥ 30 for adjacent series and ≥ 15 for every pair. Alternate solid and dashed strokes so adjacency does not depend on color.

### Measured contrast

Measure foreground colors against each theme’s `panel` using WCAG 2.1 relative luminance. Exclude `text-disabled` from informative text: it fails the minimum contrast.

Check `on-destructive` against `destructive` rather than `panel`; recheck dark `idle` first when changing a surface.

Use an opaque mix against `panel` for badge backgrounds. A translucent overlay changes contrast between `panel` and `inset`.

**Recompute contrast whenever a color changes. Never approve a color by eye.** Update the CSS and `operatorColorTokens` together and run `pnpm run test:lib` from `frontend/`.

### Surfaces and motion

Use the [shared surface and density styles](../src/index.css) for sections, table shells and loading, empty or error panels. Do not mix local status colors, skeletons or dark-mode overrides into them. Motion must not gate functionality; honor reduced motion.

## Typography

- **Sans**: Inter at 400 / 500 / 600. Nothing heavier.
- **Mono**: Geist Mono at 400 / 500.

Mono is **mandatory** for metrics, identifiers (model ids, endpoint hosts, request ids, key fingerprints), timestamps, currency, latency, and token counts. All numerals carry `font-variant-numeric: tabular-nums`. **Never set Chinese names or prose in mono** — mixed-script runs tear.

| Role | Size / line | Weight | Family |
| --- | --- | --- | --- |
| Page title | 22 / 28 | 600 | sans |
| Section title | 15 / 20 | 600 | sans |
| Card title | 13 / 18 | 600 | sans |
| Body | 13 / 20 | 400 | sans |
| Caption | 12 / 16 | 400 | sans, `text-muted` |
| Label | 11 / 14 | 500 | sans, `text-muted`, +0.04em |
| Table header | 12 / 16 | 500 | sans, `text-muted`, not uppercase |
| Table cell | 13 / 18 | 400 | sans for text, mono for values and identifiers |
| KPI value | 26 / 30 | 600 | mono |
| Code / payload | 12 / 18 | 400 | mono |

## Density And Scale

4px base grid with an **8px** card radius — large radii make adjacent cards read as loose in a dense console.

Support `standard` (default) and `compact` densities. Read control, spacing, table and radius scales from [the token definitions](../src/shared/design-system/foundation.ts) and [theme variables](../src/index.css).

Row height is a **minimum**, not a target: at standard density a cell defaults to one line and may carry one identifier sub-line, never more than two lines total. A density mode must shrink cell leading and gaps along with the row height — a compact mode that only lowers the row minimum saves nothing. Neither density mode may take a hit area below 28×28; `xs` is only for secondary icon controls that already sit inside a ≥28px hit area.

## Navigation And Information Architecture

Keep path prefix, sidebar group and the first breadcrumb segment aligned. Use [shared navigation metadata](../src/components/layout/app-layout/useShellNavigation.ts) for entries and breadcrumbs and the [route tree](../src/app/router/appRouter.tsx) for mounted URLs and redirects.

- Keep routing health a direct triage entry, not a tab.
- The first-use action opens model creation. Creating a service can continue to model creation with that service selected.
- Audit keeps 请求记录 active. Model detail and client export keep 模型 active.

Shell:

- Desktop sidebar 240px, `panel` ground, 1px right outline. Group labels 11px `text-muted`. Items 32px tall, 6px radius, 16px icon plus 13px label. Active item: `primary-soft` ground, `on-primary-soft` text, 2px primary bar on the left edge — not a solid blue reverse fill. Collapses to a 56px icon rail, not off-canvas. Render each entry's icon from `useShellNavigation.ts`. Three bands, no cliff between them: **≥1280** expanded 240px; **768–1279** defaults to the icon rail (the operator's explicit choice is remembered and wins); **<768** only, the shared sidebar primitive uses a sheet and closes it after navigation. Below `sm` the header's global search collapses to a single icon button and the breadcrumb renders only its last two levels — a full trail there compresses every level to a couple of pixels.
- Header 48px, `panel` ground, 1px bottom outline. Breadcrumb on the left at 12px. Right side: global search, density toggle, theme toggle, account menu. Theme and account controls belong in the header.
- Breadcrumbs are fixed at **group › page › entity**. A detail page leaf must be the user-visible name, for example `模型与服务 › 模型 › GPT-4o Mini 主线`.

### Freshness Bar

Use `OperatorFreshnessBar` directly below the page header for time-windowed views. Keep a 32px minimum height and allow wrapping. Put observation time, refresh and basis on the left; show staleness and lag on the right only when abnormal. Offer auto-refresh only when backed by a working schedule.

## Layout Rules

- Use `OperatorPageShell` except on public authentication routes. Put navigation and breadcrumbs in layout, not page code.
- Use `OperatorPageHeader` for title and actions, `OperatorSectionCard` for sections and `OperatorInsetPanel` for groups within sections or dialogs.
- Pages and features own route state and API calls. Keep the design system independent.
- Space content with gap or density variables, not directional margin utilities.

### Layout Discipline

- **The title appears once.** The page header owns the page title; a card header must not repeat it. Card headers carry a state summary (`6 个端点 · 1 个降级`) and that card's own controls.
- **No card inside a card.** Sub-blocks inside a card use `OperatorInsetPanel`.
- **Primary actions live in the page header.** Cards hold only their own secondary actions.

- Present shared KPIs and charts once, switching content instead of duplicating tabs. Do not repeat the same count in the subtitle, KPI and pagination.
- Show exceptions such as 部分覆盖 and 不兼容, not normal-state comparisons or internal revision numbers. Put 未计价 beside the amount rather than giving 已计价 a column.
- Label a scope control visibly and put it next to the columns it re-bases.

- **Sections are ordered by task frequency**, and a writable configuration surface comes before the read-only evidence that supports it. Reference panels that are not part of the task default to collapsed and remember the operator's choice.
- **`OperatorInsetPanel` does not nest.** Key-value rows inside one wrap at 48rem — a label on the far left and its value a thousand pixels away is not a row anyone reads.
- **A page has exactly one `main` landmark**, provided by the shell. Section titles are real `h2` elements and their cards are labelled by them.
- **KPI cards that filter the table below must look pressed when they are**: `aria-pressed`, a primary border and edge bar, plus a filter affordance on the label. An anomaly card with a non-zero value carries its own badge and tone; at zero it stays ordinary, because zero anomalies is good news.

## Forms

- Prefer `FieldGroup`, `Field`, `FieldLabel`, `FieldDescription`, and `FieldError`.
- Settings toggles should use `OperatorSwitchField`.
- Keep React Hook Form where it already owns validation and submission.
- When touching selects, place `SelectItem`s inside `SelectGroup`.
- Preserve accurate labels, disabled states, and `aria-invalid`. Map server field errors to the visible field and locally authored recovery copy; never print server field paths, codes, or raw messages.
- Group dense settings forms into section cards rather than nested local panels.

- Keep primary form actions in a predictable footer or page-header action area.
- Use `Spinner` inside buttons for submit-in-progress states; use `OperatorLoadingState` for panel-level loading.
- Labels sit above the input. A placeholder never substitutes for a label.
- Help text is 12px `text-muted` under the input. An error replaces the help text in place and turns the input outline `destructive`.
- Server field errors route through `extractServerValidation` / `fieldErrorsFromServerValidation`; no hook may discard them.

## Tables

Use `OperatorTableShell` and the [shared sort, pagination and skeleton helpers](../src/shared/table). Keep domain-specific columns and renderers with the feature. Align loading and empty states to the visible viewport, not the full scroll width. Use `OperatorEmptyState` for empty tables and accessible icon buttons for unambiguous row actions.

- **Header**: sticky, `inset` ground, 12px/500 `text-muted`, not uppercase, 1px bottom outline. Sticky requires the table's nearest scrolling ancestor to be the page or the table's own scroll container — a bare `overflow-x-auto` wrapper becomes the containing block and silently kills it, so a table that scrolls horizontally must put both axes on the same container. Sortable columns carry a 12px direction glyph in `text-muted` (never `text-disabled`, which never carries information) and the column in effect renders its glyph in `primary`; the sort hit area is the whole header cell.
- **Rows**: height per density mode, 1px bottom outline, hover at `primary-soft` 20%.
- **Status stripe**: a 2px status-colored bar on the row's left edge, **for runtime state only**. Idle rows get no stripe. Never encode a non-runtime attribute (such as "has references") as a runtime status color.
- **Alignment**: text left; values, currency, latency, and token counts right-aligned in mono with tabular numerals; status badge columns fixed-width and left-aligned.
- **Identifier columns**: mono 13px, middle-elided when long (`gpt-4o-mini-2024…0718`), full value plus a copy control on hover.

- **Model-config exit mapping**: use direct rows in shared order, never recursive exits. Show 服务 → 服务提供的模型名称 for terminal destinations and 转发到其他模型 → for model edges. Show the count with the first row and any remainder with the second. Show a final single remainder instead of folding it; otherwise link to details. Label 未参与 and explain missing endpoint or upstream identity with `—`, never the entry name.

- **Row actions**: faded out by default under a hovering pointer, faded in on row hover or focus, reachable by keyboard; the overflow-menu trigger stays visible (dimmed) so a row never looks actionless, and under `(hover:none)` every row action is visible. More than three actions collapse into an overflow menu. An action that cannot apply to a row is not rendered there as a disabled button, and a table whose rows have no applicable action drops the actions column.

- **Frozen columns**: keep identity and actions visible on opposite edges with panel ground and a 1px inset separator. A status stripe must not override sticky positioning.
- **Scrolling**: cap height on the table’s own two-axis scroll area, not on a separate vertical wrapper. Keep the scroll area keyboard-accessible and show clipped edges.

- **Drag-to-reorder**: every drag ordering must have a keyboard and a menu equivalent — the handle is a 28×28 button handling ArrowUp/ArrowDown/Home/End, the row overflow menu carries 上移/下移/移到首位 (disabled at the boundaries), and each move is announced through `aria-live`. Only the handle arms the drag, so row text stays selectable, and the drop target renders a 2px insertion line.
- **Pagination**: `共 N 条` on the left, page controls and page size on the right.
- **Fill the table.** A list that claims eight rows renders eight rows.

## Dialogs And Drawers

Keep the shared dialog and sheet primitives for focus management, close behavior and keyboard interaction.

- Dialog widths: small 420px, medium 560px, large 720px — selected through `DialogContent`'s `size` prop. Call sites do not write `max-w-*`.
- **Dialog height**: a dialog is never taller than the viewport minus twice the page padding. The body scrolls inside `DialogBody`; the header and footer stay put. A dialog must never rely on the page scrolling to reveal its own title or close button.
- Every dialog returns focus to the element that opened it on close, including controlled dialogs with no Radix trigger.
- A form dialog is a real `<form>`: Enter submits, required fields are marked, and the draft resets when the dialog opens a new session.
- Detail drawers slide from the right at 560px, or 720px when readable request content needs more room. Request content is presented as messages and results with explicit missing/truncated-content notices. Raw protocol payloads, headers, streams, and debugging JSON are not product detail views.

### Destructive Flows

Every destructive operation uses `OperatorDestructiveDialog` from [the shared design system](../src/shared/design-system/destructive-dialog.tsx). Do not hand-roll a delete confirmation, and do not confirm a delete from a toast, a menu item, or an inline button alone.

1. **Preflight the dependencies** when the target can be referenced by other configuration. Keep confirmation disabled while the preflight is in flight, and treat a preflight that cannot produce complete facts as blocking rather than as a silent pass.
2. **Blocked when dependencies exist.** List the blocking references in the dialog body and prevent the delete — disable the confirm action, or hide it entirely when the block is terminal — instead of letting the request fail server-side. A conflict the server returns during the delete (`409`) folds back into the same blocked view rather than into a bare error toast.
3. **Impact summary when nothing blocks.** Show the target's identity plus the facts that make it recognizable and the consequences of removing it, and state that the action cannot be undone. A target with no reference relationship skips step 1 and 2 and goes straight to this summary, including any consequence warnings the deletion triggers (for example traffic interruption).
4. **Typed confirmation phrase for high-risk deletes** whose scope is not an enumerable list of rows — batch and bulk data cleanup. Keep confirmation disabled until both the phrase matches and the preflight facts are complete.

Deletion impact differs by resource: retention discloses matched/retained counts and non-cascading evidence; service, model, template and strategy deletion show blocking references; key deletion warns about traffic interruption and a successor key; removal of the last enabled access target warns about lost routing.

Confirm buttons name the action (`删除服务`), never `确认`. The entry point that opens a blocked-delete dialog stays clickable so the operator can inspect the reason; the dialog's confirm action remains disabled or hidden. Silent disabling without a reason is not acceptable.

## Status And Feedback

Use `OperatorStatusBadge` only for runtime state. An enabled configuration is not proof of health. Use `OperatorTypeBadge` or text for classifications and `OperatorValueBadge` for raw numeric or protocol values. Use `OperatorCallout` for notices, shared state surfaces for asynchronous content, and `toast()` from `sonner` for notifications.

- Loading surfaces should have `role="status"` and polite live-region behavior.
- Error surfaces should be visually contained and use `role="alert"` where appropriate.
- Empty states should explain what happened and provide the next useful action when one exists.

- Load related metrics together. Keep the table shell and use content-shaped skeletons. Callers provide localized text, never visible defaults from shared components.
- Empty installations need a page-level next action. A filtered-empty table offers clearing filters in context. Center a 48px decorative icon, 15px/600 title, 12px description and primary action.
- An error names the affected task, supported facts, and a recovery or retry action in a destructive outline. Never expose raw errors, enum keys, traces, SQL or internal paths, even in secondary disclosures.
- Keep partially available data visible and identify the affected block with a degraded notice.

Feedback routing: while a dialog stays open, report inline only — every validation branch included, and the inline callout sits at the top of `DialogBody`, not below the fold; once it closes, or for inline row actions, report by toast. Never both. Toasts render bottom-right so they never cover the shell controls or the page header's primary action.

An inline switch that writes immediately needs no confirmation, but its success toast carries an 撤销 action; changing the state of several rows at once lists what it will affect and asks first.

## Accessibility

- Body text at 4.5:1 or better; large text and graphics at 3:1 or better.
- Focus ring: 2px primary with a 2px offset, visible on **every** interactive element. `outline: none` is never acceptable.
- Table row actions, drawers, dialogs, and menus are all reachable by keyboard. Dialogs trap focus and return it to the trigger on close.
- Status, deltas, and chart series are never distinguished by color alone; add a shape, an arrow, a stroke style, or a label.
- Icon-only controls carry `aria-label` and a hover tooltip.
- Any reason, basis, or help text must be reachable by keyboard and assistive technology. A `title` attribute or an `aria-hidden` glyph is not an implementation — use `OperatorHelpHint` (a 28×28 button with a tooltip) or associate the text with `aria-describedby`.
- Minimum hit target 28×28px. This is the **hit area**, not the visible graphic: a 16px checkbox or an 18px switch reaches it through a transparent pseudo-element or its containing cell. A density mode never compresses a hit area below it.
- Tables use semantic roles: `columnheader` carries `aria-sort` and cells stay `table`/`cell`; a column header's visible name does not swallow its full basis text (associate the basis instead), and no row- or cell-level `aria-label` swallows the cell contents.

## Charts

- Horizontal grid lines only, `border` color, 1px. No vertical grid lines.
- Axis labels 11px `text-muted`; Y-axis values in mono.
- Single series uses the primary; multi-series takes the spectrum in order with alternating solid and dashed strokes.
- Area fills at 12% of the stroke color.
- Hover crosshair plus an overlay on `raised`, 8px radius, 12px text, series name left and value right in mono.
- Legend above the chart, right-aligned, 12px, clickable to toggle series.
- X-axis renders local time through `useTimezone`, never a raw RFC3339 string. Y-axis carries the unit for the selected metric.
- **No data draws no empty axes** — render the empty state instead.
- Series colors come from `var(--chart-N)` tokens. Hard-coded hex series colors are a defect. No wrapper component is prescribed; charts compose the plotting library directly and carry the rules above themselves.

## Copy

Interface language is Simplified Chinese, single locale. All visible strings and every `aria-label` / `sr-only` string go through `messages`; no new hard-coded literals.

User-facing terminology: 服务 (provider address and credential), 服务连接 (one model's use of a service), 模型 (saved model configuration), 客户端模型名称 (the exact name the client sends), 服务提供的模型名称 (the exact provider name), 转发到其他模型 (a model used as another model's destination), 价格模板, 路由策略, 客户端密钥, 请求记录, 连接状态, 用量与费用. Keep client and provider model identities distinct even when their values happen to match. The exact values must be copyable where needed; user-authored names remain unchanged.

Keep 已知成本 as the single name for recorded priced cost, explain its scope beside the amount, and never imply that missing prices mean free usage. Describe retention, sampling, unavailable data, and partial results in natural language. Product copy may change while retaining the full meaning of these limitations.

Brand names and client-required protocol names such as OpenAI, Anthropic, Gemini, Chat Completions, and Responses remain exact where they support a choice. Database terms, internal enum names, implementation ownership, generation/CAS/cutoff terminology, internal paths, stacks, debugging JSON, and development-process explanations have no place in product copy. This applies equally to accessibility labels, help, errors, and details.

### Completion And Recovery

- First-use tasks are connect a model, configure cost recording when desired, and connect a client. Existing backend readiness facts determine their states; configuration completion does not claim a successful provider request. Once configuration is complete, the usage page drops the first-use card while the selected window already holds a completed request.
- A model's connection information names the Prism address, exact client model name, and client-key requirements. Visually distinguish it from the provider service address. Provide required copy controls and an in-context verification action.
- Price forms show the confirmed current currency and per-million-token unit. If currency cannot be confirmed, offer retry before saving. Optional blank prices mean unknown; a request that uses an unpriced token category has unknown cost. Enter zero only for a known free category. Preserve price source, applicable dates, rates, and historical-cost limits without internal revision identifiers.
- Saving and checking a service are explicit, separate actions with matching behavior. Validate required fields before either action. A saved item has one completion state; a failed connection check must not invite accidental duplicate creation.
- Keep a failed save's draft available. Cancellation discards only unsaved changes. Show shared-service changes' affected models before saving. A successful action states what was saved and its effect.
- Verification uses one dialog and one explicit send action. Preserve the possible provider charge notice. Show the request result separately from delayed or unavailable request records, and retry record loading without resending the request.
- Failed-request details lead with the observed outcome, a supported explanation, and concrete next steps such as checking the service address, service key, or model. Links to configuration and back retain useful selection and filters.

- Name actions with verbs rather than generic confirmations. Include units with all values.
- Use the global timezone and an absolute tooltip for relative times.
- Explain what went wrong, what remains uncertain, and where to recover in ordinary language.

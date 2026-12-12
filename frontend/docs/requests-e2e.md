# Requests acceptance

Use the [Requests contract](requests.md) to judge each flow. Rerun query and component cases for filter, drilldown, wire or export changes. Rerun the affected browser cases for presentation or interaction changes, all four groups when page state, routing or shared UI changes. Use local synthetic fixtures only. A mocked export verifies the request and download, not the backend's exported cohort.

## Browse and export

- Open `/observe/requests` in the Default profile: load ingress chains and references. Exercise dashboard deep links, numeric `request_id` focus and detail, and `ingress_request_id` attempt history separately. Preserve decimal ID strings end to end.
- Change a server filter: replace the URL, discard incompatible page anchors, refresh from the first page. Distinguish client user agent, requested model, attempt target and signed final target; filter pricing by `pricing_status`, never `priced`. Compare list and full server CSV cohorts, without browser-side narrowing.
- Keep the slim attempt, chain and exact-detail contracts distinct. Save, apply and delete named views; reset column visibility independently.

## Investigation and audit

- Distinguish requested model, actual service, target and result without displaying internal correlation IDs. When the resolved model is identical, avoid a second copy of the label. Show retained attempt order, triggers, winner/current markers, retained counts and missing chain evidence.
- Explain failures using status and stream evidence, uncertainty and recovery actions, without repeating primary facts or surfacing untrusted diagnostic text in tooltips or disclosures. Explain pricing limitations in plain language.
- Open the full audit page: load request detail first, then request the matching ±12-hour window, 20 records at a time with cursor navigation. Audit disabled must make no audit call.
- Verify selected content, capture limits, readable streaming messages and tool notices. Distinguish unsupported, incomplete and truncated content. Exclude headers, protocol controls, raw downloads and tool arguments from the conversation, comparison and copy paths.

## Layout and localization

Check a large page with virtualization, sticky headers, adaptive height, one scrolling body and explicit pagination. At 1200 px, keep request-ID search, time range, triage and More Filters visible; collapse secondary filters. Check route, filter, empty and detail labels in each locale and timestamps in the selected timezone. Present TTFT first, with both it and total latency neutral.

## Current evidence

Run from `frontend/` with the locked dependencies and Chromium available:

```bash
corepack pnpm run test:lib
corepack pnpm exec vitest run
VITE_GIT_REVISION="$(git rev-parse --short HEAD)" corepack pnpm exec playwright test --output="$RESULTS" --reporter=list
```

Set `RESULTS` to a private scratch directory. The results below are for `4dc564dc3f459b2664cbf7d9a7997f689980a88b` on macOS arm64, Node.js 24.21.0, pnpm 10.30.1.

- Query and preference helpers: included in the Node test runner's 116 passing tests, no failures or skips.
- Browse, filtering, detail, failure and export components: Vitest 4.1.8, 133/133 Requests tests across 28 files, exit 0. DOM tests do not establish scroll behavior.

Playwright 1.59.1, Chromium, one worker: 73/73 in the full run, exit 0.

| Browser scenario | Result |
| --- | --- |
| [Dedicated audit, linkage, capture states, recovery and export](../tests/e2e/request-log-dedicated-audit-page.spec.ts) | 19/19 |
| [Sticky headers for attempts, chains and audit](../tests/e2e/request-log-sticky-headers.spec.ts) | 3/3 |
| [Streaming, tool activity and non-stream input](../tests/e2e/request-log-streaming-payloads.spec.ts) | 3/3 |
| [Mobile comparison](../tests/e2e/request-log-comparison-mobile.spec.ts) | 1/1 |

Not verified by these passes: the full manual layout and localization matrix, dashboard-to-Requests navigation across every entry point, or end-to-end parity with a populated server. These require the corresponding viewport, locale and timezone checks, dashboard journeys and a disposable backend with known cohorts.

### Local working-tree evidence (2026-12-12)

Uncommitted changes based on `2f737a9e18c7d6e5a0a4302ee9cb681b31d29441`, macOS arm64, Node.js 24.21.0, pnpm 10.30.1. Node 117/117, Vitest 844/844 across 149 files, mocked Chromium 73/73 with one worker, including all four groups above. The [Observe journey](../tests/e2e/shared-chart-statistics.spec.ts) also checks signed route-attempt Other filters through Requests and CSV without an implicit audit read, and distinguishes an exact ingress lookup with no time preset from an explicit 24-hour window after reload. These runs do not advance the accepted commit. [Database contracts](../../backend/tests/contract/observe_errors_other_replay_contract_test.go) check the actual list and CSV cohorts separately.

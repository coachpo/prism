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
node --test 'tests/lib/request_log_*.test.mjs'
corepack pnpm exec vitest run src/pages/request-logs src/test/request-logs-load-failure.test.tsx src/test/request-logs-proxy-key-export.test.ts
VITE_GIT_REVISION=d5048e0 corepack pnpm exec playwright test 'request-log-.*\.spec\.ts' --output="$RESULTS" --reporter=line
```

Set `RESULTS` to a private scratch directory. The recorded browser run identifies its source revision above; supply the revision under test on a new run. All results below are local on macOS arm64, Node.js 24.21.0, pnpm 10.30.1.

Assessed through `abd8d9607bf6e8ba65e50f2f2748078420869f2b` for each recorded local scenario: only unrelated backend UTC test fixtures changed since the passing revision.

- Query and preference helpers: `d5048e06ddd7300d846d8c1a8a2fd96c4bd25550`, Node test runner 19/19 passed, exit 0.
- Browse, filtering, detail, failure and export components: `d5048e06ddd7300d846d8c1a8a2fd96c4bd25550`, Vitest 4.1.8, 118/118 passed across 28 files, exit 0. DOM tests do not establish scroll behavior.

Playwright 1.59.1, Chromium, one worker, combined exit 0:

| Browser scenario | Last passing commit | Result |
| --- | --- | --- |
| [Dedicated audit, linkage, capture states, recovery and export](../tests/e2e/request-log-dedicated-audit-page.spec.ts) | `d5048e06ddd7300d846d8c1a8a2fd96c4bd25550` | 19/19 |
| [Sticky headers for attempts, chains and audit](../tests/e2e/request-log-sticky-headers.spec.ts) | `d5048e06ddd7300d846d8c1a8a2fd96c4bd25550` | 3/3 |
| [Streaming, tool activity and non-stream input](../tests/e2e/request-log-streaming-payloads.spec.ts) | `d5048e06ddd7300d846d8c1a8a2fd96c4bd25550` | 3/3 |
| [Mobile comparison](../tests/e2e/request-log-comparison-mobile.spec.ts) | `d5048e06ddd7300d846d8c1a8a2fd96c4bd25550` | 1/1 |

Not verified by these passes: the full manual layout and localization matrix, dashboard-to-Requests navigation across every entry point, or end-to-end parity with a populated server. These require the corresponding viewport, locale and timezone checks, dashboard journeys and a disposable backend with known cohorts.

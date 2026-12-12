import { expect, test } from "@playwright/test";
import type { GlobalCurrentStateResponse } from "../../src/lib/types";
import { emptyModelMetrics } from "./dashboard-aggregate-fixtures";
import { mockPrismRoutes } from "./request-log-dedicated-audit-fixtures";
import {
  createUnavailablePiModelRead,
  createUnboundModelsDevCatalog,
} from "./model-detail-catalog-fixtures";

/**
 * Narrow viewport + keyboard accessibility evidence (Observe SPEC OB-34..41):
 * 390×844 narrow layout renders without horizontal scroll, keyboard
 * navigation reaches every tab, and reduced-motion is honored. These run
 * against the seeded local stack (same data as the 1200/1680 evidence).
 */

const NARROW_VIEWPORT = { width: 390, height: 844 };

/**
 * 文档级横向溢出在这套 UI 上恒为零：每张表都把溢出吃进自己的滚动容器里。
 * 所以「整列被裁掉」这类回归必须在容器这一层量，而不是在 documentElement 上。
 *
 * 契约（docs/design.md Tables · Frozen columns）要求：横向滚动的表格冻结身份列
 * 与操作列，且滚动区本身键盘可达。这条断言把它变成可执行的。
 */
async function expectScrollingTablesStayNavigable(
  page: import("@playwright/test").Page,
) {
  // 容器靠 ResizeObserver 异步得知自己溢出，之后才补上 role/tabindex。刚改完
  // 视口就量会抢在这次同步之前，所以先等每个容器的 data-overflowing 与实测一致。
  await expect
    .poll(() =>
      page.evaluate(() =>
        [
          ...document.querySelectorAll<HTMLElement>(
            "[data-slot=table-container]",
          ),
        ].every(
          (container) =>
            (container.scrollWidth > container.clientWidth + 1) ===
            container.hasAttribute("data-overflowing"),
        ),
      ),
    )
    .toBe(true);
  const report = await page.evaluate(() => {
    const offenders: string[] = [];
    let scrolling = 0;
    const containers = [
      ...document.querySelectorAll<HTMLElement>("[data-slot=table-container]"),
    ];
    for (const [index, container] of containers.entries()) {
      if (container.scrollWidth <= container.clientWidth + 1) continue;
      scrolling += 1;
      const name =
        container.querySelector("table")?.getAttribute("aria-label") ??
        `table#${index}`;
      if (container.getAttribute("role") !== "region") {
        offenders.push(`${name}: 溢出容器不是 role=region`);
      }
      if (container.getAttribute("tabindex") !== "0") {
        offenders.push(`${name}: 溢出容器不可聚焦，方向键滚不动`);
      }
      const row = container.querySelector("tbody tr");
      const cells = row ? [...row.querySelectorAll<HTMLElement>("td")] : [];
      if (cells.length < 2) continue;
      const first = getComputedStyle(cells[0]).position;
      const last = getComputedStyle(cells[cells.length - 1]).position;
      if (first !== "sticky") offenders.push(`${name}: 身份列未冻结`);
      if (last !== "sticky") offenders.push(`${name}: 操作列未冻结`);
    }
    return { offenders, scrolling };
  });
  expect(report.offenders).toEqual([]);
  return report.scrolling;
}

async function installObserveRoutes(page: import("@playwright/test").Page) {
  await mockPrismRoutes(page, "full");
  const fulfill = async (
    route: import("@playwright/test").Route,
    body: unknown,
  ) => {
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify(body),
    });
  };
  await page.route("**/api/stats/query-context**", (route) => {
    const scope =
      new URL(route.request().url()).searchParams.get("scope") ?? "ingress";
    const coverage = {
      requested_preset: "24h",
      from_time: "2026-08-08T00:00:00Z",
      to_time: "2026-08-09T00:00:00Z",
      source: "raw",
      complete: true,
      gaps: [],
    };
    return fulfill(route, {
      query_context: `narrow-observe:${scope}`,
      scope,
      caliber: { scope },
      usage_bounds: {
        from_time: "2026-08-08T00:00:00Z",
        to_time: "2026-08-09T00:00:00Z",
      },
      usage_coverage: coverage,
      request_coverage: coverage,
      event_coverage: coverage,
      event_bounds: {
        from_time: "2026-08-08T00:00:00Z",
        to_time: "2026-08-09T00:00:00Z",
      },
      request_bounds: {
        from_time: "2026-08-08T00:00:00Z",
        to_time: "2026-08-09T00:00:00Z",
      },
      generated_at: "2026-08-09T00:00:00Z",
    });
  });
  await page.route("**/api/stats/usage-summary**", (route) =>
    fulfill(route, {
      generated_at: "2026-08-09T00:00:00Z",
      caliber: { scope: "ingress" },
      dataset_coverage: {},
      samples: {
        observation_count: 0,
        latency_sample_count: 0,
        latency_missing_count: 0,
        cost_sample_count: 0,
        cost_missing_count: 0,
      },
      coverage: {
        requested_preset: "24h",
        from_time: "2026-08-08T00:00:00Z",
        to_time: "2026-08-09T00:00:00Z",
        source: "raw",
        complete: true,
        gaps: [],
      },
      cost_segments: [],
      request_count: 0,
      http_success_count: 0,
      http_failed_count: 0,
      http_success_rate: null,
      completed_count: 0,
      stream_error_count: 0,
      client_disconnected_count: 0,
      failed_count: 0,
      ttft_sample_count: 0,
      p50_ttft_ms: null,
      p95_ttft_ms: null,
      output_rate_sample_count: 0,
      avg_output_rate_tps: null,
      total_tokens: null,
      cache_basis_request_count: 0,
      cache_basis_input_tokens: null,
      cache_basis_cache_read_tokens: null,
      cache_basis_cache_creation_tokens: null,
      pricing_reconciliation: {
        pricing_eligible_request_count: 0,
        pricing_ineligible_request_count: 0,
        priced_request_count: 0,
        unpriced_request_count: 0,
        pricing_unknown_request_count: 0,
        unpriced_reason_counts: {
          PRICING_DISABLED: 0,
          MISSING_TOKEN_USAGE: 0,
          STREAM_USAGE_UNAVAILABLE: 0,
          MISSING_PRICE_DATA: 0,
        },
        pricing_coverage_state: "no_eligible",
      },
      window_average_rpm: null,
      window_average_tpm: null,
    }),
  );
  await page.route("**/api/stats/usage-series**", (route) => {
    const url = new URL(route.request().url());
    const scope = url.searchParams.get("query_context")?.split(":")[1];
    const isAttempt = scope === "route_attempt";
    return fulfill(route, {
      generated_at: "2026-08-09T00:00:00Z",
      caliber: { scope, cost_basis: isAttempt ? "none" : "served_final_trusted_cost" },
      dataset_coverage: {},
      samples: {
        observation_count: 3,
        latency_sample_count: 2,
        latency_missing_count: 1,
        cost_sample_count: 0,
        cost_missing_count: isAttempt ? 0 : 3,
      },
      coverage: {
        requested_preset: "24h",
        from_time: "2026-08-08T00:00:00Z",
        to_time: "2026-08-09T00:00:00Z",
        source: "raw",
        complete: true,
        gaps: [],
      },
      metric: url.searchParams.get("metric") ?? (isAttempt ? "attempts" : "requests"),
      group_by: url.searchParams.get("group_by") ?? "none",
      selection_basis: isAttempt ? "attempt_count" : "request_count",
      interval: "1h",
      series_limit: 6,
      truncated: false,
      series: [
        {
          key: "total",
          entity_id: null,
          label: "Total",
          configured: null,
          request_count: 3,
          points: [
            {
              bucket_start: "2026-08-08T01:00:00Z",
              request_count: 3,
              http_success_count: 2,
              http_failed_count: 1,
              failed_count: 1,
              client_disconnected_count: 0,
              ttft_sample_count: 2,
              p50_ttft_ms: 900,
              p95_ttft_ms: 1500,
              total_tokens: isAttempt ? null : 700,
              output_rate_sample_count: isAttempt ? 0 : 2,
              avg_output_rate_tps: isAttempt ? null : 84.5,
              cache_basis_request_count: isAttempt ? 0 : 1,
              cache_basis_input_tokens: isAttempt ? null : 400,
              cache_basis_cache_read_tokens: isAttempt ? null : 100,
              cache_basis_cache_creation_tokens: isAttempt ? null : 0,
              pricing_reconciliation: {
                pricing_eligible_request_count: isAttempt ? 0 : 3,
                pricing_ineligible_request_count: 0,
                priced_request_count: 0,
                unpriced_request_count: 0,
                pricing_unknown_request_count: isAttempt ? 0 : 3,
                unpriced_reason_counts: {
                  PRICING_DISABLED: 0,
                  MISSING_TOKEN_USAGE: 0,
                  STREAM_USAGE_UNAVAILABLE: 0,
                  MISSING_PRICE_DATA: 0,
                },
                pricing_coverage_state: isAttempt ? "no_eligible" : "no_trusted_cost",
              },
            },
          ],
        },
      ],
    });
  });
  await page.route("**/api/stats/dashboard/now**", (route) =>
    fulfill(route, {
      generated_at: "2026-08-09T00:00:00Z",
      health: { stale: false, cache_lag_ms: null },
      rolling: {
        window_minutes: 30,
        coverage: {
          requested_preset: "rolling",
          from_time: "2026-08-09T00:00:00Z",
          to_time: "2026-08-09T00:30:00Z",
          source: "raw",
          complete: true,
          gaps: [],
        },
        request_count: 0,
        token_sample_count: 0,
        token_coverage_complete: true,
        token_count: null,
        rpm: null,
        tpm: null,
      },
      enabled_model_count: 0,
    }),
  );
  await page.route("**/api/stats/observe-activity**", (route) =>
    fulfill(route, {
      generated_at: "2026-08-09T00:00:00Z",
      coverage: {
        requested_preset: "24h",
        from_time: "2026-08-08T00:00:00Z",
        to_time: "2026-08-09T00:00:00Z",
        source: "raw",
        complete: true,
        gaps: [],
      },
      items: [],
      has_more: false,
    }),
  );
  await page.route("**/api/stats/usage-errors**", (route) =>
    fulfill(route, {
      generated_at: "2026-08-09T00:00:00Z",
      coverage: {
        requested_preset: "24h",
        from_time: "2026-08-08T00:00:00Z",
        to_time: "2026-08-09T00:00:00Z",
        source: "raw",
        complete: true,
        gaps: [],
      },
      requests_context: {
        view: "ingress_chains",
        query_context: new URL(route.request().url()).searchParams.get("query_context"),
        final_from_time: "2026-08-08T00:00:00Z",
        final_to_time: "2026-08-09T00:00:00Z",
        base_request_filters: {},
      },
      summary: {
        request_count: 0,
        http_error_count: 0,
        stream_error_count: 0,
        failed_count: 0,
        client_disconnected_count: 0,
        diagnostic_stream_anomaly_count: 0,
      },
      timeline: [],
      http_statuses: [],
      stream_outcomes: [],
      groups: [],
      other: {
        http_statuses: {
          count: 0,
          denominator: 0,
          percentage: null,
          request_filters: null,
        },
        stream_outcomes: {
          count: 0,
          denominator: 0,
          percentage: null,
          request_filters: null,
        },
        groups: {
          count: 0,
          denominator: 0,
          percentage: null,
          request_filters: null,
        },
      },
    }),
  );
  await page.route("**/api/loadbalance/current-state**", (route) =>
    fulfill(route, {
      generated_at: "2026-08-09T00:00:00Z",
      scope: "process",
      instance_id: "narrow",
      configuration_revision: "1",
      completeness: {
        state: "no_config",
        complete: true,
        configured_target_count: 0,
        observed_target_count: 0,
        unobserved_target_count: 0,
        observed_subset_counts: null,
      },
      items: [],
      has_more: false,
      next_cursor: null,
    }),
  );
  await page.route("**/api/loadbalance/events/query-context**", (route) =>
    fulfill(route, {
      query_context: "narrow-events-context",
      requested_preset: "24h",
      event_bounds: {
        from_time: "2026-08-08T00:00:00Z",
        to_time: "2026-08-09T00:00:00Z",
      },
      coverage: { complete: true, gaps: [] },
      source_status: {
        delivery: "best_effort",
        transition_ledger_complete: false,
        dropped_event_count: null,
      },
      generated_at: "2026-08-09T00:00:00Z",
    }),
  );
  await page.route("**/api/loadbalance/events**", (route) =>
    fulfill(route, {
      items: [],
      has_more: false,
      next_cursor: null,
      coverage: { complete: true, gaps: [] },
    }),
  );
}

test.beforeEach(async ({ page }) => {
  await installObserveRoutes(page);
});

test("narrow 390x844 observe page has no horizontal overflow and all tabs reachable by keyboard", async ({
  page,
}) => {
  await page.setViewportSize(NARROW_VIEWPORT);
  await page.goto("/observe");
  await expect(page.getByTestId("observe-page")).toBeVisible();

  const noHorizontalOverflow = await page.evaluate(() => {
    const root = document.documentElement;
    return root.scrollWidth <= root.clientWidth + 1;
  });
  expect(noHorizontalOverflow).toBe(true);
  await expectScrollingTablesStayNavigable(page);

  const analysisScopes = page
    .getByRole("radiogroup", { name: "分析单位" })
    .getByRole("radio");
  await expect(analysisScopes).toHaveCount(3);
  await analysisScopes.nth(0).focus();
  await page.keyboard.press("ArrowRight");
  await expect(analysisScopes.nth(1)).toBeFocused();
  await page.keyboard.press("Space");
  await expect(analysisScopes.nth(1)).toBeChecked();
  await expect(page).toHaveURL(/scope=final_execution/);
  const chart = page.getByTestId("observe-main-chart");
  await chart.getByRole("radio", { name: "表", exact: true }).focus();
  await page.keyboard.press("Enter");
  await expect(chart.getByRole("table")).toBeVisible();

  // Keyboard: every tab trigger is focusable and arrow-key navigable.
  const tabs = page.getByRole("tab");
  const count = await tabs.count();
  expect(count).toBeGreaterThanOrEqual(3);
  await tabs.nth(0).focus();
  await expect(tabs.nth(0)).toBeFocused();
  for (let index = 1; index < count; index++) {
    await page.keyboard.press("ArrowRight");
    await expect(tabs.nth(index)).toBeFocused();
  }

  // The Terminal Target basis is a metrics scope switch, so it is the same
  // segmented control as every other one — never tabs — and it carries the
  // visible label the group is named by.
  await expect(page.getByText("模型服务统计方式")).toBeVisible();
  const terminalScopes = page
    .getByRole("radiogroup", { name: "模型服务统计方式" })
    .getByRole("radio");
  await expect(terminalScopes).toHaveCount(2);
  await terminalScopes.nth(0).focus();
  await page.keyboard.press("ArrowRight");
  await expect(terminalScopes.nth(1)).toBeFocused();
  await page.keyboard.press("Space");
  await expect(terminalScopes.nth(1)).toBeChecked();
});

const INGRESS_METRICS = [
  "请求数",
  "错误",
  "首字耗时",
  "输出速率",
  "令牌",
  "缓存读取",
];

test("narrow 390x844 observe main chart exposes keyboard-operable ingress metrics", async ({
  page,
}) => {
  await page.setViewportSize(NARROW_VIEWPORT);
  await page.goto("/observe?tab=trend");
  const chart = page.getByTestId("observe-main-chart");
  await expect(chart).toBeVisible();

  const noHorizontalOverflow = await page.evaluate(() => {
    const root = document.documentElement;
    return root.scrollWidth <= root.clientWidth + 1;
  });
  expect(noHorizontalOverflow).toBe(true);
  await expectScrollingTablesStayNavigable(page);

  // Other scopes' metrics stay visible but disabled.
  const metricGroup = chart.getByRole("radiogroup", { name: "指标" });
  const metrics = metricGroup.getByRole("radio", { disabled: false });
  await expect(metrics).toHaveText(INGRESS_METRICS);
  await expect(metrics.nth(0)).toBeChecked();

  // Roving tabindex moves focus with the arrow keys; selection follows with
  // Space, so the whole switcher is reachable without a pointer.
  await metrics.nth(0).focus();
  await expect(metrics.nth(0)).toBeFocused();
  await page.keyboard.press("ArrowRight");
  await expect(metrics.nth(1)).toBeFocused();
  await page.keyboard.press("Space");
  await expect(metrics.nth(1)).toBeChecked();
  await expect(metrics.nth(0)).not.toBeChecked();

  // The chart/table switch is its own keyboard-operable group.
  const viewSwitcher = chart.getByRole("radiogroup", { name: "图表或数据表" });
  await viewSwitcher.getByRole("radio", { name: "表" }).focus();
  await page.keyboard.press("Enter");
  await expect(chart.getByRole("table")).toBeVisible();
});

for (const deepLinkedMetric of ["output_rate", "cache_read_share"]) {
  test(`deep link /observe?tab=trend&metric=${deepLinkedMetric} selects the matching metric`, async ({
    page,
  }) => {
    await page.setViewportSize(NARROW_VIEWPORT);
    await page.goto(`/observe?tab=trend&metric=${deepLinkedMetric}`);
    const chart = page.getByTestId("observe-main-chart");
    await expect(chart).toBeVisible();
    const expected =
      deepLinkedMetric === "output_rate" ? "输出速率" : "缓存读取";
    await expect(chart.getByRole("radio", { name: expected })).toBeChecked();
  });
}

test("narrow 390x844 request logs table keeps identity column reachable without horizontal page scroll", async ({
  page,
}) => {
  await page.setViewportSize(NARROW_VIEWPORT);
  await page.goto("/observe/requests?view=attempts");
  const table = page.getByTestId("request-logs-table");
  await expect(table).toBeVisible();
  const noPageOverflow = await page.evaluate(() => {
    const root = document.documentElement;
    return root.scrollWidth <= root.clientWidth + 1;
  });
  expect(noPageOverflow).toBe(true);
  // Identity column header remains visible in the scroll container.
  await expect(page.getByText("状态", { exact: true }).first()).toBeVisible();
});

test("narrow ingress attempt chain scrolls inside its inset without widening the page", async ({
  page,
}) => {
  await page.setViewportSize(NARROW_VIEWPORT);
  await page.goto("/observe/requests?view=ingress_chains");
  await expect(page.getByTestId("request-mobile-summary")).toBeVisible();
  // Narrow browsing starts with summaries; the complete chain table remains explicit.
  await page.getByRole("button", { name: "展开完整请求列表", exact: true }).click();
  const summary = page.getByTestId("chain-summary-ingress-101");
  await expect(summary).toBeVisible();
  await summary.getByRole("button", { expanded: false }).click();

  const insetScroller = page
    .getByTestId("chain-ingress-101")
    .locator("div.overflow-x-auto")
    .first();
  await expect(insetScroller).toBeVisible();
  expect(
    await insetScroller.evaluate(
      (element) => element.scrollWidth > element.clientWidth,
    ),
  ).toBe(true);
  expect(
    await page.evaluate(
      () =>
        document.documentElement.scrollWidth <=
        document.documentElement.clientWidth + 1,
    ),
  ).toBe(true);
  await page.getByTestId("chain-open-detail-ingress-101").click();
  await expect(page.getByRole("dialog")).toBeVisible();
});

test("reduced motion preference does not break observe page rendering", async ({
  page,
}) => {
  await page.setViewportSize(NARROW_VIEWPORT);
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.goto("/observe");
  await expect(page.getByTestId("observe-page")).toBeVisible();
  const reduced = await page.evaluate(
    () => matchMedia("(prefers-reduced-motion: reduce)").matches,
  );
  expect(reduced).toBe(true);
  await page.screenshot({
    path: "artifacts/evidence/observe-390-reduced-motion.png",
    fullPage: true,
  });
});

test("narrow viewport visual evidence captures", async ({ page }) => {
  await page.setViewportSize(NARROW_VIEWPORT);
  await page.goto("/observe");
  await expect(page.getByTestId("observe-page")).toBeVisible();
  await page.screenshot({
    path: "artifacts/evidence/observe-390-overview.png",
    fullPage: true,
  });

  // Routing health is its own page now, not the dashboard's third tab.
  await page.goto("/observe/routing-health");
  await expect(page.getByTestId("routing-health-page")).toBeVisible();
  await page.screenshot({
    path: "artifacts/evidence/observe-390-events.png",
    fullPage: true,
  });

  await page.goto("/observe/requests?view=attempts");
  await expect(page.getByTestId("request-logs-table")).toBeVisible();
  await page.screenshot({
    path: "artifacts/evidence/requests-390-list.png",
    fullPage: true,
  });
});

test("connection dialog visual evidence at 1440x900 and 390x844", async ({
  page,
}) => {
  const browserErrors: string[] = [];
  page.on("pageerror", (error) => browserErrors.push(`${error.name}: ${error.message}`));
  page.on("console", (message) => {
    if (message.type() === "error") browserErrors.push(message.text());
  });
  const timestamp = "2026-08-08T12:00:00Z";
  const strategy = {
    id: 11,
    profile_id: 1,
    name: "Default fill-first routing",
    legacy_strategy_type: "fill-first",
    failure_status_codes: [429, 500],
    reroute_status_codes: [400],
    ban_mode: "off",
    retry_base_delay_ms: 1000,
    retry_backoff_multiplier: 2,
    retry_jitter_ratio: 0.2,
    retry_max_delay_ms: 8000,
    cycle_retry_attempt_limit: 3,
    ban_cumulative_retry_attempt_threshold: 0,
    ban_duration_seconds: 0,
    attached_model_count: 0,
    created_at: timestamp,
    updated_at: timestamp,
  };
  const endpoint = {
    id: 1,
    profile_id: 1,
    name: "OpenRouter",
    base_url: "https://openrouter.example.test/v1",
    has_api_key: true,
    masked_api_key: "sk-…abcd",
    position: 0,
    created_at: timestamp,
    updated_at: timestamp,
  };
  const connection = {
    id: 1,
    profile_id: 1,
    model_config_id: 5,
    api_family: "openai",
    endpoint_id: 1,
    endpoint,
    is_active: true,
    priority: 0,
    name: "OpenRouter Primary",
    auth_type: "openai",
    custom_headers: null,
    custom_request_parameters: null,
    openai_text_capability: "dual_native",
    pricing_template_id: null,
    qps_limit: null,
    max_in_flight_non_stream: null,
    max_in_flight_stream: null,
    pricing_template: null,
    created_at: timestamp,
    updated_at: timestamp,
  };
  const modelDetail = {
    id: 5,
    profile_id: 1,
    api_family: "openai",
    model_id: "router-model",
    display_name: "Router Model",
    openai_accepted_format: "dual_native",
    openai_image_operations: null,
    direct_request_enabled: true,
    incoming_model_target_count: 0,
    configuration_warnings: [],
    loadbalance_strategy_id: 11,
    loadbalance_strategy: strategy,
    access_targets: [
      {
        id: 101,
        target_type: "connection",
        target_model_id: null,
        connection_id: connection.id,
        terminal_target_id: connection.id,
        position: 0,
        is_enabled: true,
        target_model: null,
        connection,
        terminal_target: connection,
        created_at: timestamp,
        updated_at: timestamp,
      },
    ],
    is_enabled: true,
    created_at: timestamp,
    updated_at: timestamp,
  };
  await page.route("**/*", async (route) => {
    const request = route.request();
    const pathname = new URL(request.url()).pathname;
    if (!pathname.startsWith("/api/")) {
      return route.continue();
    }
    const fulfillJson = (body: unknown, status = 200) =>
      route.fulfill({
        status,
        contentType: "application/json",
        body: JSON.stringify(body),
      });
    if (pathname === "/api/auth/status")
      return fulfillJson({
        state: "disabled",
        transition_state: null,
        login_available: false,
        effective_generation: "1",
        retry_after_seconds: null,
      });
    if (pathname === "/api/settings/costing")
      return fulfillJson({
        report_currency_code: "USD",
        report_currency_symbol: "$",
        endpoint_fx_mappings: [],
        timezone_preference: null,
      });
    if (pathname === "/api/settings/timezone")
      return fulfillJson({ timezone_preference: "UTC" });
    if (pathname === "/api/pricing-templates") return fulfillJson([]);
    if (pathname === "/api/loadbalance/strategies")
      return fulfillJson([strategy]);
    if (pathname === "/api/endpoints") return fulfillJson([endpoint]);
    if (pathname === "/api/endpoints/connections")
      return fulfillJson({
        items: [{ id: 1, endpoint_id: 1, name: "OpenRouter" }],
      });
    if (pathname === "/api/models/5/connections")
      return fulfillJson([connection]);
    if (pathname === "/api/models/5/targets")
      return fulfillJson(modelDetail.access_targets);
    if (pathname === "/api/loadbalance/current-state")
      return fulfillJson({
        generated_at: timestamp,
        scope: "process",
        instance_id: "connection-dialog-instance",
        configuration_revision: "1",
        completeness: {
          state: "unobserved",
          complete: false,
          configured_target_count: 1,
          observed_target_count: 0,
          unobserved_target_count: 1,
          observed_subset_counts: {},
        },
        items: [{
          model: { model_config_id: 5, id: "router-model", label: "Router Model", configured: true },
          endpoint: { id: 1, label: "OpenRouter", configured: true },
          terminal_target: { id: 1, label: "OpenRouter Primary", configured: true },
          observation_state: "unobserved",
          state: null,
          available: null,
          cycle_retry_attempts: null,
          cumulative_retry_attempts: null,
          next_retry_at: null,
          last_retry_delay_ms: null,
          ban_mode: null,
          banned_until_at: null,
          last_failure_kind: null,
          last_success_at: null,
          last_success_response_headers_latency_ms: null,
          in_flight_stream: null,
          in_flight_non_stream: null,
          qps_window_started_at: null,
          qps_window_request_count: null,
          created_at: null,
          updated_at: null,
          routing_schedule: { configured: false, timezone: "", open: null, unresolved: false, next_open_at: null, next_open_at_known: false },
        }],
        has_more: false,
        next_cursor: null,
      } satisfies GlobalCurrentStateResponse);
    if (pathname === "/api/stats/models/metrics")
      return fulfillJson(emptyModelMetrics(request.postDataJSON().model_ids));
    if (pathname === "/api/models/5/catalog" && request.method() === "GET")
      return fulfillJson(createUnboundModelsDevCatalog());
    if (pathname === "/api/models/5/pi" && request.method() === "GET")
      return fulfillJson(
        createUnavailablePiModelRead({
          modelConfigId: 5,
          modelId: "router-model",
        }),
      );
    if (pathname === "/api/models/5" && request.method() === "GET")
      return fulfillJson(modelDetail);
    if (pathname === "/api/models" && request.method() === "GET")
      return fulfillJson([modelDetail]);
    if (pathname.startsWith("/api/models/5/routing-diagnostics"))
      return fulfillJson({
        model_config_id: 5,
        openai_accepted_format: "dual_native",
        strategy: { id: 11, type: "fill-first" },
        accepted_operations: ["openai.chat_completions"],
        targets: [],
        operation_routes: [],
        configuration_warnings: [],
      });
    throw new Error(`Unhandled API request: ${request.method()} ${pathname}`);
  });

  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto("/models/5");
  await expect(
    page.getByRole("heading", { name: "Router Model" }),
  ).toBeVisible();
  await page.getByRole("button", { name: "编辑 OpenRouter Primary" }).click();
  const dialog = page.getByRole("dialog", { name: /编辑服务连接/ });
  await expect(dialog).toBeVisible();
  await page.screenshot({
    path: "artifacts/evidence/connection-dialog-1440.png",
  });

  await page.setViewportSize({ width: 390, height: 844 });
  await expect(dialog).toBeVisible();
  const noHorizontalOverflow = await page.evaluate(() => {
    const root = document.documentElement;
    return root.scrollWidth <= root.clientWidth + 1;
  });
  expect(noHorizontalOverflow).toBe(true);
  await expectScrollingTablesStayNavigable(page);
  await page.screenshot({
    path: "artifacts/evidence/connection-dialog-390.png",
  });
  expect(browserErrors, "Connection editing must not hide failed fixture reads").toEqual([]);
});

/**
 * Entry-model list at 390×844: the exit-mapping cell, scope switch, and
 * identity filter stay scannable and keyboard operable, and long identities
 * keep their full value in a tooltip (docs/design.md Tables + Honesty rules) rather
 * than widening the page.
 */
test("narrow 390x844 entry-model list keeps scope switch keyboard operable and long identities fully hinted", async ({
  page,
}) => {
  const timestamp = "2026-08-08T12:00:00Z";
  const strategy = {
    id: 11,
    profile_id: 1,
    name: "Default fill-first routing",
    legacy_strategy_type: "fill-first",
    failure_status_codes: [429, 500],
    reroute_status_codes: [400],
    ban_mode: "off",
    retry_base_delay_ms: 1000,
    retry_backoff_multiplier: 2,
    retry_jitter_ratio: 0.2,
    retry_max_delay_ms: 8000,
    cycle_retry_attempt_limit: 3,
    ban_cumulative_retry_attempt_threshold: 0,
    ban_duration_seconds: 0,
    attached_model_count: 0,
    created_at: timestamp,
    updated_at: timestamp,
  };
  // One connection object projected into both wire keys — the backend fills
  // connection and terminal_target from the same struct, and terminal_target
  // carries the persisted upstream identity.
  const longUpstreamModelId =
    "provider/very-long-upstream-model-identifier-0123456789-abcdefghij";
  const terminalTarget = {
    id: 311,
    profile_id: 1,
    api_family: "openai",
    endpoint_id: 1,
    endpoint: {
      id: 1,
      name: "OpenAI Primary",
      base_url: "https://api.openai.com/v1",
    },
    is_active: true,
    priority: 0,
    name: "conn-311",
    auth_type: null,
    upstream_model_id: longUpstreamModelId,
    custom_headers: null,
    openai_text_capability: "dual_native",
    openai_image_capability: null,
    pricing_template_id: null,
    qps_limit: null,
    max_in_flight_non_stream: null,
    max_in_flight_stream: null,
    created_at: timestamp,
    updated_at: timestamp,
  };
  const modelListItem = {
    id: 1,
    profile_id: 1,
    api_family: "openai",
    model_id: "entry-model-a",
    display_name: "Entry Model A",
    openai_accepted_format: "dual_native",
    openai_image_operations: null,
    direct_request_enabled: true,
    incoming_model_target_count: 0,
    configuration_warnings: [],
    loadbalance_strategy_id: 11,
    loadbalance_strategy: strategy,
    access_targets: [
      {
        id: 301,
        target_type: "connection",
        target_model_id: null,
        connection_id: 311,
        terminal_target_id: 311,
        position: 0,
        is_enabled: true,
        target_model: null,
        connection: terminalTarget,
        terminal_target: terminalTarget,
        created_at: timestamp,
        updated_at: timestamp,
      },
    ],
    is_enabled: true,
    connection_count: 1,
    active_connection_count: 1,
    health_success_rate: null,
    health_total_requests: 0,
    routing_summary: {
      enabled_access_target_count: 1,
      total_access_target_count: 1,
      openai_mode: "dual_native",
      coverage: "full",
      operation_groups: [],
      single_truncated_access_target_ids: [],
      warning_codes: [],
    },
    created_at: timestamp,
    updated_at: timestamp,
  };
  await page.route("**/*", async (route) => {
    const request = route.request();
    const pathname = new URL(request.url()).pathname;
    if (!pathname.startsWith("/api/")) {
      return route.continue();
    }
    const fulfillJson = (body: unknown, status = 200) =>
      route.fulfill({
        status,
        contentType: "application/json",
        body: JSON.stringify(body),
      });
    if (pathname === "/api/auth/status")
      return fulfillJson({
        state: "disabled",
        transition_state: null,
        login_available: false,
        effective_generation: "1",
        retry_after_seconds: null,
      });
    if (pathname === "/api/settings/costing")
      return fulfillJson({
        report_currency_code: "USD",
        report_currency_symbol: "$",
        endpoint_fx_mappings: [],
        timezone_preference: null,
      });
    if (pathname === "/api/settings/timezone")
      return fulfillJson({ timezone_preference: "UTC" });
    if (pathname === "/api/models" && request.method() === "GET")
      return fulfillJson([modelListItem]);
    if (pathname === "/api/endpoints") return fulfillJson([]);
    if (pathname === "/api/pricing-templates") return fulfillJson([]);
    if (pathname === "/api/loadbalance/strategies")
      return fulfillJson([strategy]);
    if (pathname === "/api/stats/models/metrics")
      return fulfillJson(emptyModelMetrics(request.postDataJSON().model_ids));
    return fulfillJson({});
  });

  await page.setViewportSize(NARROW_VIEWPORT);
  await page.goto("/route/models");
  await expect(page.getByTestId("models-feature-page")).toBeVisible();

  // The page stays scannable without horizontal page scroll; the table shell
  // owns its own scroll instead of widening the document.
  const noHorizontalOverflow = await page.evaluate(() => {
    const root = document.documentElement;
    return root.scrollWidth <= root.clientWidth + 1;
  });
  expect(noHorizontalOverflow).toBe(true);
  await expectScrollingTablesStayNavigable(page);

  // Scope switch: keyboard operable single-select segmented control whose
  // selection round-trips through the scope URL.
  const scopeRadios = page
    .getByRole("radiogroup", { name: "统计口径" })
    .getByRole("radio");
  await expect(scopeRadios).toHaveCount(3);
  await scopeRadios.nth(0).focus();
  await page.keyboard.press("ArrowRight");
  await expect(scopeRadios.nth(1)).toBeFocused();
  await page.keyboard.press("Space");
  await expect(scopeRadios.nth(1)).toBeChecked();
  await expect(page).toHaveURL(/scope=final_execution/);

  const inventoryRadios = page
    .getByRole("radiogroup", { name: "模型视图" })
    .getByRole("radio");
  await inventoryRadios.nth(0).focus();
  await page.keyboard.press("ArrowRight");
  await expect(inventoryRadios.nth(1)).toBeFocused();
  await page.keyboard.press("Space");
  await expect(page).toHaveURL(/view=model_targets/);
  await inventoryRadios.nth(0).click();

  // Long upstream identity: the visible cell truncates, the full value stays
  // in the tooltip, and the wrapping detail link is keyboard reachable.
  // 链接的可访问名称就是单元格里那几行出口文本本身，末尾跟一句 sr-only 的去向说明
  // ——整格 aria-label 会把出口文本从读屏里整段抹掉，所以这里按去向说明定位。
  const exitLink = page
    .getByRole("link", { name: /，打开模型详情$/ })
    .first();
  await expect(exitLink).toBeVisible();
  await exitLink.focus();
  await expect(exitLink).toBeFocused();
  // The visible text truncates, so the full value lives in the tooltip. Scope
  // to the mono value span: it is the one that truncates.
  const upstreamValue = page.locator(
    `span.font-mono[title="${longUpstreamModelId}"]`,
  );
  await expect(upstreamValue).toHaveAttribute("title", longUpstreamModelId);
  // Truncation is load-bearing, not decorative: the visible span is narrower
  // than the same text measured unwrapped offscreen, while the document
  // itself never grows (asserted above).
  const truncation = await upstreamValue.evaluate((element, value) => {
    const probe = document.createElement("span");
    const style = getComputedStyle(element);
    probe.style.font = style.font;
    probe.style.whiteSpace = "nowrap";
    probe.style.position = "absolute";
    probe.style.visibility = "hidden";
    probe.textContent = value;
    document.body.appendChild(probe);
    const natural = probe.getBoundingClientRect().width;
    probe.remove();
    return element.clientWidth < natural;
  }, longUpstreamModelId);
  // At 390px the full identity cannot fit, so the cell must be the truncating
  // one — proving the tooltip is load-bearing, not decorative.
  expect(truncation).toBe(true);
});

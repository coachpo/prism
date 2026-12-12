// The error surface and a genuine empty table are mutually exclusive.
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  Outlet,
  RouterProvider,
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
} from "@tanstack/react-router";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { toast } from "sonner";

import { TooltipProvider } from "@/components/ui/tooltip";
import { LocaleProvider } from "@/i18n/LocaleProvider";
import { getStaticMessages } from "@/i18n/staticMessages";
import { ApiError } from "@/lib/api/request";
import type {
  QueryCoverage,
  RequestLogListItem,
  RequestLogListResponse,
} from "@/lib/types";
import type {
  ChainResponse,
  RequestLogChainRow,
} from "@/lib/types/request-logs";
import { RequestLogsPage } from "@/pages/RequestLogsPage";

const listRequests =
  vi.fn<(params?: unknown) => Promise<RequestLogListResponse>>();
const listChains = vi.fn<(params?: unknown) => Promise<unknown>>();
const requestDetail = vi.fn<(requestId: string) => Promise<never>>();

vi.mock("sonner", () => ({ toast: { info: vi.fn() } }));

vi.mock("@/lib/api", () => ({
  api: {
    stats: {
      requests: (params?: unknown) => listRequests(params),
      chains: (params?: unknown) => listChains(params),
      proxyApiKeyFilterOptions: () =>
        Promise.resolve({ items: [], selected: null }),
      requestDetail: (requestId: string) => requestDetail(requestId),
      exportCsv: () =>
        Promise.reject(new Error("export is not exercised here")),
    },
    settings: {
      costing: { get: () => Promise.resolve({ timezone_preference: "UTC" }) },
    },
  },
}));

class ResizeObserverStub {
  observe() {}
  unobserve() {}
  disconnect() {}
}

const messages = getStaticMessages().requestLogs;
const tableMessages = getStaticMessages().operationalTable;
const honesty = getStaticMessages().honesty;

function coverage(): QueryCoverage {
  return {
    requested_from_time: "2026-08-12T00:00:00Z",
    requested_to_time: "2026-08-13T00:00:00Z",
    effective_from_time: "2026-08-12T00:00:00Z",
    effective_to_time: "2026-08-13T00:00:00Z",
    complete: true,
    gaps: [],
    state: "known",
    source_revision: "rev-1",
  };
}

function listResponse(items: RequestLogListItem[]): RequestLogListResponse {
  return {
    items,
    total: items.length,
    total_is_exact: true,
    has_more: false,
    limit: 50,
    offset: 0,
    filter_options: {
      endpoints: [],
      ingress_models: [],
      clients: [],
      attempt_target_models: [],
    },
    coverage: coverage(),
    caliber: {},
    dataset_coverage: {},
    samples: {},
  };
}

function row(requestLogId: string): RequestLogListItem {
  return {
    request_log_id: requestLogId,
    row_kind: "upstream",
    ingress_request_id: `ingress-${requestLogId}`,
    attempt_number: 1,
    attempt_trigger: "initial",
    attempt_result: "completed",
    is_winner: true,
    created_at: "2026-08-12T12:00:00Z",
    ingress_model_id: "gpt-4o",
    model_label: "gpt-4o",
    attempt_target_model_id: "gpt-4o",
    upstream_model_id: null,
    attempt_target_model_label: "gpt-4o",
    caller_client_display: null,
    upstream_client_display: null,
    user_agent_overridden: false,
    api_family: "openai",
    endpoint_id: 1,
    endpoint_label: "Primary",
    terminal_target_id: 1,
    terminal_target_label: "Primary target",
    terminal_target_configured: true,
    terminal_target_owner_model_id: null,
    upstream_status_code: 200,
    gateway_status_code: null,
    legacy_status_code: null,
    attempt_duration_ms: 900,
    legacy_duration_ms: null,
    ttft_ms: 200,
    completion_duration_ms: 700,
    output_rate_tps: null,
    output_rate_state: "unknown",
    output_rate_reason: null,
    is_stream: false,
    stream_outcome: "not_streaming",
    stream_error_kind: null,
    error_source: null,
    error_code: null,
    failure_stage: null,
    failure_detail_preview: null,
    failure_detail_source: "error_detail",
    failure_detail_preview_truncated: false,
    failure_detail_redacted: false,
    reasoning_effort: null,
    output_tokens: 12,
    total_tokens: 30,
    total_cost_user_currency_micros: 1000,
    pricing_status: "priced",
    pricing_resolution_kind: null,
    pricing_evidence_trust: "trusted",
    unpriced_reason: null,
    pricing_template_kind: "standard",
    pricing_selection_state: "selected",
    pricing_card_role: "standard",
    pricing_selector_threshold_tokens: null,
    pricing_selector_basis_tokens: null,
    report_currency_symbol: "$",
    proxy_api_key_id: null,
    proxy_api_key_name_snapshot: null,
    proxy_api_key_attribution_state: "unknown",
    proxy_api_key_auth_enforced_at_request: null,
  };
}

function chainRow(
  requestLogId: string,
  attemptNumber: number,
): RequestLogChainRow {
  return {
    request_log_id: requestLogId,
    row_kind: "upstream",
    ingress_request_id: "ingress-row-pages",
    attempt_number: attemptNumber,
    attempt_trigger: attemptNumber === 1 ? "initial" : "failover",
    attempt_result: "completed",
    is_winner: attemptNumber === 2,
    attempt_duration_ms: 100,
    legacy_duration_ms: null,
    upstream_status_code: 200,
    gateway_status_code: null,
    legacy_status_code: null,
    error_source: null,
    error_code: null,
    failure_stage: null,
    failure_detail_preview: null,
    failure_detail_source: "error_detail",
    failure_detail_preview_truncated: false,
    failure_detail_redacted: false,
    failure_detail_persistence_truncated: false,
    stream_outcome: "not_streaming",
    stream_error_kind: null,
    ingress_model_id: "gpt-4o",
    attempt_target_model_id: "gpt-4o",
    upstream_model_id: null,
    attempt_target_model_label: "gpt-4o",
    endpoint_id: 1,
    terminal_target_id: 1,
    terminal_target_label: "Primary target",
    terminal_target_configured: true,
    terminal_target_owner_model_id: "gpt-4o",
    total_tokens: 30,
    total_cost_user_currency_micros: 1000,
    pricing_status: "priced",
    unpriced_reason: null,
    pricing_resolution_kind: null,
    pricing_evidence_trust: "trusted",
    pricing_template_kind: "standard",
    pricing_selection_state: "selected",
    pricing_card_role: "standard",
    pricing_selector_threshold_tokens: null,
    pricing_selector_basis_tokens: null,
    created_at: `2026-08-12T12:00:0${attemptNumber}Z`,
  };
}

function chainResponse(
  row: RequestLogChainRow,
  pageComplete: boolean,
  nextRowCursor: string | null,
): ChainResponse {
  return {
    view: "ingress_chains",
    query_context: null,
    source_ingress_total: 1,
    retained_ingress_total: 1,
    retained_upstream_attempt_total: 2,
    retained_request_log_row_total: 2,
    legacy_unknown_row_total: 0,
    page_ingress_count: 1,
    page_upstream_attempt_count: 2,
    page_request_log_row_count: 2,
    filter_options: {
      endpoints: [],
      ingress_models: [],
      clients: [],
      attempt_target_models: [],
    },
    items: [
      {
        ingress_request_id: "ingress-row-pages",
        started_at: null,
        completed_at: null,
        elapsed_ms: null,
        elapsed_evidence_state: "unavailable",
        finalized_evidence_state: "unavailable",
        finalized_summary: null,
        expected_attempt_count: null,
        expected_request_log_row_count: null,
        retained_upstream_attempt_count: 2,
        retained_request_log_row_count: 2,
        legacy_unknown_row_count: 0,
        chain_complete: null,
        same_target_retry_occurred: false,
        hedge_occurred: false,
        failover_occurred: true,
        routing_evidence_complete: null,
        retained_rows_loaded_count: 1,
        retained_rows_page_complete: pageComplete,
        retained_row_count: 2,
        matched_row_count: 0,
        next_row_cursor: nextRowCursor,
        retained_rows: [row],
      },
    ],
    has_more_chains: false,
    next_chain_cursor: null,
    caliber: {},
    dataset_coverage: {},
    samples: {},
  };
}

function outerChainResponse(
  ingressRequestId: string,
  requestLogId: string,
  retainedIngressTotal: number,
  nextChainCursor: string | null,
): ChainResponse {
  const response = chainResponse(chainRow(requestLogId, 1), true, null);
  const item = response.items[0];
  return {
    ...response,
    retained_ingress_total: retainedIngressTotal,
    has_more_chains: nextChainCursor !== null,
    next_chain_cursor: nextChainCursor,
    items: [
      {
        ...item,
        ingress_request_id: ingressRequestId,
        retained_rows: item.retained_rows.map((row) => ({
          ...row,
          ingress_request_id: ingressRequestId,
        })),
      },
    ],
  };
}

function renderRequestLogsPage(search = "?view=attempts") {
  const rootRoute = createRootRoute({ component: () => <Outlet /> });
  const requestsRoute = createRoute({
    getParentRoute: () => rootRoute,
    path: "/observe/requests",
    component: RequestLogsPage,
  });
  const router = createRouter({
    routeTree: rootRoute.addChildren([requestsRoute]),
    history: createMemoryHistory({
      initialEntries: [`/observe/requests${search}`],
    }),
  });
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });

  // 口径提示与纯图标按钮走共享 Tooltip，应用根部已经提供 Provider。
  return render(
    <QueryClientProvider client={queryClient}>
      <TooltipProvider>
        <LocaleProvider>
          <RouterProvider router={router} />
        </LocaleProvider>
      </TooltipProvider>
    </QueryClientProvider>,
  );
}

describe("request-log list read failure", () => {
  beforeEach(() => {
    globalThis.ResizeObserver ??= ResizeObserverStub as never;
    window.localStorage.clear();
    listRequests.mockReset();
    listChains.mockReset();
    requestDetail.mockReset();
    vi.mocked(toast.info).mockClear();
    requestDetail.mockRejectedValue(new Error("detail is not exercised here"));
  });

  it("replaces the table with a failure surface instead of an empty result", async () => {
    listRequests.mockRejectedValue(new ApiError("请求失败", 422, null));

    renderRequestLogsPage();

    const failure = await screen.findByTestId(
      "request-logs-load-error",
      undefined,
      { timeout: 3000 },
    );
    expect(failure).toHaveTextContent(messages.loadFailed);
    expect(failure).toHaveTextContent(honesty.readFailedDescription);

    // The four situations must stay distinguishable: nothing here may claim a
    // real zero or a real empty result set.
    expect(screen.queryByTestId("request-logs-table")).not.toBeInTheDocument();
    expect(
      screen.queryByText(messages.noRequestLogsMatchSlice),
    ).not.toBeInTheDocument();
    expect(
      screen.queryByText(messages.totalRowsSummary("0")),
    ).not.toBeInTheDocument();
    expect(screen.queryByText(messages.zeroResults)).not.toBeInTheDocument();
    // 计数只在表卡头与分页行各一处；切换器旁边只说口径，不再报一个数。
    expect(screen.getByText(messages.viewBasisAttempts)).toBeInTheDocument();
  });

  it("retries the read from the failure surface", async () => {
    const user = userEvent.setup();
    listRequests.mockRejectedValueOnce(new ApiError("请求失败", 422, null));
    listRequests.mockResolvedValue(listResponse([row("101")]));

    renderRequestLogsPage();

    await screen.findByTestId("request-logs-load-error", undefined, {
      timeout: 3000,
    });
    await user.click(
      screen.getByRole("button", { name: getStaticMessages().common.retry }),
    );

    expect(
      await screen.findByTestId("request-log-row-101"),
    ).toBeInTheDocument();
    expect(
      screen.queryByTestId("request-logs-load-error"),
    ).not.toBeInTheDocument();
  });

  it("states no chain counts when the landing view's read fails", async () => {
    listChains.mockRejectedValue(new ApiError("请求失败", 422, null));

    renderRequestLogsPage("?view=ingress_chains");

    await screen.findByTestId("request-logs-load-error", undefined, {
      timeout: 3000,
    });
    expect(
      screen.queryByTestId("ingress-chains-table"),
    ).not.toBeInTheDocument();
    expect(screen.queryByTestId("chain-page-counts")).not.toBeInTheDocument();
    expect(
      screen.queryByText(messages.chainCounts("0", "0", "0")),
    ).not.toBeInTheDocument();
    expect(screen.queryByText(messages.chainEmpty)).not.toBeInTheDocument();
  });

  it("keeps the empty state for a successful read with no matching rows", async () => {
    listRequests.mockResolvedValue(listResponse([]));

    renderRequestLogsPage();

    expect(
      await screen.findByText(messages.noRequestLogsMatchSlice, undefined, {
        timeout: 3000,
      }),
    ).toBeInTheDocument();
    // 真的读到 0 行仍然是空态：分页行报 0，切换器旁只说口径。
    expect(screen.getByText(messages.zeroResults)).toBeInTheDocument();
    expect(screen.getByText(messages.viewBasisAttempts)).toBeInTheDocument();
    expect(
      screen.queryByText(messages.totalRowsSummary("0")),
    ).not.toBeInTheDocument();
    expect(
      screen.queryByTestId("request-logs-load-error"),
    ).not.toBeInTheDocument();
  });

  it.each([
    ["attempts", ["actual_coverage_unavailable"], false],
    ["ingress_chains", [], false],
    ["ingress_chains", ["retention_deleted"], true],
    ["attempts", ["retention_deleted", "actual_coverage_unavailable"], true],
  ] as const)("explains incomplete %s coverage (%j) without inferring deletion", async (view, reasons, deleted) => {
    const window = coverage();
    window.complete = false;
    window.state = "legacy_unknown";
    window.retention_from_time = window.requested_from_time;
    window.gaps = reasons.map(reason => ({ reason, from_time: window.requested_from_time, to_time: window.requested_to_time }));
    listRequests.mockResolvedValue({ ...listResponse([]), coverage: window });
    listChains.mockResolvedValue({ ...chainResponse(chainRow("101", 1), true, null), items: [], source_coverage: window });

    renderRequestLogsPage(`?view=${view}`);
    await screen.findByText(messages.emptyCoverageClipped, undefined, { timeout: 3000 });
    const text = document.body.textContent!;
    expect(/保留期外|已删除|超出保留范围|保留策略删除/.test(text)).toBe(deleted);
    expect(text.includes("完整性尚未确认")).toBe(!deleted || reasons.length > 1);
  });

  it.each(["attempts", "ingress_chains"])("does not re-label old %s coverage during a window change", async view => {
    const user = userEvent.setup();
    const old = coverage();
    old.complete = false;
    old.gaps = [{ reason: "retention_deleted", from_time: old.requested_from_time, to_time: old.requested_to_time }];
    const next = { ...old, gaps: [{ ...old.gaps[0], reason: "actual_coverage_unavailable" }] };
    const attempts = listResponse([]);
    const chains = { ...chainResponse(chainRow("101", 1), true, null), items: [] };
    let finish!: () => void;
    if (view === "attempts") {
      listRequests.mockResolvedValueOnce({ ...attempts, coverage: old })
        .mockImplementationOnce(() => new Promise(resolve => { finish = () => resolve({ ...attempts, coverage: next }); }));
    } else {
      listChains.mockResolvedValueOnce({ ...chains, source_coverage: old })
        .mockImplementationOnce(() => new Promise(resolve => { finish = () => resolve({ ...chains, source_coverage: next }); }));
    }
    renderRequestLogsPage(`?view=${view}&time_range=30d`);
    const widen = await screen.findByTestId("request-logs-empty-all-time");
    const bar = screen.getByTestId("request-logs-freshness-bar");
    expect(bar).toHaveTextContent(honesty.outsideRetention);
    await user.click(widen);
    await waitFor(() => expect(finish).toBeTypeOf("function"));
    expect(bar).toHaveTextContent(messages.requestLogsAllTime);
    expect(bar).not.toHaveTextContent(/实际窗口|保留期外/);
    expect(screen.queryByText(honesty.outsideRetentionReason)).not.toBeInTheDocument();
    finish();
    await waitFor(() => expect(bar).toHaveTextContent(honesty.coverageUnconfirmed));
    expect(bar).not.toHaveTextContent(honesty.outsideRetention);
  });

  it("labels a failed refresh as stale instead of repainting the retained rows as fresh", async () => {
    const user = userEvent.setup();
    listRequests.mockResolvedValueOnce(listResponse([row("101")]));
    listRequests.mockRejectedValue(new ApiError("请求失败", 422, null));

    renderRequestLogsPage();

    await screen.findByTestId("request-log-row-101", undefined, {
      timeout: 3000,
    });
    await user.click(
      screen.getByRole("button", { name: messages.refreshRequestLogs }),
    );

    await waitFor(() =>
      expect(
        screen.getByTestId("request-logs-stale-badge"),
      ).toBeInTheDocument(),
    );
    expect(screen.getByTestId("request-logs-stale-badge")).toHaveAttribute(
      "title",
      "请求失败",
    );
    expect(screen.getByTestId("request-log-row-101")).toBeInTheDocument();
    expect(
      screen.queryByTestId("request-logs-load-error"),
    ).not.toBeInTheDocument();
  });

  it("shows an empty exact ingress lookup on the retained window it already reads", async () => {
    listChains.mockResolvedValue({
      ...chainResponse(chainRow("101", 1), true, null),
      source_ingress_total: 0,
      retained_ingress_total: 0,
      retained_upstream_attempt_total: 0,
      retained_request_log_row_total: 0,
      page_ingress_count: 0,
      page_upstream_attempt_count: 0,
      page_request_log_row_count: 0,
      items: [],
    });

    renderRequestLogsPage("?view=ingress_chains&ingress_request_id=ingress-missing");

    const emptyState = (
      await screen.findByText(messages.chainEmpty, undefined, { timeout: 3000 })
    ).closest<HTMLElement>('[data-slot="empty"]');
    // 口径、选择器和空态操作必须说同一个窗口：精确查找已读全部保留数据，
    // 再提供「改为全部时间」只是一个什么都不会变的按钮。
    expect(
      screen.getByText((content) =>
        content.startsWith(messages.windowBasis(messages.requestLogsAllTime)),
      ),
    ).toBeInTheDocument();
    expect(screen.getByTestId("request-logs-time-range")).toHaveTextContent(
      messages.requestLogsAllTime,
    );
    expect(
      screen.queryByTestId("request-logs-empty-all-time"),
    ).not.toBeInTheDocument();
    expect(
      within(emptyState!).getByRole("button", {
        name: getStaticMessages().statistics.clearFilters,
      }),
    ).toBeInTheDocument();
  });

  it("replaces a custom window with a preset without losing object filters", async () => {
    HTMLElement.prototype.hasPointerCapture ??= () => false;
    HTMLElement.prototype.scrollIntoView ??= () => {};
    const user = userEvent.setup();
    listRequests.mockResolvedValue(listResponse([]));
    renderRequestLogsPage("?view=attempts&endpoint=3&cursor=100&from_time=2026-08-12T00:00:00Z&to_time=2026-08-13T00:00:00Z");
    const range = await screen.findByTestId("request-logs-time-range");
    await waitFor(() => expect(listRequests).toHaveBeenCalledWith(expect.objectContaining({ time_range: "custom" })));
    expect(range).toHaveTextContent(getStaticMessages().statistics.customRange);
    await user.click(range);
    await user.click(screen.getByRole("option", { name: messages.last7Days }));
    await waitFor(() => expect(listRequests).toHaveBeenLastCalledWith(expect.objectContaining({ time_range: "7d", endpoint_id: ["3"], offset: 0 })));
    expect(listRequests.mock.lastCall![0]).not.toHaveProperty("from_time");
    expect(listRequests.mock.lastCall![0]).not.toHaveProperty("to_time");
  });

  it.each(["empty", "expired"])("lets the operator exit an %s signed window without replaying its filters", async (result) => {
    const user = userEvent.setup();
    if (result === "expired") listRequests.mockRejectedValue(new ApiError("expired", 410, null));
    else listRequests.mockResolvedValue(listResponse([]));
    listChains.mockResolvedValue(outerChainResponse("ordinary", "101", 1, null));
    renderRequestLogsPage("?view=attempts&query_context=signed&final_stream_outcome=upstream_read_error&final_exclude=stream_error_kind,old&cursor=100");
    if (result === "expired") await screen.findByTestId("request-logs-load-error");
    else await screen.findByText(messages.noRequestLogsMatchSlice);
    expect(screen.getByTestId("request-logs-time-range")).toHaveTextContent("错误分析窗口");
    expect(screen.getByTestId("request-logs-freshness-bar")).toHaveTextContent("错误分析窗口");
    expect(screen.queryByTestId("request-logs-empty-all-time")).not.toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "退出分析并清除筛选" }));
    await screen.findByTestId("chain-summary-ordinary");
    expect(listChains.mock.lastCall![0]).toMatchObject({ time_range: "24h", query_context: undefined,
      final_stream_outcome: undefined, final_exclude: undefined, chain_cursor: undefined });
  });

  it.each(["priced", "unpriced"])("clears only shortcuts while preserving %s advanced filters", async (status) => {
    const user = userEvent.setup();
    listRequests.mockResolvedValue(listResponse([]));
    renderRequestLogsPage(`?view=attempts&ingress_final_result=failed&pricing_status=${status}&pricing_card_role=peak&pricing_selection_state=selected&cursor=100`);
    const triage = await screen.findByRole("group", { name: messages.triageLabel });
    await user.click(within(triage).getByRole("button", { name: messages.triageAll }));
    await waitFor(() => expect(listRequests).toHaveBeenCalledWith(expect.objectContaining({ offset: 0 })));
    expect(listRequests.mock.lastCall![0]).toMatchObject({
      pricing_card_role: "peak", pricing_selection_state: "selected", ingress_final_result: undefined,
      pricing_status: status === "unpriced" ? undefined : status,
    });
  });

  it.each([
    [100, "endpoint=3", { endpoint_id: ["3"], time_range: "24h" }, "10,001", "10,002"],
    [300, "query_context=signed&final_exclude=status_code,503", { query_context: "signed", final_exclude: ["status_code", "503"] }, "10,201", "10,202"],
  ] as const)("pages past a capped attempt count at limit %i without changing the cohort", async (limit, search, filters, start, end) => {
    const user = userEvent.setup();
    const count = { total: 10_000, total_is_exact: false, limit };
    const full = Array.from({ length: limit }, (_, index) => row(String(9901 + index)));
    listRequests.mockResolvedValueOnce({ ...listResponse(full), ...count, offset: 9900, has_more: true })
      .mockResolvedValueOnce({ ...listResponse([row("1"), row("2")]), ...count, offset: 9900 + limit });
    renderRequestLogsPage(`?view=attempts&cursor=9900&limit=${limit}&${search}`);
    await screen.findByTestId("request-log-row-9901");
    const next = screen.getByRole("button", { name: tableMessages.nextPage });
    await user.click(next);
    await waitFor(() => expect(listRequests).toHaveBeenCalledTimes(2));
    expect(listRequests.mock.lastCall![0]).toMatchObject({ ...filters, view: "attempts", offset: 9900 + limit, limit });
    expect(await screen.findByText(tableMessages.resultsRangeAtLeast(start, end, "10,000"))).toBeVisible();
    expect(next).toBeDisabled();
    expect(screen.getByRole("button", { name: tableMessages.previousPage })).toBeEnabled();
  });

  it("does not invent a row range for a past-end attempt page", async () => {
    listRequests.mockResolvedValue({ ...listResponse([]), offset: 12000, total: 10000, total_is_exact: false });
    renderRequestLogsPage("?view=attempts&cursor=12000");
    expect(await screen.findByText(tableMessages.totalRowsAtLeast("10,000"))).toBeVisible();
  });

  it("does not append rows from the old snapshot while refreshing the outer page", async () => {
    const user = userEvent.setup();
    let finish!: (page: ChainResponse) => void;
    listChains.mockResolvedValueOnce(chainResponse(chainRow("101", 1), false, "expired"))
      .mockImplementationOnce(() => new Promise(resolve => { finish = resolve; }));
    renderRequestLogsPage("");
    await user.click(await screen.findByRole("button", { name: messages.chainToggleAria("ingress-row-pages") }));
    await user.click(screen.getByRole("button", { name: messages.refreshRequestLogs }));
    expect(screen.getByTestId("chain-rows-more-ingress-row-pages")).toBeDisabled();
    finish(outerChainResponse("new", "201", 1, null));
    expect(await screen.findByTestId("chain-summary-new")).toBeVisible();
    expect(listChains).toHaveBeenCalledTimes(2);
  });

  it("loads the next signed row page and preserves BIGINT request ids", async () => {
    const user = userEvent.setup();
    const firstId = "9007199254740995";
    const secondId = "9007199254740997";
    listChains
      .mockResolvedValueOnce(
        chainResponse(chainRow(firstId, 1), false, "signed-row-cursor"),
      )
      .mockResolvedValueOnce(chainResponse(chainRow(secondId, 2), true, null));

    renderRequestLogsPage("?view=ingress_chains");

    await screen.findByTestId("chain-summary-ingress-row-pages", undefined, {
      timeout: 3000,
    });
    await user.click(
      screen.getByRole("button", {
        name: messages.chainToggleAria("ingress-row-pages"),
      }),
    );
    expect(screen.getByTestId(`chain-row-${firstId}`)).toBeInTheDocument();

    await user.click(screen.getByTestId("chain-rows-more-ingress-row-pages"));

    await waitFor(() => expect(listChains).toHaveBeenCalledTimes(2));
    expect(listChains.mock.calls[1]?.[0]).toMatchObject({
      view: "ingress_chains",
      ingress_request_id: "ingress-row-pages",
      chain_limit: 1,
      row_cursor: "signed-row-cursor",
      chain_cursor: undefined,
    });
    expect(screen.getByTestId(`chain-row-${firstId}`)).toBeInTheDocument();
    expect(
      await screen.findByTestId(`chain-row-${secondId}`),
    ).toBeInTheDocument();
    expect(
      screen.queryByTestId("chain-rows-more-ingress-row-pages"),
    ).not.toBeInTheDocument();

    await user.click(screen.getByTestId(`chain-row-${secondId}`));
    await waitFor(() => expect(requestDetail).toHaveBeenCalledWith(secondId));
    expect(listChains).toHaveBeenCalledTimes(2);
  });

  it.each([
    [400, "chain_cursor_invalid"],
    [410, "chain_cursor_version_retired"],
    [410, "request_snapshot_revoked"],
    [422, "chain_cursor_scope_mismatch"],
  ] as const)("restarts the same cohort on %i %s", async (status, code) => {
    listChains.mockRejectedValueOnce(new ApiError("invalid", status, null, null, code))
      .mockResolvedValueOnce(outerChainResponse("restored", "101", 1, null));
    renderRequestLogsPage("?chain_cursor=old&time_range=7d&ingress_model_id=entry");
    await waitFor(() => expect(listChains).toHaveBeenCalledTimes(2), { timeout: 2500 });
    expect(listChains.mock.calls[0][0]).toMatchObject({ chain_cursor: "old" });
    expect(listChains.mock.calls[1][0]).toMatchObject({ chain_cursor: undefined, time_range: "7d", ingress_model_id: "entry" });
    expect(toast.info).toHaveBeenCalledWith(expect.stringContaining("第一页"));
    expect(await screen.findByTestId("chain-summary-restored")).toBeInTheDocument();
    expect(screen.queryByTestId("request-logs-load-error")).not.toBeInTheDocument();
  });

  it("reloads the first outer page on a stale row cursor", async () => {
    const user = userEvent.setup();
    let finish!: (page: ChainResponse) => void;
    listChains.mockResolvedValueOnce(chainResponse(chainRow("101", 1), false, "expired"))
      .mockRejectedValueOnce(new ApiError("invalid", 410, null, null, "request_snapshot_stale"))
      .mockImplementationOnce(() => new Promise(resolve => { finish = resolve; }));
    renderRequestLogsPage("");
    await user.click(await screen.findByRole("button", { name: messages.chainToggleAria("ingress-row-pages") }));
    await user.click(screen.getByTestId("chain-rows-more-ingress-row-pages"));
    await waitFor(() => expect(listChains).toHaveBeenCalledTimes(3));
    expect(screen.queryByText(messages.chainCounts("0", "0", "0"))).not.toBeInTheDocument();
    expect(screen.queryByText(messages.zeroResults)).not.toBeInTheDocument();
    finish(outerChainResponse("fresh", "201", 1, null));
    expect(await screen.findByTestId("chain-summary-fresh")).toBeInTheDocument();
    expect(listChains.mock.calls[2][0]).toEqual(listChains.mock.calls[0][0]);
    expect(toast.info).toHaveBeenCalledOnce();
  });

  it("does not turn a failed first page into a retry loop", async () => {
    listChains.mockRejectedValue(new ApiError("invalid", 410, null, null, "request_snapshot_revoked"));
    renderRequestLogsPage("?chain_cursor=expired");
    expect(await screen.findByTestId("request-logs-load-error", undefined, { timeout: 2500 })).toBeVisible();
    expect(listChains).toHaveBeenCalledTimes(2);
    expect(toast.info).toHaveBeenCalledOnce();
  });

  it("replaces the outer chain page instead of appending it", async () => {
    const user = userEvent.setup();
    listChains
      .mockResolvedValueOnce(
        outerChainResponse("ingress-first", "101", 2, "signed-chain-cursor"),
      )
      .mockResolvedValueOnce(
        outerChainResponse("ingress-second", "102", 2, null),
      )
      .mockResolvedValueOnce(
        outerChainResponse("ingress-first", "101", 2, "signed-chain-cursor"),
      );

    renderRequestLogsPage("?view=ingress_chains");

    await screen.findByTestId("chain-summary-ingress-first", undefined, {
      timeout: 3000,
    });
    await user.click(
      screen.getByRole("button", { name: tableMessages.nextPage }),
    );

    await waitFor(() =>
      expect(
        screen.getByTestId("chain-summary-ingress-second"),
      ).toBeInTheDocument(),
    );
    expect(
      screen.queryByTestId("chain-summary-ingress-first"),
    ).not.toBeInTheDocument();
    const previousPage = screen.getByRole("button", {
      name: tableMessages.previousPage,
    });
    expect(previousPage).toBeEnabled();
    // 分页行走共享实现：左侧「共 N 条」与本页区间同时在场。
    expect(screen.getByText(`共 2 条 · 2-2 / 2`)).toBeInTheDocument();
    expect(listChains.mock.calls[1]?.[0]).toMatchObject({
      view: "ingress_chains",
      chain_cursor: "signed-chain-cursor",
    });

    await user.click(previousPage);
    await waitFor(() =>
      expect(
        screen.getByTestId("chain-summary-ingress-first"),
      ).toBeInTheDocument(),
    );
    expect(
      screen.queryByTestId("chain-summary-ingress-second"),
    ).not.toBeInTheDocument();
    expect(listChains.mock.calls[2]?.[0]).toMatchObject({
      view: "ingress_chains",
      chain_cursor: undefined,
    });
  });
});

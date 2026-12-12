// Read the page identified by the event cursor on both navigation
// and direct deep links; changing the URL alone is insufficient.
import { useState, type ReactNode } from "react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { TooltipProvider } from "@/components/ui/tooltip";
import { LocaleProvider } from "@/i18n/LocaleProvider";
import { LoadbalanceEventsFragment } from "@/features/observe/LoadbalanceEventsFragment";
import { requestLogSearchSchema } from "@/app/router/rewriteRoutes";
import { decodeObserveReturn } from "@/lib/observeReturn";
import { parsePageSearch } from "@/pages/request-logs/queryParams";
import { buildRequestLogQueryParams } from "@/pages/request-logs/requestLogQuery";
import { buildExportParams } from "@/pages/request-logs/requestLogsCsv";

vi.mock("@tanstack/react-router", () => ({
  Link: ({ children, to, search }: { children: ReactNode; to: string; search: unknown }) =>
    <a href={to} data-search={JSON.stringify(search)}>{children}</a>,
}));

const mocks = vi.hoisted(() => ({
  costingGet: vi.fn(),
  getEvent: vi.fn(),
  issueContext: vi.fn(),
  listEvents: vi.fn(),
}));

vi.mock("@/lib/api", () => ({
  api: {
    loadbalance: {
      getEvent: mocks.getEvent,
      issueEventsQueryContext: mocks.issueContext,
      listEvents: mocks.listEvents,
    },
    settings: {
      costing: { get: mocks.costingGet },
    },
  },
}));

function eventsPage(
  items: Array<{ event_id: string }>,
  nextCursor: string | null,
) {
  return {
    items,
    has_more: nextCursor !== null,
    next_cursor: nextCursor,
    coverage: { complete: true, gaps: [] },
  };
}

function eventItem(id: string) {
  return {
    event_id: id,
    event_type: "banned",
    created_at: "2026-08-13T12:00:00Z",
    summary: { reason_code: "consecutive_failures" },
    model: { id: "m1", model_id: "gpt-test", label: "GPT Test" },
    terminal_target: { id: 7, label: "TT-7" },
    endpoint: { id: 3, label: "EP-3" },
    failure_kind: null,
    admission_reason: null,
    banned_until_at: null,
    next_retry_at: null,
    last_success_at: null,
  };
}

/**
 * The parent owns the URL. This wrapper holds it as real state so a pagination
 * click that patches `event_cursor` reaches the fragment exactly like the
 * router would.
 */
function StatefulHarness({
  initialSearch,
}: {
  initialSearch: Record<string, unknown>;
}) {
  const [search, setSearch] = useState<Record<string, unknown>>(initialSearch);
  return (
    <QueryClientProvider client={new QueryClient()}>
      <LocaleProvider>
        {/* 列头的口径说明是 OperatorHelpHint（tooltip），和 main.tsx 一样需要
            TooltipProvider 才能挂载。 */}
        <TooltipProvider>
          <LoadbalanceEventsFragment
            search={search}
            onSearchChange={(patch) =>
              setSearch((current) => ({ ...current, ...patch }))
            }
          />
        </TooltipProvider>
      </LocaleProvider>
    </QueryClientProvider>
  );
}

describe("loadbalance events cursor pagination (C1)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mocks.costingGet.mockResolvedValue({ timezone_preference: "UTC" });
    mocks.issueContext.mockResolvedValue({ query_context: "signed-context" });
  });

  it("issues a real read of the target page when 下一页 is clicked", async () => {
    const user = userEvent.setup();
    let resolvePage!: (value: ReturnType<typeof eventsPage>) => void;
    mocks.listEvents.mockResolvedValueOnce(eventsPage([eventItem("e1")], "cursor-2"));
    mocks.listEvents.mockImplementationOnce(() => new Promise((resolve) => { resolvePage = resolve; }));

    render(<StatefulHarness initialSearch={{}} />);
    await waitFor(() =>
      expect(screen.getByTestId("event-row-e1")).toBeInTheDocument(),
    );
    expect(mocks.listEvents).toHaveBeenLastCalledWith(
      expect.objectContaining({ cursor: undefined }),
    );

    await user.click(screen.getByRole("button", { name: "下一页" }));

    await waitFor(() =>
      expect(mocks.listEvents).toHaveBeenLastCalledWith(
        expect.objectContaining({ cursor: "cursor-2" }),
      ),
    );
    const status = screen.getByText("正在加载第 2 页…");
    expect(status).not.toHaveClass("sr-only");
    expect(status.querySelector(".animate-spin")).not.toBeNull();
    expect(screen.getByRole("button", { name: "下一页" })).toBeDisabled();
    expect(screen.getByRole("combobox", { name: "每页条数" })).toBeDisabled();
    resolvePage(eventsPage([eventItem("e2")], null));
    await waitFor(() =>
      expect(screen.getByTestId("event-row-e2")).toBeInTheDocument(),
    );
    expect(screen.queryByTestId("event-row-e1")).not.toBeInTheDocument();
    expect(screen.queryByText("正在加载第 2 页…")).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "上一页" })).toBeEnabled();
  });

  it("deep-links straight to the cursor's page instead of resetting to page one", async () => {
    mocks.listEvents.mockResolvedValue(eventsPage([eventItem("e9")], null));

    render(<StatefulHarness initialSearch={{ event_cursor: "deep-cursor" }} />);

    await waitFor(() =>
      expect(mocks.listEvents).toHaveBeenCalledWith(
        expect.objectContaining({ cursor: "deep-cursor" }),
      ),
    );
    await waitFor(() =>
      expect(screen.getByTestId("event-row-e9")).toBeInTheDocument(),
    );
    // The deep-linked cursor was honored once — never cleared back to page one
    // and never re-read.
    expect(mocks.listEvents).toHaveBeenCalledTimes(1);
    expect(mocks.issueContext).toHaveBeenCalledTimes(1);
  });
  it("keeps unknown event codes out of the visible event summary", async () => {
    const event = { ...eventItem("unknown"), summary: { version: 1, code: "loadbalance.private_future_event", params: {} } };
    mocks.listEvents.mockResolvedValue(eventsPage([event], null));
    render(<StatefulHarness initialSearch={{}} />);
    const row = await screen.findByTestId("event-row-unknown");
    expect(row).toHaveTextContent("记录了一次连接变化");
    expect(row).toHaveTextContent("暂时无法确定它的类型");
    expect(row).not.toHaveTextContent("loadbalance.private_future_event");
  });

  it("carries the connection's attempted model and bounded window into Requests and CSV", async () => {
    const event = eventItem("42");
    const bounds = { from_time: "2026-08-13T11:45:00Z", to_time: "2026-08-13T12:15:00Z" };
    mocks.listEvents.mockResolvedValue(eventsPage([event], null));
    mocks.getEvent.mockResolvedValue({ ...event, request_context_filters: { ...bounds, model_id: "leaf", endpoint_id: 3, terminal_target_id: 7 }, request_context_unavailable_reason: null });
    render(<StatefulHarness initialSearch={{ event_id: "42", preset: "7d" }} />);
    const link = await screen.findByRole("link", { name: /查看前后 15 分钟/ });
    expect(link).toHaveAttribute("href", "/observe/requests");
    const state = parsePageSearch(requestLogSearchSchema.parse(JSON.parse(link.dataset.search!)));
    expect(decodeObserveReturn(state.observe_return)).toMatchObject({ event_id: "42", preset: "7d" });
    for (const params of [buildRequestLogQueryParams(state), buildExportParams(state)]) {
      expect(params).toMatchObject({ ...bounds, time_range: "custom", attempt_target_model_id: ["leaf"], endpoint_id: ["3"], terminal_target_id: ["7"] });
      expect(params.ingress_model_id).toBeUndefined();
    }
  });

  it("offers no unbounded Requests link without overlapping evidence", async () => {
    const event = eventItem("43");
    mocks.listEvents.mockResolvedValue(eventsPage([event], null));
    mocks.getEvent.mockResolvedValue({ ...event, request_context_filters: null, request_context_unavailable_reason: "request_retention_no_overlap" });
    render(<StatefulHarness initialSearch={{ event_id: "43" }} />);
    await screen.findByText(/已不在保留范围内/);
    expect(screen.queryByRole("link", { name: /查看前后 15 分钟/ })).not.toBeInTheDocument();
  });

});

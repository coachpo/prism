import { act, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ReactNode } from "react";
import { expect, it, vi } from "vitest";
import { LocaleProvider } from "@/i18n/LocaleProvider";
import { ObserveReadCycleProvider } from "./ObserveReadCycleProvider";
import { useObserveReadCycle } from "./observeReadCycleContext";
import { TerminalTargetDrillDown } from "./TerminalTargetDrillDown";

const mocks = vi.hoisted(() => ({ targets: vi.fn(), endpoints: vi.fn() }));
vi.mock("@/lib/api", () => ({ api: { endpoints: { list: mocks.endpoints }, stats: { endpointTerminalTargets: mocks.targets } } }));
vi.mock("@/hooks/useTimezone", () => ({ useTimezone: () => ({ format: (value: string) => value }) }));
vi.mock("@tanstack/react-router", () => ({ Link: ({ children }: { children: ReactNode }) => <a href="#routing-health">{children}</a> }));
const emptySummary = { samples: { observation_count: 0, latency_sample_count: 0, latency_missing_count: 0, cost_sample_count: 0, cost_missing_count: 0 } };
function Panel({ scope = "final_execution" }: { scope?: "final_execution" | "route_attempt" }) {
  const cycle = useObserveReadCycle();
  return <><button onClick={cycle.advance}>refresh observations</button><TerminalTargetDrillDown preset="24h" scope={scope} onScopeChange={() => {}} /></>;
}
it("keeps a collapsed last-good target visibly stale after a failed page refresh", async () => {
  mocks.endpoints.mockResolvedValue([{ id: 1, name: "controlled endpoint", base_url: "http://localhost" }]);
  mocks.targets.mockResolvedValue({ ...targetPage(11), items: [], total: 0, summary: emptySummary });
  const user = userEvent.setup();
  const { unmount } = render(<LocaleProvider><ObserveReadCycleProvider><Panel /></ObserveReadCycleProvider></LocaleProvider>);
  const endpoint = await screen.findByRole("button", { name: /controlled endpoint/ });
  await user.click(endpoint);
  await screen.findByTestId("tt-empty");
  await user.click(endpoint);
  mocks.targets.mockRejectedValue(new Error("target refresh failed"));
  await user.click(screen.getByRole("button", { name: "refresh observations" }));
  await screen.findByText("target refresh failed");
  expect(screen.queryByTestId("tt-empty")).not.toBeInTheDocument();
  expect(screen.getByText("2026-09-10T00:00:00Z")).toBeInTheDocument();
  const signal = mocks.targets.mock.calls.at(-1)?.[2] as AbortSignal;
  unmount();
  expect(signal.aborted).toBe(true);
});
it("says the service list is loading until an empty read actually returns", async () => {
  let settleList!: (items: unknown[]) => void;
  mocks.endpoints.mockReturnValue(new Promise((resolve) => { settleList = resolve; }));
  render(<LocaleProvider><ObserveReadCycleProvider><Panel /></ObserveReadCycleProvider></LocaleProvider>);
  expect(screen.getByRole("status")).toHaveTextContent("正在读取服务列表…");
  expect(screen.queryByText("还没有可查看的服务，请先接入模型。")).not.toBeInTheDocument();
  settleList([]);
  await screen.findByText("还没有可查看的服务，请先接入模型。");
  expect(screen.queryByRole("status")).not.toBeInTheDocument();
});
function targetPage(id: number, offset = 0) {
  const target = { connection_id: id, connection_label: `target ${id}`, request_count: 1, http_success_count: 1, http_failed_count: 0, final_failed_count: 0, client_disconnected_count: 0, p95_latency_ms: 10, ban_event_count: 0, admission_rejection_count: 0, samples: { observation_count: 1, latency_sample_count: 1, latency_missing_count: 0, cost_sample_count: 1, cost_missing_count: 0 } };
  return { items: [target], offset, limit: 1, total: 2, generated_at: "2026-09-10T00:00:00Z", scope: "final_execution", coverage: { complete: true, effective_from_time: "2026-09-09T00:00:00Z", effective_to_time: "2026-09-10T00:00:00Z" }, summary: { samples: { observation_count: 3, latency_sample_count: 3, latency_missing_count: 0, cost_sample_count: 1, cost_missing_count: 2 } } };
}
it("states the endpoint summary from the backend even when the target page is truncated", async () => {
  mocks.endpoints.mockResolvedValue([{ id: 1, name: "controlled endpoint", base_url: "http://localhost" }]);
  mocks.targets.mockResolvedValue(targetPage(11));
  render(<LocaleProvider><ObserveReadCycleProvider><Panel /></ObserveReadCycleProvider></LocaleProvider>);
  await userEvent.setup().click(await screen.findByRole("button", { name: /controlled endpoint/ }));
  const summary = screen.getByTestId("tt-endpoint-1");
  expect(await within(summary).findByText("⋯ 仅显示前若干项")).toHaveAccessibleDescription("显示前 1 个，共 2 个模型服务");
  expect(summary).toHaveTextContent("2 个模型服务 · 最终请求 3");
});

it("retries the failed page only for its service and replaces rows in both directions", async () => {
  const user = userEvent.setup();
  mocks.endpoints.mockResolvedValue([{ id: 1, name: "A" }, { id: 2, name: "B" }]);
  mocks.targets.mockReset().mockResolvedValueOnce(targetPage(11)).mockResolvedValueOnce(targetPage(21))
    .mockRejectedValueOnce(new Error("unavailable")).mockResolvedValueOnce(targetPage(12, 1)).mockResolvedValueOnce(targetPage(11));
  render(<LocaleProvider><ObserveReadCycleProvider><Panel /></ObserveReadCycleProvider></LocaleProvider>);
  await user.click(await screen.findByTestId("tt-endpoint-1"));
  await user.click(screen.getByTestId("tt-endpoint-2"));
  const panel = within(screen.getByRole("region", { name: "A" }));
  await user.click(panel.getByRole("button", { name: "下一页" }));
  expect(await panel.findByText("第 2 页加载失败")).toBeVisible();
  expect(screen.getByTestId("tt-row-21")).toBeVisible();
  await user.click(panel.getByRole("button", { name: "重试" }));
  expect(await panel.findByTestId("tt-row-12")).toBeVisible();
  expect(mocks.targets.mock.calls.slice(2).map(([id, params]) => [id, params.offset, params.limit])).toEqual([[1, 1, 1], [1, 1, 1]]);
  expect(panel.queryByTestId("tt-row-11")).not.toBeInTheDocument();
  expect(screen.getByTestId("tt-endpoint-1")).toHaveTextContent("2 个模型服务 · 最终请求 3");
  expect(panel.getByRole("button", { name: "下一页" })).toBeDisabled();
  await user.click(panel.getByRole("button", { name: "上一页" }));
  expect(await panel.findByTestId("tt-row-11")).toBeVisible();
  expect(mocks.targets.mock.lastCall![1].offset).toBe(0);
});

it("withdraws a pending target page when changing attribution scope", async () => {
  const user = userEvent.setup();
  let finish!: (value: ReturnType<typeof targetPage>) => void;
  mocks.endpoints.mockResolvedValue([{ id: 1, name: "A" }]);
  mocks.targets.mockReset().mockResolvedValueOnce(targetPage(11))
    .mockReturnValueOnce(new Promise(resolve => { finish = resolve; }))
    .mockResolvedValueOnce({ ...targetPage(22), scope: "route_attempt" });
  const view = (scope: "final_execution" | "route_attempt") => <LocaleProvider><ObserveReadCycleProvider><Panel scope={scope} /></ObserveReadCycleProvider></LocaleProvider>;
  const { rerender } = render(view("final_execution"));
  await user.click(await screen.findByTestId("tt-endpoint-1"));
  await user.click(screen.getByRole("button", { name: "下一页" }));
  expect(screen.getByRole("button", { name: "下一页" })).toBeDisabled();
  expect(screen.queryByTestId("tt-row-11")).not.toBeInTheDocument();
  rerender(view("route_attempt"));
  expect(await screen.findByTestId("tt-row-22")).toBeVisible();
  expect(mocks.targets.mock.lastCall![1]).toMatchObject({ scope: "route_attempt", offset: 0 });
  expect(mocks.targets.mock.calls[1][2].aborted).toBe(true);
  await act(async () => finish(targetPage(12, 1)));
  expect(screen.queryByTestId("tt-row-12")).not.toBeInTheDocument();
});

it("offers the first page when a rolling result shrinks past the requested offset", async () => {
  const user = userEvent.setup();
  mocks.endpoints.mockResolvedValue([{ id: 1, name: "A" }]);
  mocks.targets.mockReset().mockResolvedValueOnce(targetPage(11))
    .mockResolvedValueOnce({ ...targetPage(12, 1), items: [], total: 1 }).mockResolvedValueOnce(targetPage(13));
  render(<LocaleProvider><ObserveReadCycleProvider><Panel /></ObserveReadCycleProvider></LocaleProvider>);
  await user.click(await screen.findByTestId("tt-endpoint-1"));
  await user.click(screen.getByRole("button", { name: "下一页" }));
  expect(screen.queryByTestId("tt-empty")).not.toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "返回第一页" }));
  expect(await screen.findByTestId("tt-row-13")).toBeVisible();
  expect(mocks.targets.mock.lastCall![1].offset).toBe(0);
});

it("keeps a failed refresh on its own page and retries there", async () => {
  const user = userEvent.setup();
  mocks.endpoints.mockResolvedValue([{ id: 1, name: "A" }]);
  mocks.targets.mockReset().mockResolvedValueOnce(targetPage(11)).mockResolvedValueOnce(targetPage(12, 1))
    .mockRejectedValueOnce(new Error("refresh failed")).mockResolvedValueOnce(targetPage(13, 1));
  render(<LocaleProvider><ObserveReadCycleProvider><Panel /></ObserveReadCycleProvider></LocaleProvider>);
  await user.click(await screen.findByTestId("tt-endpoint-1"));
  await user.click(screen.getByRole("button", { name: "下一页" }));
  await user.click(screen.getByRole("button", { name: "refresh observations" }));
  const panel = within(screen.getByRole("region", { name: "A" }));
  expect(await panel.findByText("refresh failed")).toBeVisible();
  expect(panel.getByTestId("tt-row-12")).toBeVisible();
  await user.click(panel.getByRole("button", { name: "重试" }));
  expect(await panel.findByTestId("tt-row-13")).toBeVisible();
  expect(mocks.targets.mock.calls.slice(2).map(([, params]) => params.offset)).toEqual([1, 1]);
});

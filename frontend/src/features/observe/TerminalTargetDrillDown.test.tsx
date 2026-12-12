import { render, screen, within } from "@testing-library/react";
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
vi.mock("@/context/ReportingCurrencyContext", () => ({ useReportingCurrencyContext: () => ({ currencyState: { currency: { symbol: "$" } } }) }));
const emptySummary = { known_cost_micros: null, samples: { observation_count: 0, latency_sample_count: 0, latency_missing_count: 0, cost_sample_count: 0, cost_missing_count: 0 } };
function Panel() {
  const cycle = useObserveReadCycle();
  return <><button onClick={cycle.advance}>refresh observations</button><TerminalTargetDrillDown preset="24h" scope="final_execution" onScopeChange={() => {}} /></>;
}
it("keeps a collapsed last-good target visibly stale after a failed page refresh", async () => {
  mocks.endpoints.mockResolvedValue([{ id: 1, name: "controlled endpoint", base_url: "http://localhost" }]);
  mocks.targets.mockResolvedValue({ items: [], total: 0, generated_at: "2026-09-10T00:00:00Z", scope: "final_execution", coverage: { complete: true, effective_from_time: "2026-09-09T00:00:00Z", effective_to_time: "2026-09-10T00:00:00Z" }, summary: emptySummary });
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
it("states the endpoint summary from the backend even when the target page is truncated", async () => {
  // 页内唯一的目标成本完整；缺成本的目标在页外，只有后端汇总知道它。
  const target = { connection_id: 11, connection_label: "target 11", request_count: 1, http_success_count: 1, http_failed_count: 0, final_failed_count: 0, client_disconnected_count: 0, p95_latency_ms: 10, known_cost_micros: 1_250_000, ban_event_count: 0, admission_rejection_count: 0, samples: { observation_count: 1, latency_sample_count: 1, latency_missing_count: 0, cost_sample_count: 1, cost_missing_count: 0 } };
  mocks.endpoints.mockResolvedValue([{ id: 1, name: "controlled endpoint", base_url: "http://localhost" }]);
  mocks.targets.mockResolvedValue({ items: [target], total: 2, generated_at: "2026-09-10T00:00:00Z", scope: "final_execution", coverage: { complete: true, effective_from_time: "2026-09-09T00:00:00Z", effective_to_time: "2026-09-10T00:00:00Z" }, summary: { known_cost_micros: 1_250_000, samples: { observation_count: 3, latency_sample_count: 3, latency_missing_count: 0, cost_sample_count: 1, cost_missing_count: 2 } } });
  render(<LocaleProvider><ObserveReadCycleProvider><Panel /></ObserveReadCycleProvider></LocaleProvider>);
  await userEvent.setup().click(await screen.findByRole("button", { name: /controlled endpoint/ }));
  const summary = screen.getByTestId("tt-endpoint-1");
  expect(await within(summary).findByText("⋯ 成本不完整")).toHaveAccessibleDescription("已有 1 个可信成本样本，另有 2 个观测缺少可信成本。");
  expect(summary).toHaveTextContent("2 个模型服务 · 最终请求 3");
  expect(summary).toHaveTextContent("$1.25");
});

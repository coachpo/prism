import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { LocaleProvider } from "@/i18n/LocaleProvider";
import type { ObserveCoverage, UsageSummaryResponse } from "@/lib/api/observability";
import { ObserveFreshnessBar } from "./ObserveFreshnessBar";
import { ObserveScopedCoverageWarnings } from "./ObserveScopedCoverageWarnings";

vi.mock("@/hooks/useTimezone", () => ({
  useTimezone: () => ({ format: (value: string) => value }),
}));

function coverage(
  complete: boolean,
  gaps: ObserveCoverage["gaps"] = [],
): ObserveCoverage {
  return {
    requested_preset: "24h",
    from_time: "2026-08-08T00:00:00Z",
    to_time: "2026-08-09T00:00:00Z",
    retention_from_time: null,
    source: "raw",
    complete,
    gaps,
  };
}

function renderWarnings(
  usageCoverage: ObserveCoverage,
  requestCoverage: ObserveCoverage,
) {
  return render(
    <LocaleProvider>
      <ObserveScopedCoverageWarnings
        scope="final_execution"
        usageCoverage={usageCoverage}
        requestCoverage={requestCoverage}
      />
    </LocaleProvider>,
  );
}

describe("Observe scoped coverage warnings", () => {
  it("shows both causes on the visible badge and reports the clipped interval", () => {
    const window = coverage(false, [
      { from_time: "2026-07-10T00:00:00Z", to_time: "2026-08-02T00:00:00Z", reason: "retention_deleted" },
      { from_time: "2026-08-02T00:00:00Z", to_time: "2026-08-08T00:00:00Z", reason: "actual_coverage_unavailable" },
    ]);
    window.requested_preset = "30d";
    const fragment = { phase: "ready", data: null, error: null, stale: false, retryAfterMs: null } as const;
    render(
      <LocaleProvider>
        <ObserveFreshnessBar basis="最近 30 天" refreshing={false} onRefresh={vi.fn()} nowFragment={fragment}
          summaryFragment={{ ...fragment, data: { coverage: window } as UsageSummaryResponse }} />
      </LocaleProvider>,
    );
    const bar = screen.getByTestId("observe-freshness-bar");
    const badge = bar.querySelector('[data-slot="clipped-badge"]');
    expect(badge).toHaveTextContent("保留期外");
    expect(badge).toHaveTextContent("完整性尚未确认");
    expect(bar).toHaveTextContent("最近 30 天");
    expect(bar).toHaveTextContent("入口用量");
    expect(bar).toHaveTextContent(window.from_time);
    expect(bar).toHaveTextContent(window.to_time);
  });

  it.each(["actual_coverage_unavailable", "retention_deleted", "unknown_gap"])("labels %s in the freshness bar", (reason) => {
    const window = coverage(false, [{ from_time: "2026-08-08T00:00:00Z", to_time: "2026-08-08T01:00:00Z", reason }]);
    const fragment = { phase: "ready", data: null, error: null, stale: false, retryAfterMs: null } as const;
    render(
      <LocaleProvider>
        <ObserveFreshnessBar basis="24h" refreshing={false} onRefresh={vi.fn()} nowFragment={fragment}
          summaryFragment={{ ...fragment, data: { coverage: window } as UsageSummaryResponse }} />
      </LocaleProvider>,
    );
    const bar = screen.getByTestId("observe-freshness-bar");
    if (reason === "retention_deleted") expect(bar).toHaveTextContent("保留期外");
    else {
      expect(bar).toHaveTextContent("完整性尚未确认");
      expect(bar).not.toHaveTextContent(/保留期外|已删除/);
    }
  });

  it("keeps a usage-event gap separate from complete final-attempt latency evidence", () => {
    renderWarnings(
      coverage(false, [
        {
          from_time: "2026-08-08T00:00:00Z",
          to_time: "2026-08-08T01:00:00Z",
          reason: "retention_deleted",
        },
      ]),
      coverage(true),
    );

    expect(screen.getByText("最终承载用量事件覆盖受限")).toBeInTheDocument();
    expect(screen.queryByText("最终尝试延迟覆盖受限")).not.toBeInTheDocument();
    expect(
      screen.getByText(/2026-08-08T00:00:00Z 至 2026-08-08T01:00:00Z/),
    ).toHaveTextContent("已超出当前保留范围");
  });

  it("limits a request-log gap to final-attempt latency", () => {
    renderWarnings(
      coverage(true),
      coverage(false, [
        {
          from_time: "2026-08-08T03:00:00Z",
          to_time: "2026-08-08T04:00:00Z",
          reason: "actual_coverage_unavailable",
        },
      ]),
    );

    expect(screen.getByText("最终尝试延迟覆盖受限")).toBeInTheDocument();
    expect(
      screen.getByText(/部分请求缺少最后一次服务调用的耗时/),
    ).toBeInTheDocument();
    expect(screen.queryByText("最终承载用量事件覆盖受限")).not.toBeInTheDocument();
    expect(screen.getByText(/该时段的数据完整性尚未确认/)).toBeInTheDocument();
  });

  it("renders two independently labelled warnings when both datasets have gaps", () => {
    renderWarnings(coverage(false), coverage(false));

    expect(screen.getByTestId("final_usage-coverage-warning")).toBeInTheDocument();
    expect(screen.getByTestId("final_latency-coverage-warning")).toBeInTheDocument();
    expect(screen.getByTestId("final_usage-coverage-warning")).toHaveTextContent("完整性尚未确认");
    expect(screen.getByTestId("final_latency-coverage-warning")).toHaveTextContent("完整性尚未确认");
    expect(screen.queryByText("已知缺口")).not.toBeInTheDocument();
  });
});

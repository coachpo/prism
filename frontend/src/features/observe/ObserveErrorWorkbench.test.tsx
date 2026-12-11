import type { ReactNode } from "react";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { LocaleProvider } from "@/i18n/LocaleProvider";
import type { UsageErrorsResponse } from "@/lib/api/observability";
import { ObserveErrorWorkbench } from "./ObserveErrorWorkbench";

const mocks = vi.hoisted(() => ({
  usageErrors: vi.fn(),
}));

vi.mock("@/lib/api/observability", () => ({
  observe: { usageErrors: mocks.usageErrors },
}));

vi.mock("@/hooks/useTimezone", () => ({ useTimezone: () => ({ format: (value: string) => value }) }));

vi.mock("@tanstack/react-router", () => ({
  Link: ({
    children,
    search,
  }: {
    children: ReactNode;
    search: Record<string, string>;
  }) => (
    <a href="#requests" data-search={JSON.stringify(search)}>
      {children}
    </a>
  ),
}));

function errorsResponse(queryContext: string): UsageErrorsResponse {
  const emptyRemainder = {
    count: 0,
    denominator: 0,
    percentage: null,
    request_filters: null,
  };
  const coverage: UsageErrorsResponse["coverage"] = {
    requested_preset: "24h",
    from_time: "2026-08-08T00:00:00Z",
    to_time: "2026-08-09T00:00:00Z",
    retention_from_time: null,
    source: "raw",
    complete: true,
    gaps: [],
  };
  return {
    generated_at: "2026-08-09T00:00:00Z",
    coverage,
    dataset_coverage: { request_logs: coverage },
    caliber: {
      scope: "route_attempt",
      grain: "upstream_attempt",
      identity_basis: "attempt_target_model_id",
      outcome_basis: "attempt_result",
      latency_basis: "attempt_duration",
      cost_basis: "none",
      datasets: ["request_logs"],
    },
    samples: {
      observation_count: 1,
      latency_sample_count: 1,
      latency_missing_count: 0,
      cost_sample_count: 0,
      cost_missing_count: 0,
    },
    requests_context: {
      view: "attempts",
      query_context: queryContext,
      final_from_time: "2026-08-08T00:00:00Z",
      final_to_time: "2026-08-09T00:00:00Z",
      base_request_filters: { row_kind: ["upstream"] },
    },
    summary: {
      request_count: 1,
      http_error_count: 1,
      stream_error_count: 0,
      transport_error_count: 0,
      failed_count: 1,
      client_disconnected_count: 0,
      diagnostic_stream_anomaly_count: 0,
    },
    timeline_interval: "1h",
    timeline: [],
    http_statuses: [
      {
        status_code: 503,
        count: 1,
        denominator: 1,
        percentage: 100,
        last_seen_at: "2026-08-08T01:00:00Z",
        request_filters: {
          row_kind: ["upstream"],
          status_code: ["503"],
          attempt_result: ["http_error"],
        },
      },
    ],
    stream_outcomes: [],
    groups: [],
    other: {
      http_statuses: emptyRemainder,
      stream_outcomes: emptyRemainder,
      groups: emptyRemainder,
    },
  };
}

describe("ObserveErrorWorkbench request binding", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("withdraws an old ranking and selection before a new token resolves", async () => {
    const nextResponse = new Promise<UsageErrorsResponse>(() => undefined);
    mocks.usageErrors.mockImplementation((queryContext: string) =>
      queryContext === "token-a"
        ? Promise.resolve(errorsResponse("token-a"))
        : nextResponse,
    );
    const user = userEvent.setup();
    const { rerender } = render(
      <LocaleProvider>
        <ObserveErrorWorkbench
          groupBy="attempt_result"
          queryContext="token-a"
          scope="route_attempt"
        />
      </LocaleProvider>,
    );

    await user.click(await screen.findByTestId("error-status-503"));
    expect(
      screen.getByRole("link", { name: "在请求记录中查看全部" }),
    ).toBeInTheDocument();

    rerender(
      <LocaleProvider>
        <ObserveErrorWorkbench
          groupBy="attempt_trigger"
          queryContext="token-b"
          scope="route_attempt"
        />
      </LocaleProvider>,
    );
    expect(screen.queryByTestId("error-status-503")).not.toBeInTheDocument();
    expect(
      screen.queryByRole("link", { name: "在请求记录中查看全部" }),
    ).not.toBeInTheDocument();
  });
  it("keeps a selected error across refresh while replacing its signed query context", async () => {
    mocks.usageErrors.mockImplementation((token: string) => Promise.resolve(errorsResponse(token)));
    const user = userEvent.setup();
    const view = (token: string) => <LocaleProvider><ObserveErrorWorkbench basisKey="24h" groupBy="attempt_result" queryContext={token} scope="route_attempt" /></LocaleProvider>;
    const { rerender } = render(view("first"));
    await user.click(await screen.findByTestId("error-status-503"));
    rerender(view("second"));
    await waitFor(() => expect(screen.getByRole("link", { name: "在请求记录中查看全部" })).toHaveAttribute("data-search", expect.stringContaining('"query_context":"second"')));
    expect(screen.getByTestId("error-status-503")).toHaveAttribute("aria-pressed", "true");
    mocks.usageErrors.mockResolvedValue({ ...errorsResponse("third"), http_statuses: [] });
    rerender(view("third"));
    await screen.findByText(/上次选择的错误已不在本轮排行/);
    expect(screen.queryByRole("link", { name: "在请求记录中查看全部" })).not.toBeInTheDocument();
  });

  it("describes stream failures without exposing provider enums and retains their request filters", async () => {
    const response = errorsResponse("stream-context");
    response.http_statuses = [];
    response.stream_outcomes = [{
      stream_outcome: "upstream_read_error", count: 1, denominator: 1, percentage: 100,
      last_seen_at: "2026-08-08T01:00:00Z", request_filters: { stream_outcome: ["upstream_read_error"] },
      error_kinds: [{ stream_error_kind: "upstream_read_failed", count: 1, denominator: 1, percentage: 100, request_filters: { stream_error_kind: ["upstream_read_failed"] } }],
      other_error_kinds: { count: 0, denominator: 1, percentage: 0, request_filters: null },
    }];
    mocks.usageErrors.mockResolvedValue(response);
    const user = userEvent.setup();
    render(<LocaleProvider><ObserveErrorWorkbench groupBy="none" queryContext="stream-context" scope="route_attempt" /></LocaleProvider>);
    const kind = await screen.findByTestId("error-kind-upstream_read_failed");
    expect(kind).not.toHaveTextContent("upstream_read_failed");
    expect(screen.getByTestId("error-stream-upstream_read_error")).not.toHaveTextContent("upstream_read_error");
    await user.click(kind);
    expect(screen.getByRole("link", { name: "在请求记录中查看全部" })).toHaveAttribute("data-search", expect.stringContaining('"stream_error_kind":"upstream_read_failed"'));
  });

});

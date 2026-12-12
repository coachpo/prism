import type { ReactNode } from "react";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { afterEach, expect, it, vi } from "vitest";

import { TooltipProvider } from "@/components/ui/tooltip";
import { LocaleProvider } from "@/i18n/LocaleProvider";
import { clearSharedReferenceData } from "@/lib/referenceData";
import { rewriteTestServer } from "@/test/msw/server";
import { entryModelListItem } from "./modelExitMapping.test-fixtures";
import { ModelsFeaturePage } from "./ModelsFeaturePage";

vi.mock("@tanstack/react-router", () => ({
  Link: ({ children }: { children: ReactNode }) => <a href="#detail">{children}</a>,
  useNavigate: () => vi.fn(),
  useSearch: () => ({}),
}));

afterEach(() => clearSharedReferenceData());

function serveInventory() {
  const model = entryModelListItem([]);
  const metrics = vi.fn();
  rewriteTestServer.use(
    http.get("/api/settings/costing", () => HttpResponse.json({ timezone_preference: "UTC" })),
    http.get("/api/loadbalance/strategies", () => HttpResponse.json([])),
    http.post("/api/stats/models/metrics", async ({ request }) => {
      metrics(await request.json());
      return HttpResponse.json({ items: [] });
    }),
    http.get("/api/models", () => HttpResponse.json([model]), { once: true }),
    http.get("/api/models", () => HttpResponse.json({}, { status: 503 }), { once: true }),
    http.get("/api/models", () => HttpResponse.json({}, { status: 503 }), { once: true }),
    http.get("/api/models", () => HttpResponse.json([{ ...model, id: 2, model_id: "new-entry" }])),
  );
  return metrics;
}

it("keeps the previous inventory visibly stale until a manual refresh succeeds", async () => {
  const metrics = serveInventory();
  render(<LocaleProvider><TooltipProvider><ModelsFeaturePage /></TooltipProvider></LocaleProvider>);

  await screen.findByTestId("models-table-row-1");
  const refresh = screen.getByTestId("freshness-refresh");
  for (const calls of [2, 3]) {
    await waitFor(() => expect(refresh).toBeEnabled());
    fireEvent.click(refresh);
    expect(refresh).toBeDisabled();
    await waitFor(() => expect(metrics).toHaveBeenCalledTimes(calls));
    expect(await screen.findByText(/模型列表未更新.*\d{2}:\d{2}/)).toBeVisible();
    expect(screen.getByTestId("models-table-row-1")).toBeVisible();
  }

  await waitFor(() => expect(refresh).toBeEnabled());
  fireEvent.click(refresh);
  expect(await screen.findByTestId("models-table-row-2")).toBeVisible();
  expect(screen.queryByTestId("models-table-row-1")).not.toBeInTheDocument();
  expect(screen.queryByText(/模型列表未更新/)).not.toBeInTheDocument();
  await waitFor(() => expect(metrics).toHaveBeenLastCalledWith(
    expect.objectContaining({ model_ids: ["new-entry"] }),
  ));
  expect(metrics).toHaveBeenCalledTimes(4);
});

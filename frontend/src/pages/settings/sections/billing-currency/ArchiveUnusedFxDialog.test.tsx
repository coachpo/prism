import { fireEvent, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { expect, it, vi } from "vitest";
import type { CostingSettingsUpdate } from "@/lib/types";
import { rewriteTestServer } from "@/test/msw/server";
import { ArchiveUnusedFxDialog } from "./ArchiveUnusedFxDialog";
import { openBillingDialog } from "./billingDialog.test-fixtures";

const inventory = { inventory_id: "7", inventory_hash: "snapshot", generation: 1 };
const costing: CostingSettingsUpdate = {
  report_currency_code: "USD", report_currency_symbol: "$", reporting_currency_epoch: 1,
  expected_updated_at: "2026-09-10T00:00:00Z",
  pricing_migration_inventory: {
    ...inventory, archive_only_available: true, recommended_operation_kind: "archive_unused_fx",
    issue_codes: ["unused_fx_evidence"], template_issue_count: 0, legacy_fx_row_count: 2,
    live_fx_dependency_count: 0, template_scaffold_url: "", fx_evidence_url: "",
  },
};

function openArchive(dependencyCount = 0) {
  const page = { ...inventory, total_count: 2, items: [{ attribution: "unused", dependency_count: 0 }] };
  const commit = vi.fn();
  const reload = vi.fn().mockRejectedValueOnce(new Error("read failed")).mockResolvedValue(undefined);
  rewriteTestServer.use(
    http.post("/api/settings/costing/currency-migrations/preview", async ({ request }) =>
      HttpResponse.json({ ...await request.json() as object, committable: true, preview_hash: "verified", fx_evidence_page: { ...page, next_cursor: "more" } })),
    http.get("/api/settings/costing/pricing-migration-inventories/7/fx-evidence", () =>
      HttpResponse.json({ ...page, next_cursor: null, items: [{ attribution: "unused", dependency_count: dependencyCount }] })),
    http.post("/api/settings/costing/currency-migrations/commit", async ({ request }) => {
      commit(await request.json());
      return HttpResponse.json({ archived_fx_evidence_count: 2, epoch_change: false });
    }),
  );
  const dialog = openBillingDialog((control) =>
    <ArchiveUnusedFxDialog {...control} currentCosting={costing} onArchived={reload} />);
  fireEvent.click(screen.getByRole("button", { name: "预览归档" }));
  return { commit, reload, ...dialog };
}

it("retries the read, not the archive, when settings refresh fails after commit", async () => {
  const { commit, reload, close, waitForClose } = openArchive();
  fireEvent.click(await screen.findByRole("button", { name: "确认归档" }));
  expect(await screen.findByRole("alert")).toHaveTextContent(/已整理 2 条.*刷新/);
  expect(screen.queryByRole("button", { name: "确认归档" })).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "重试刷新" }));
  await waitFor(() => expect(close).toHaveBeenCalledWith(false));
  await waitForClose();
  expect(commit).toHaveBeenCalledOnce();
  expect(commit).toHaveBeenCalledWith(expect.objectContaining({ operation_kind: "archive_unused_fx", preview_hash: "verified" }));
  expect(reload).toHaveBeenCalledTimes(2);
});

it("does not offer an archive when a later page has a dependent record", async () => {
  const { commit, waitForClose } = openArchive(1);
  expect(await screen.findByRole("alert")).toHaveTextContent(/归档/);
  expect(screen.queryByRole("button", { name: "确认归档" })).toBeNull();
  expect(commit).not.toHaveBeenCalled();
  fireEvent.click(screen.getByRole("button", { name: "取消" }));
  await waitForClose();
});

it("rechecks the current inventory after a stale FX confirmation without replaying the archive", async () => {
  const { commit, reload, waitForClose } = openArchive();
  const fresh = { inventory_id: "8", inventory_hash: "replacement", generation: 2 };
  const updated_at = "2026-09-10T00:01:00Z";
  const root = "/api/settings/costing";
  rewriteTestServer.use(http.post(root + "/currency-migrations/commit", () =>
    new HttpResponse(null, { status: 409 }), { once: true }));
  fireEvent.click(await screen.findByRole("button", { name: "确认归档" }));
  expect(await screen.findByRole("alert")).toHaveTextContent(/重新预览/);
  expect(screen.queryByRole("button", { name: "确认归档" })).toBeNull();
  rewriteTestServer.use(
    http.get(root, () => HttpResponse.json({
      report_currency_code: "USD", report_currency_symbol: "$", reporting_currency_epoch: "2", updated_at,
      pricing_migration_inventory: { ...costing.pricing_migration_inventory, ...fresh, legacy_fx_row_count: 1 },
    })),
    http.post(root + "/currency-migrations/preview", () => HttpResponse.json({
      committable: true, preview_hash: "new-preview", fx_evidence_page: {
        ...fresh, total_count: 1, items: [{ attribution: "unused", dependency_count: 0 }], next_cursor: null,
      },
    })),
  );
  fireEvent.click(screen.getByRole("button", { name: "预览归档" }));
  expect(await screen.findByText(/已确认全部 1 条/)).toBeVisible();
  expect(commit).not.toHaveBeenCalled();
  expect(reload).not.toHaveBeenCalled();
  fireEvent.click(screen.getByRole("button", { name: "确认归档" }));
  await waitFor(() => expect(commit).toHaveBeenCalledWith(expect.objectContaining({
    expected_inventory_id: "8", expected_inventory_hash: "replacement", expected_inventory_generation: 2,
    expected_settings_updated_at: updated_at, expected_reporting_currency_epoch: 2, preview_hash: "new-preview",
  })));
  expect(await screen.findByRole("alert")).toHaveTextContent(/已整理 1 条.*刷新/);
  fireEvent.click(screen.getByRole("button", { name: "关闭" }));
  await waitForClose();
  expect(commit).toHaveBeenCalledOnce();
});

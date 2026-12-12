import { fireEvent, renderHook, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { afterEach, expect, it, vi } from "vitest";
import { ReportingCurrencyProvider, useReportingCurrencyContext } from "@/context/ReportingCurrencyContext";
import { clearReportingCurrency, getActiveReportingCurrencyState, primeReportingCurrency } from "@/lib/reportingCurrency";
import { rewriteTestServer } from "@/test/msw/server";
import { useCostingSettingsData } from "../../useCostingSettingsData";
import { CurrencyMigrationDialog } from "./CurrencyMigrationDialog";
import { openBillingDialog } from "./billingDialog.test-fixtures";

const current = {
  report_currency_code: "USD", report_currency_symbol: "$",
  reporting_currency_epoch: "1", expected_updated_at: "2026-08-13T00:00:00Z",
};
const latest = { report_currency_code: "USD", report_currency_symbol: "$",
  reporting_currency_epoch: "1", updated_at: "2026-08-13T00:01:00Z", timezone_preference: "Europe/Helsinki" };
const card = { input_price: "0", output_price: "2.5", cached_input_price: null, cache_creation_price: "1", reasoning_price: "0" };
const base = { ...card, card_role: "tier_base" };
const above = { ...card, card_role: "tier_above", input_price: "3.75" };
const first = Array.from({ length: 50 }, (_, index) => ({
  template_id: index + 1, name: "标准模板 " + (index + 1), reference_count: 0,
  template_kind: "standard", current_cards: [{ ...card, card_role: "standard" }], new_cards: [{ ...card, card_role: "standard" }],
}));
const last = {
  template_id: 51, name: "阶梯模板", reference_count: 3, template_kind: "tiered",
  current_cards: [above, base], new_cards: [base, above],
};
const nextPage = {
  preview_hash: "preview",
  page: { items: [last], total_count: 51, next_cursor: null, has_more: false, limit: 50 },
};

afterEach(() => clearReportingCurrency());

function CurrencyProbe() {
  const { currency, degraded } = useReportingCurrencyContext();
  return <span data-testid="currency">{degraded ? "unverified" : currency.code}</span>;
}

function openPreview(next: () => Response, onMigrated: () => Promise<void> = async () => {}) {
  const root = "/api/settings/costing/currency-migration";
  const draft = vi.fn();
  const commit = vi.fn();
  const migrated = vi.fn(onMigrated);
  const queries: URLSearchParams[] = [];
  rewriteTestServer.use(
    http.get("/api/settings/costing", () => HttpResponse.json(latest)),
    http.get("/api/pricing-templates", () => HttpResponse.json({
      items: [...first, last].map((item) => ({
        id: String(item.template_id), updated_at: current.expected_updated_at,
        current_revision: item.template_id === 51
          ? { version: 1, template_kind: "tiered", base_card: card, tier: { card: above, input_tokens_above: 5 } }
          : { version: 1, template_kind: "standard", card },
      })), next_cursor: null,
    })),
    http.post(root + "-drafts", async ({ request }) => {
      draft(await request.json());
      return HttpResponse.json({ migration_operation_id: "operation" });
    }),
    http.put(root + "-drafts/:id/chunks/1", () => HttpResponse.json({})),
    http.post(root + "-drafts/:id/seal", () => HttpResponse.json({ draft_id: "sealed", draft_hash: "draft" })),
    http.post(root + "s/preview", () => HttpResponse.json({
      operation_kind: "currency_cutover", migration_operation_id: "operation", draft_id: "sealed", draft_hash: "draft",
      preview_hash: "preview", target_currency_code: "EUR", target_currency_symbol: "€", current_currency_code: "USD", next_epoch: 2,
      template_count: 51, committable: true,
      template_page: { items: first, total_count: 51, next_cursor: "signed", has_more: true, limit: 50 },
    })),
    http.get(root + "-drafts/sealed/preview-items", ({ request }) => {
      queries.push(new URL(request.url).searchParams);
      return next();
    }),
    http.post(root + "s/commit", async ({ request }) => {
      commit(await request.json());
      return HttpResponse.json({ new_currency_code: "EUR" });
    }),
  );
  primeReportingCurrency("profile:1", current);
  const dialog = openBillingDialog((control) => <ReportingCurrencyProvider>
    <CurrencyProbe />
    <CurrencyMigrationDialog {...control} currentCosting={current} onMigrated={migrated} />
  </ReportingCurrencyProvider>);
  fireEvent.change(screen.getByRole("textbox", { name: /货币代码/ }), { target: { value: "EUR" } });
  fireEvent.change(screen.getByRole("textbox", { name: /符号/ }), { target: { value: "€" } });
  fireEvent.click(screen.getByRole("button", { name: "预览影响" }));
  return { queries, draft, commit, migrated, ...dialog };
}

it("does not let Escape retire a preview or a committed operation during refresh", async () => {
  let release!: () => void;
  const refresh = new Promise<void>((resolve) => { release = resolve; });
  const { close, migrated, waitForClose } = openPreview(() => HttpResponse.json(nextPage), () => refresh);
  fireEvent.keyDown(document, { key: "Escape" });
  expect(close).not.toHaveBeenCalled();
  fireEvent.click(await screen.findByRole("button", { name: "确认更换货币" }));
  await waitFor(() => expect(migrated).toHaveBeenCalledOnce());
  fireEvent.keyDown(document, { key: "Escape" });
  expect(close).not.toHaveBeenCalled();
  release();
  await waitFor(() => expect(close).toHaveBeenCalledExactlyOnceWith(false));
  await waitForClose();
});

it("retries the same preview cursor, compares matching roles, then commits the original preview", async () => {
  const next = vi.fn().mockReturnValueOnce(new HttpResponse(null, { status: 503 })).mockReturnValueOnce(HttpResponse.json(nextPage));
  const { queries, commit, migrated, waitForClose } = openPreview(next);
  fireEvent.click(await screen.findByRole("button", { name: /加载更多模板/ }));
  fireEvent.click(await screen.findByRole("button", { name: "重试加载" }));
  fireEvent.click(await screen.findByRole("button", { name: "阶梯模板" }));
  expect(screen.getByText("标准模板 1")).toBeVisible();
  expect(queries.map((q) => [q.get("preview_hash"), q.get("cursor")])).toEqual([["preview", "signed"], ["preview", "signed"]]);
  const rates = within(screen.getByText("基础用量价格").closest("tbody")!);
  expect(rates.getByRole("row", { name: /输入价格/ })).toHaveTextContent(/输入价格\s*0\s*0/);
  expect(rates.getByRole("row", { name: /缓存输入/ })).toHaveTextContent(/未配置/);
  expect(screen.getAllByText("3.75")).toHaveLength(2);
  expect(screen.queryByRole("button", { name: /加载更多模板/ })).toBeNull();
  expect(commit).not.toHaveBeenCalled();
  fireEvent.click(screen.getByRole("button", { name: "确认更换货币" }));
  await waitFor(() => expect(migrated).toHaveBeenCalledOnce());
  expect(commit).toHaveBeenCalledWith({ operation_kind: "currency_cutover", migration_operation_id: "operation", draft_id: "sealed", draft_hash: "draft", preview_hash: "preview" });
  await waitForClose();
});

it.each([
  { reason: "conflict", next: () => HttpResponse.json({ code: "currency_migration_stale" }, { status: 409 }) },
  { reason: "different preview", next: () => HttpResponse.json({ ...nextPage, preview_hash: "other" }) },
])("requires a fresh preview after a page returns $reason", async ({ next }) => {
  const { commit, draft, waitForClose } = openPreview(next);
  fireEvent.click(await screen.findByRole("button", { name: /加载更多模板/ }));
  expect(await screen.findByRole("alert")).toHaveTextContent(/重新预览/);
  expect(screen.queryByRole("button", { name: "确认更换货币" })).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "重新预览影响" }));
  expect(await screen.findByRole("button", { name: "确认更换货币" })).toBeEnabled();
  expect(draft.mock.calls.map(([body]) => body.expected_settings_updated_at))
    .toEqual([current.expected_updated_at, latest.updated_at]);
  expect(screen.queryByText("阶梯模板")).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "取消" }));
  await waitForClose();
  expect(commit).not.toHaveBeenCalled();
});

it.each([
  { price: "0", conflict: "draft" },
  { price: "0.75", conflict: "chunk" },
])("binds a repair to the inventory selected on re-preview, then discards a stale repair ($conflict)", async ({ price, conflict }) => {
  const user = userEvent.setup();
  const { commit, draft, waitForClose } = openPreview(() => new HttpResponse(null, { status: 409 }));
  fireEvent.click(await screen.findByRole("button", { name: /加载更多模板/ }));
  const restart = await screen.findByRole("button", { name: "重新预览影响" });
  const root = "/api/settings/costing";
  const repair = vi.fn();
  const chunk = vi.fn();
  rewriteTestServer.use(
    http.get(root, () => HttpResponse.json({
      ...latest, report_currency_code: "EUR", report_currency_symbol: "€", reporting_currency_epoch: "3",
      pricing_migration_inventory: { inventory_id: "8", inventory_hash: "updated", generation: 4, template_issue_count: 1 },
    })),
    http.get(root + "/pricing-migration-inventories/8/templates", () => HttpResponse.json({
      items: [{ template_id: 7, name: "Standard", template_kind: "standard", updated_at: latest.updated_at,
        base_version: 2, current_cards: [{ ...card, card_role: "standard", input_price: "" }] }],
      next_cursor: null,
    })),
    http.post(root + "/currency-migration-drafts", async ({ request }) => {
      repair(await request.json());
      if (conflict === "chunk") return HttpResponse.json({ migration_operation_id: "repair" });
      return new HttpResponse(null, { status: 409 });
    }),
    http.put(root + "/currency-migration-drafts/:id/chunks/1", async ({ request }) => {
      chunk(await request.json());
      return new HttpResponse(null, { status: 409 });
    }),
  );
  fireEvent.click(restart);
  const input = await screen.findByRole("textbox", { name: "输入价格" });
  expect(draft).toHaveBeenCalledOnce();
  expect(repair).not.toHaveBeenCalled();
  await user.type(input, price);
  fireEvent.click(screen.getByRole("button", { name: "填写缺失价格并继续预览" }));
  expect(await screen.findByRole("alert")).toHaveTextContent(/重新预览/);
  if (conflict === "chunk") expect(chunk.mock.calls[0][0].items[0].cards[0].input_price).toBe(price);
  else expect(chunk).not.toHaveBeenCalled();
  expect(repair).toHaveBeenCalledWith(expect.objectContaining({
    operation_kind: "repair_same_currency", expected_reporting_currency_epoch: 3,
    expected_inventory_id: "8", expected_inventory_hash: "updated", expected_inventory_generation: 4,
    expected_settings_updated_at: latest.updated_at,
  }));
  expect(screen.getByRole("button", { name: "预览影响" })).toBeEnabled();
  fireEvent.click(screen.getByRole("button", { name: "取消" }));
  await waitForClose();
  expect(commit).not.toHaveBeenCalled();
});

it("keeps the original trusted currency on a rejected cutover", async () => {
  const { migrated, draft, commit, waitForClose } = openPreview(() => HttpResponse.json(nextPage));
  rewriteTestServer.use(http.post("/api/settings/costing/currency-migrations/commit", () =>
    HttpResponse.json({ code: "currency_migration_stale" }, { status: 409 }), { once: true }));
  fireEvent.click(await screen.findByRole("button", { name: "确认更换货币" }));
  expect(await screen.findByRole("alert")).toHaveTextContent(/重新预览/);
  expect(screen.getByTestId("currency")).toHaveTextContent("USD");
  expect(migrated).not.toHaveBeenCalled();

  rewriteTestServer.use(
    http.get("/api/settings/costing", () => new HttpResponse(null, { status: 503 }), { once: true }),
    http.get("/api/settings/costing", () => HttpResponse.json({ ...latest, reporting_currency_epoch: "3" })),
  );
  fireEvent.click(screen.getByRole("button", { name: "重新预览影响" }));
  expect(await screen.findByRole("alert")).toHaveTextContent(/未能检查换币影响/);
  expect(draft).toHaveBeenCalledOnce();
  expect(screen.queryByRole("button", { name: "确认更换货币" })).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "预览影响" }));
  expect(await screen.findByRole("button", { name: "确认更换货币" })).toBeEnabled();
  expect(draft).toHaveBeenLastCalledWith(expect.objectContaining({
    target_currency_code: "EUR", target_currency_symbol: "€",
    expected_reporting_currency_epoch: 3, expected_settings_updated_at: latest.updated_at,
  }));
  fireEvent.click(screen.getByRole("button", { name: "取消" }));
  await waitForClose();
  expect(commit).not.toHaveBeenCalled();
  expect(migrated).not.toHaveBeenCalled();
});

it("retries only the settings read when the cutover succeeded before the refresh failed", async () => {
  const { result } = renderHook(() => useCostingSettingsData({
    enabled: false, revision: 1, bumpRevision: vi.fn(), primeReportingCurrency: vi.fn(), setRecentlySavedSection: vi.fn(),
  }));
  const { commit, waitForClose } = openPreview(() => HttpResponse.json(nextPage), result.current.handleCurrencyMigrationCommitted);
  let reads = 0;
  rewriteTestServer.use(http.get("/api/settings/costing", () => ++reads === 1
    ? new HttpResponse(null, { status: 503 })
    : HttpResponse.json({ report_currency_code: "EUR", report_currency_symbol: "€", reporting_currency_epoch: "2" })));
  fireEvent.click(await screen.findByRole("button", { name: "确认更换货币" }));
  expect(await screen.findByRole("alert")).toHaveTextContent(/已更换.*EUR.*刷新/);
  expect(screen.getByTestId("currency")).toHaveTextContent("EUR");
  expect(getActiveReportingCurrencyState()).toEqual({ currency: { code: "EUR", symbol: "€" }, trust: "verified" });
  expect(screen.queryByRole("button", { name: "确认更换货币" })).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "重试刷新" }));
  await waitFor(() => expect(result.current.costingForm.report_currency_code).toBe("EUR"));
  expect(commit).toHaveBeenCalledOnce();
  expect(reads).toBe(2);
  await waitForClose();
});

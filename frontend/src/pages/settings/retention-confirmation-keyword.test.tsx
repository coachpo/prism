import { act, fireEvent, render, renderHook, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { LocaleProvider } from "@/i18n/LocaleProvider";
import { api } from "@/lib/api";
import { clearUserTimezonePreference, getUserTimezonePreference } from "@/lib/timezone";
import type {
  PolicyChangePreflightRequest,
  RetentionAffectedDomain,
  RetentionPreflightResponse,
  RetentionSettingsResponse,
  RetentionSettingsUpdate,
} from "@/lib/types";
import { rewriteTestServer } from "@/test/msw/server";
import { DeleteConfirmDialog } from "./dialogs/DeleteConfirmDialog";
import { RetentionDeletionSection } from "./sections/RetentionDeletionSection";
import { SettingsSaveAction } from "./SettingsSaveAction";
import { useRetentionDeletionData } from "./useRetentionDeletionData";
import { useRetentionPolicy } from "./useRetentionPolicy";
import { SettingsPage } from "../SettingsPage";
import { useCostingSettingsData } from "./useCostingSettingsData";
import { useSettingsPageData } from "./useSettingsPageData";
import { useSettingsPageSectionState } from "./useSettingsPageSectionState";

vi.mock("./useSettingsPageData", () => ({ useSettingsPageData: vi.fn() }));
vi.mock("./useSettingsPageSectionState", () => ({ useSettingsPageSectionState: vi.fn(() => ({ scope: "instance" })) }));
vi.mock("./SettingsProfileTab", () => ({ SettingsProfileTab: () => null }));
vi.mock("./SettingsGlobalTab", () => ({ SettingsGlobalTab: () => null }));
vi.mock("./dialogs/RuleDialog", () => ({ RuleDialog: () => null }));
vi.mock("./dialogs/UserAgentClientRuleDialog", () => ({ UserAgentClientRuleDialog: () => null }));

function affectedDomain(): RetentionAffectedDomain {
  return {
    dataset: "request_logs",
    owner_snapshot: {},
    impact: {
      change: {},
      resolved_cutoff: "2026-07-14T00:00:00Z",
      logical_coverage_after: {
        from_time: "2026-07-14T00:00:00Z",
        to_time: "2026-08-13T00:00:00Z",
        gaps: [],
        accuracy: "exact",
        basis: "owner",
      },
      physical_reclaim_not_before: null,
      matched_rows: { value: "1024", accuracy: "exact", method: "count" },
      retained_rows: { value: "2048", accuracy: "exact", method: "count" },
      matched_logical_bytes: { value: "4096", accuracy: "estimated", basis: "owner" },
      reclaimable_physical_bytes: { value: "4096", accuracy: "estimated", basis: "owner" },
      matched_fraction: "0.33",
      whole_partitions: { count: "0", names_preview: [], names_total_count: "0", truncated: false },
      boundary_partitions: [],
      storage_layers: [],
      consumers: [],
      non_cascades: [],
      semantic_facts_complete: true,
      warnings: [],
    },
  };
}

function preflight(kind: RetentionPreflightResponse["kind"]): RetentionPreflightResponse {
  return {
    preflight_id: "pf_test",
    preflight_token: "token_test",
    kind,
    operation_id: "op-test",
    preflight_attempt_id: "attempt-test",
    scope: "instance",
    request_hash: "hash-test",
    previewed_at: "2026-08-13T00:00:00Z",
    generated_at: "2026-08-13T00:00:00Z",
    expires_at: "2026-08-13T00:05:00Z",
    settings_revision: "4",
    // Protocol constant from the server, deliberately not the localized label.
    confirmation_keyword: "DELETE",
    affected_domains: [affectedDomain()],
  };
}

function retentionSettings(): RetentionSettingsResponse {
  return {
    state: "ready",
    scope: "instance",
    revision: "4",
    updated_at: "2026-08-13T00:00:00Z",
    server_now: "2026-08-13T00:00:00Z",
    policies: {
      request_logs_retention_days: 30,
      statistics_retention_days: 90,
      audit_logs_retention_days: 7,
      loadbalance_events_retention_days: 30,
    },
    recommendations: [],
    policy_generation: {
      request_logs: "1",
      audit_logs: "1",
      usage_request_events: "1",
      loadbalance_events: "1",
    },
    configured_logical_cutoffs: {
      request_logs: null,
      audit_logs: null,
      usage_request_events: null,
      loadbalance_events: null,
    },
    published_retention_floors: {
      request_logs: null,
      audit_logs: null,
      usage_request_events: null,
      loadbalance_events: null,
    },
    retention_source_revision: {},
    actual_coverage: {},
    protection: {},
  };
}

function policyRequests(settings = retentionSettings()) {
  const previews: PolicyChangePreflightRequest[] = [];
  const writes: RetentionSettingsUpdate[] = [];
  rewriteTestServer.use(
    http.get("/api/settings/log-retention", () => HttpResponse.json(settings)),
    http.get("/api/management/jobs", () =>
      HttpResponse.json({ items: [], has_more: false, next_cursor: null, generated_at: settings.server_now }),
    ),
    http.post("/api/maintenance/log-retention/preflights", async ({ request }) => {
      const body = (await request.json()) as PolicyChangePreflightRequest;
      previews.push(body);
      return HttpResponse.json({
        ...preflight("policy_change"), operation_id: body.operation_id, preflight_token: `token-${previews.length}`,
      });
    }),
    http.put("/api/settings/log-retention", async ({ request }) => {
      const body = (await request.json()) as RetentionSettingsUpdate;
      writes.push(body);
      return HttpResponse.json({ settings: { ...settings, revision: "5", policies: body.policies } });
    }),
  );
  return { previews, writes };
}

async function loadPolicy(settings = retentionSettings()) {
  const requests = policyRequests(settings);
  const { result } = renderHook(() => useRetentionDeletionData({ enabled: true }));
  await waitFor(() => expect(result.current.retentionSettings).not.toBeNull());
  return { result, ...requests };
}

function PolicyEditor() {
  const data = useRetentionDeletionData({ enabled: true });
  return (
    <>
      <RetentionDeletionSection {...data} renderSectionSaveState={() => null} />
      <SettingsSaveAction
        saving={data.retentionSettingsSaving}
        blockedReason={data.retentionHasInvalidValue ? "保留天数超出允许范围。" : null}
        pending={data.retentionSettingsDirty ? [{ label: "保留策略", save: data.handleSaveRetentionSettings }] : []}
      />
    </>
  );
}

describe("Retention policy and cleanup confirmation", () => {
  beforeEach(() => {
    clearUserTimezonePreference();
    // Both dialogs render timestamps through `useTimezone`, which reads the
    // costing settings once per mount.
    rewriteTestServer.use(
      http.get("/api/settings/costing", () =>
        HttpResponse.json({
          report_currency_code: "USD",
          report_currency_symbol: "$",
          timezone_preference: "UTC",
          updated_at: "2026-08-13T00:00:00Z",
        }),
      ),
    );
  });

  it.each(["manual_cleanup", "policy_change"] as const)("refreshes the jobs snapshot and %s preview after a timezone save without remounting Settings", async (kind) => {
    const snapshot = (revision: string) => ({
      jobsLoadedAt: "2026-08-13T10:15:00Z",
      costingForm: { expected_updated_at: revision },
    }) as ReturnType<typeof useSettingsPageData>;
    vi.mocked(useSettingsPageData).mockReturnValue(snapshot("2026-08-13T10:10:00Z"));
    const view = () => <LocaleProvider><SettingsPage /></LocaleProvider>;
    const { rerender } = render(view());
    await act(async () => { await getUserTimezonePreference("1:0"); });
    expect(await screen.findByText(/10:15/)).toBeVisible();
    rewriteTestServer.use(http.get("/api/settings/costing", () => HttpResponse.json({ timezone_preference: "Europe/Helsinki" })));
    act(() => clearUserTimezonePreference());
    const saved = snapshot("2026-08-13T10:17:00Z");
    vi.mocked(useSettingsPageData).mockReturnValue(saved);
    rerender(view());
    expect(await screen.findByText(/13:15/)).toBeVisible();
    vi.mocked(useSettingsPageData).mockReturnValue(kind === "manual_cleanup" ? {
      ...saved, deleteConfirmDialogOpen: true, deleteConfirmPhrase: "",
      deleteConfirm: { type: "requests", days: 30, deleteAll: false },
      manualPreflight: preflight(kind), isManualPreflightSemanticallyComplete: true,
    } : {
      ...saved, policyConfirmOpen: true, policyConfirmationPhrase: "",
      policyPreflight: preflight(kind), isPolicyPreflightSemanticallyComplete: true,
    });
    rerender(view());
    expect(await screen.findByText(/预检时间：.*03:00/)).toBeVisible();
    if (kind === "policy_change") {
      expect(screen.getByRole("alertdialog")).toHaveAccessibleDescription(/缩短可查询的历史范围或开启自动清理/);
      expect(screen.getByText(/检查结果有效至：.*03:05/)).toBeVisible();
    }
  });

  it("updates the visible settings snapshot after a timezone save within the same wire second", async () => {
    const updated_at = "2026-08-13T10:14:00Z";
    const current = { report_currency_code: "USD", report_currency_symbol: "$", updated_at };
    let timezone_preference = "UTC";
    const savedRead = vi.fn(() => new HttpResponse(null, { status: 503 }));
    rewriteTestServer.use(
      http.get("/api/models", () => HttpResponse.json([])),
      http.get("/api/settings/costing", () => timezone_preference === "UTC"
        ? HttpResponse.json({ ...current, timezone_preference }) : savedRead()),
      http.put("/api/settings/costing", () => new HttpResponse(null, { status: 409 }), { once: true }),
      http.put("/api/settings/costing", async ({ request }) => {
        timezone_preference = (await request.json() as { timezone_preference: string }).timezone_preference;
        return HttpResponse.json({ ...current, timezone_preference });
      }),
    );
    const options = { enabled: true, revision: 0, bumpRevision: vi.fn(), primeReportingCurrency: vi.fn(), setRecentlySavedSection: vi.fn() };
    const { result } = renderHook(() => useCostingSettingsData(options));
    await waitFor(() => expect(result.current.costingForm.timezone_preference).toBe("UTC"));
    vi.mocked(useSettingsPageData).mockImplementation(() => ({
      ...result.current, auditStorageSummary: { generated_at: "2026-08-13T10:15:00Z" },
    }) as ReturnType<typeof useSettingsPageData>);
    await vi.mocked(useSettingsPageSectionState).withImplementation(
      () => ({ scope: "global" }) as ReturnType<typeof useSettingsPageSectionState>,
      async () => {
        const view = () => <LocaleProvider><SettingsPage /></LocaleProvider>;
        const { rerender } = render(view());
        expect(await screen.findByText(/10:15/)).toBeVisible();
        act(() => result.current.setCostingForm((form) => ({ ...form, timezone_preference: "Europe/Helsinki" })));
        rerender(view());
        expect(screen.getByText(/10:15/)).toBeVisible();
        await act(() => result.current.handleSaveCostingSettings());
        rerender(view());
        expect(options.bumpRevision).not.toHaveBeenCalled();
        expect(screen.getByText(/10:15/)).toBeVisible();
        expect(await getUserTimezonePreference("1:0")).toBe("UTC");
        await act(() => result.current.handleSaveCostingSettings());
        expect(options.bumpRevision).toHaveBeenCalledOnce();
        expect(result.current.costingForm.expected_updated_at).toBe(updated_at);
        expect(screen.getByText(/13:15/)).toBeVisible();
        expect(await getUserTimezonePreference("1:0")).toBe("Europe/Helsinki");
        rerender(view());
        expect(await screen.findByText(/13:15/)).toBeVisible();
        expect(savedRead).not.toHaveBeenCalled();
      },
    );
  });

  it("accepts only the keyword the manual cleanup preflight issued", async () => {
    rewriteTestServer.use(
      http.post("/api/maintenance/log-retention/preflights", () =>
        HttpResponse.json(preflight("manual_cleanup")),
      ),
    );

    const { result } = renderHook(() => useRetentionDeletionData({ enabled: false }));

    act(() => {
      result.current.setCleanupType("requests");
      result.current.setRetentionPreset("30");
    });
    await act(async () => {
      await result.current.handleOpenDeleteConfirm();
    });

    expect(result.current.manualPreflight?.confirmation_keyword).toBe("DELETE");

    act(() => result.current.setDeleteConfirmPhrase("删除"));
    expect(result.current.isDeletePhraseValid).toBe(false);

    act(() => result.current.setDeleteConfirmPhrase("DELETE"));
    expect(result.current.isDeletePhraseValid).toBe(true);
  });

  it("accepts only the keyword the policy-change preflight issued", async () => {
    const { result } = await loadPolicy();

    // Shortening 30 -> 7 days is the destructive transition that forces a
    // preflight plus typed confirmation.
    act(() => result.current.setRetentionDays("request_logs_retention_days", 7));
    expect(result.current.policyIsDestructive).toBe(true);

    await act(async () => {
      await result.current.handleSaveRetentionSettings();
    });
    await waitFor(() => expect(result.current.policyPreflight).not.toBeNull());

    act(() => result.current.setPolicyConfirmationPhrase("删除"));
    expect(result.current.isPolicyPhraseValid).toBe(false);

    act(() => result.current.setPolicyConfirmationPhrase("DELETE"));
    expect(result.current.isPolicyPhraseValid).toBe(true);
  });

  it.each(["", "DELETE"])("requires a fresh preview after cancelling with phrase %j", async (phrase) => {
    const { previews, writes, result } = await loadPolicy();
    act(() => result.current.setRetentionDays("request_logs_retention_days", 7));
    await act(() => result.current.handleSaveRetentionSettings());
    act(() => result.current.setPolicyConfirmationPhrase(phrase));
    act(() => result.current.setPolicyConfirmOpen(false));
    await act(() => result.current.handleSaveRetentionSettings());
    expect(writes).toEqual([]);
    expect(result.current.policyConfirmOpen).toBe(true);
    expect(result.current.policyConfirmationPhrase).toBe("");
    expect(previews).toHaveLength(2);
    act(() => result.current.setPolicyConfirmationPhrase("DELETE"));
    await act(() => result.current.submitRetentionSettings());
    expect(writes).toEqual([{
      operation_id: previews[1].operation_id, expected_revision: "4", policies: previews[1].policies,
      preflight_token: "token-2", confirmation: { keyword: "DELETE" },
    }]);
    expect(result.current.retentionSettingsDirty).toBe(false);
  });

  it("ignores an outstanding preview after editing the draft", async () => {
    const { result } = await loadPolicy();
    act(() => result.current.setRetentionDays("request_logs_retention_days", 7));
    await act(async () => {
      const preview = result.current.handleSaveRetentionSettings();
      result.current.setRetentionDays("request_logs_retention_days", 1);
      await preview;
    });
    expect(result.current.policyConfirmOpen).toBe(false);
    expect(result.current.policyPreflight).toBeNull();
  });

  it("does not restore an older revision after a newer read has been edited", async () => {
    let release!: (value: RetentionSettingsResponse) => void;
    const pending = new Promise<RetentionSettingsResponse>((resolve) => { release = resolve; });
    const get = vi.spyOn(api.settings.retention, "get").mockReturnValueOnce(pending)
      .mockResolvedValueOnce({ ...retentionSettings(), revision: "6" });
    try {
      const { result } = renderHook(() => useRetentionPolicy({ enabled: false, onJobsMutation: vi.fn() }));
      let earlier!: Promise<void>;
      act(() => { earlier = result.current.refreshRetentionSettings(); });
      await act(() => result.current.refreshRetentionSettings());
      act(() => result.current.setRetentionDays("request_logs_retention_days", 7));
      await act(async () => { release(retentionSettings()); await earlier; });
      expect(result.current.retentionSettings?.revision).toBe("6");
      expect(result.current.retentionDraft?.request_logs_retention_days).toBe(7);
    } finally {
      get.mockRestore();
    }
  });

  it.each(["preflight", "extend", "confirm"])("refreshes the policy after a concurrent revision conflict at %s", async (phase) => {
    const { result, previews, writes } = await loadPolicy();
    const latest = { ...retentionSettings(), revision: "6" };
    const changed = () => HttpResponse.json({
      code: "retention_settings_changed", detail: "retention settings changed concurrently",
      details: { current_revision: latest.revision, recovery: "refresh" },
    }, { status: 409 });
    rewriteTestServer.use(
      http.get("/api/settings/log-retention", () => HttpResponse.json(latest)),
      phase === "preflight"
        ? http.post("/api/maintenance/log-retention/preflights", changed, { once: true })
        : http.put("/api/settings/log-retention", changed, { once: true }),
    );
    act(() => result.current.setRetentionDays("request_logs_retention_days", phase === "extend" ? 90 : 7));
    await act(() => result.current.handleSaveRetentionSettings());
    if (phase === "confirm") {
      act(() => result.current.setPolicyConfirmationPhrase("DELETE"));
      await act(() => result.current.submitRetentionSettings());
    }
    await waitFor(() => expect(result.current.retentionSettings?.revision).toBe("6"));
    expect(result.current.retentionSettingsDirty).toBe(false);
    expect(result.current.policyPreflight).toBeNull();
    expect(result.current.policyConfirmationPhrase).toBe("");
    expect(writes).toEqual([]);
    act(() => result.current.setPolicyConfirmOpen(false));
    act(() => result.current.setRetentionDays("request_logs_retention_days", 7));
    await act(() => result.current.handleSaveRetentionSettings());
    expect(previews.at(-1)?.expected_settings_revision).toBe("6");
    expect(result.current.isPolicyPreflightValid).toBe(false);
  });

  it("previews the typed days, never a hidden one-day policy from an empty custom field", async () => {
    HTMLElement.prototype.hasPointerCapture ??= () => false;
    HTMLElement.prototype.scrollIntoView ??= () => {};
    const settings = retentionSettings();
    settings.policies.request_logs_retention_days = null;
    const { previews, writes } = policyRequests(settings);
    const user = userEvent.setup();
    render(<LocaleProvider><PolicyEditor /></LocaleProvider>);
    await user.click(await screen.findByRole("combobox", { name: "请求记录保留期" }));
    await user.click(screen.getByRole("option", { name: "自定义天数" }));
    const save = screen.getByRole("button", { name: /保存更改/ });
    expect(save).toBeDisabled();
    expect(screen.getByRole("spinbutton")).toHaveAccessibleDescription("请输入 1 到 36500 之间的整数。");
    await user.type(screen.getByRole("spinbutton"), "14");
    await user.click(save);
    await waitFor(() => expect(previews[0]?.policies.request_logs_retention_days).toBe(14));
    expect(writes).toEqual([]);
  });

  it("keeps a saved custom field editable through preset digits and blocks invalid input", async () => {
    const settings = retentionSettings();
    settings.policies.request_logs_retention_days = 45;
    const { previews, writes } = policyRequests(settings);
    render(<LocaleProvider><PolicyEditor /></LocaleProvider>);
    const field = await screen.findByRole("spinbutton");
    fireEvent.change(field, { target: { value: "1" } });
    expect(field).toBeInTheDocument();
    fireEvent.change(field, { target: { value: "36501" } });
    const save = screen.getByRole("button", { name: /保存更改/ });
    expect(save).toBeDisabled();
    fireEvent.change(field, { target: { value: "36500" } });
    fireEvent.click(save);
    await waitFor(() => expect(writes[0]?.policies.request_logs_retention_days).toBe(36500));
    expect(previews).toEqual([]);
  });

  it("blocks partial repairs and submits all siblings when explicitly disabling an invalid policy", async () => {
    const settings = retentionSettings();
    settings.state = "repair_required";
    settings.policies = {
      request_logs_retention_days: { state: "repair_required", raw_integer: "36501" },
      statistics_retention_days: { state: "valid", value: 30 },
      audit_logs_retention_days: { state: "valid", value: null },
      loadbalance_events_retention_days: { state: "valid", value: 7 },
    };
    const { previews, writes, result } = await loadPolicy(settings);
    act(() => result.current.setRetentionDays("statistics_retention_days", 90));
    await act(() => result.current.handleSaveRetentionSettings());
    expect(writes).toEqual([]);
    act(() => result.current.setRetentionDays("request_logs_retention_days", null));
    await act(() => result.current.handleSaveRetentionSettings());
    expect(previews).toEqual([]);
    expect(writes[0].policies).toEqual({
      request_logs_retention_days: null, statistics_retention_days: 90,
      audit_logs_retention_days: null, loadbalance_events_retention_days: 7,
    });
  });

  it("names the server keyword and preserves cleanup limits in plain language", async () => {
    const preview = preflight("manual_cleanup");
    preview.affected_domains[0].impact.warnings = ["手动清理不享受 scheduled query-token grace"];
    preview.affected_domains[0].impact.non_cascades = [{ dataset: "audit_logs", effect: "preserved", retained_rows: { value: "2", accuracy: "exact", method: "count" } }];
    render(
      <LocaleProvider>
        <DeleteConfirmDialog
          deleteConfirm={{ type: "requests", days: 30, deleteAll: false }}
          open
          setDeleteConfirm={vi.fn()}
          deleteConfirmPhrase=""
          setDeleteConfirmPhrase={vi.fn()}
          handleBatchDelete={vi.fn()}
          deleting={false}
          isDeletePhraseValid={false}
          preflightSemanticsComplete
          preflight={preview}
        />
      </LocaleProvider>,
    );

    expect(await screen.findByText("输入 DELETE 以继续")).toBeTruthy();
    expect(screen.getByRole("textbox")).toHaveAttribute("placeholder", "DELETE");
    // 删除不可逆：确认按钮要说清删的是什么，不能是一个裸「删除」。
    expect(screen.getByRole("button", { name: "删除请求记录" })).toBeTruthy();
    expect(screen.getByText("详细请求记录不会随本次操作一起删除。")).toBeVisible();
    expect(screen.getByText("手动清理不会等待正在进行的历史查询结束，这些查询可能无法继续读取待清理数据。")).toBeVisible();
    expect(screen.queryByText(/scheduled query-token|audit_logs/)).not.toBeInTheDocument();
  });

  it("states that a discarded preflight voids the confirmation instead of showing a dead input", () => {
    render(
      <LocaleProvider>
        <DeleteConfirmDialog
          deleteConfirm={{ type: "requests", days: 30, deleteAll: false }}
          open
          setDeleteConfirm={vi.fn()}
          deleteConfirmPhrase=""
          setDeleteConfirmPhrase={vi.fn()}
          handleBatchDelete={vi.fn()}
          deleting={false}
          isDeletePhraseValid={false}
          preflightSemanticsComplete={false}
          preflight={null}
        />
      </LocaleProvider>,
    );

    expect(screen.queryByRole("textbox")).toBeNull();
    expect(screen.getByText("本次影响检查已失效，不能继续确认。请关闭此窗口，重新检查后再操作。")).toBeTruthy();
  });
});

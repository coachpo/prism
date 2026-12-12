import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { afterEach, expect, it, vi } from "vitest";
import { toast } from "sonner";
import { useModelDetailFeatureData } from "@/features/models/detail/useModelDetailFeatureData";
import { entryModelListItem, terminalTargetRow } from "@/features/models/modelExitMapping.test-fixtures";
import { LocaleProvider } from "@/i18n/LocaleProvider";
import { api, ApiError } from "@/lib/api";
import { clearSharedReferenceData } from "@/lib/referenceData";
import { rewriteTestServer } from "@/test/msw/server";
import { TooltipProvider } from "@/components/ui/tooltip";
import { ConnectionDialog } from "./ConnectionDialog";
import { useModelDetailConnectionSubmit } from "./useModelDetailConnectionSubmit";
import { useModelDetailDialogState } from "./useModelDetailDialogState";

function InlineDialog() {
  const state = useModelDetailDialogState({ apiFamily: "gemini", globalEndpoints: [], ownerModelID: "entry" });
  const submit = useModelDetailConnectionSubmit({
    ...state, id: "1", revision: 1, model: null, modelApiFamily: "gemini", createMode: "new",
    applyTargets: vi.fn(), commitConnection: vi.fn(),
  });
  return <ConnectionDialog {...state} {...submit} apiFamily="gemini" isOpen onOpenChange={vi.fn()}
    globalEndpoints={[]} pricingTemplates={[]} createMode="new" />;
}

afterEach(() => {
  clearSharedReferenceData();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

function AttachmentDialog({ endpointId, refreshDiagnostics, onRead }: {
  endpointId: number | null;
  refreshDiagnostics?: () => void;
  onRead?: (request: Promise<void>) => void;
}) {
  const searchParams = new URLSearchParams(endpointId === null ? "" : `action=create-terminal-target&endpoint_id=${endpointId}`);
  const data = useModelDetailFeatureData({ modelId: "1", searchParams, setSearchParams: vi.fn(), refreshDiagnostics });
  if (!data.model) return null;
  return <>
    <button onClick={() => data.openConnectionDialog()}>New</button>
    <button onClick={() => data.openConnectionDialog(data.connections[0])}>Edit</button>
    <button onClick={() => { const read = data.retryLoad(); onRead?.(read); }}>Refresh</button>
    <button onClick={() => onRead?.(data.refreshCatalogPricingReads())}>Refresh pricing</button>
    <output>{data.model.access_targets.map(target => target.connection?.name).join(", ")}</output>
    <div data-testid="target-models">{data.targetModelsForApiFamily.map(model => model.model_id).join(", ")}</div>
    <ConnectionDialog {...data} apiFamily={data.model.api_family} ownerOpenAIAcceptedFormat={data.model.openai_accepted_format}
      prefillConnections={data.targetConnectionsForApiFamily} isOpen={data.isConnectionDialogOpen} onOpenChange={data.setIsConnectionDialogOpen} />
  </>;
}

function renderAttachment(family: "openai" | "gemini", endpointId: number | null = 102, refreshDiagnostics?: () => void, onRead?: (read: Promise<void>) => void) {
  vi.stubGlobal("ResizeObserver", class { observe() {} unobserve() {} disconnect() {} });
  HTMLElement.prototype.hasPointerCapture ??= () => false;
  HTMLElement.prototype.scrollIntoView ??= () => {};
  const mode = family === "openai" ? "responses_only" : null;
  const targets = [1, 2].map((id) => {
    const row = terminalTargetRow(id, id - 1, { upstreamModelId: "upstream" });
    Object.assign(row.connection!, { api_family: family, openai_text_capability: mode, auth_type: family === "gemini" ? "gemini_api_key" : null });
    return row;
  });
  const model = { ...entryModelListItem([targets[0]]), api_family: family, openai_accepted_format: mode };
  const submitted = vi.fn();
  rewriteTestServer.use(
    http.get("/api/models", () => HttpResponse.json([model])),
    http.get("/api/models/1", () => HttpResponse.json(model)),
    http.get("/api/models/1/connections", () => HttpResponse.json(model.access_targets.map(target => target.connection))),
    http.get("/api/models/1/targets", () => HttpResponse.json(model.access_targets)),
    http.get("/api/endpoints", () => HttpResponse.json(targets.map(target => target.connection?.endpoint))),
    http.get("/api/loadbalance/current-state", () => HttpResponse.json({ items: [] })),
    http.get("/api/loadbalance/strategies", () => HttpResponse.json([])),
    http.get("/api/pricing-templates", () => HttpResponse.json([])),
    http.patch("/api/models/1/connections/:id", async ({ request }) => {
      submitted(await request.json());
      targets[0].connection!.name = "updated";
      return HttpResponse.json({ connection: targets[0].connection, configuration_warnings: [] });
    }),
    http.post("/api/models/1/connections", async ({ request }) => {
      submitted(await request.json());
      model.access_targets.push(targets[1]);
      return HttpResponse.json({ connection: targets[1].connection, access_targets: targets, configuration_warnings: [] }, { status: 201 });
    }),
  );
  render(<LocaleProvider><TooltipProvider><AttachmentDialog endpointId={endpointId} refreshDiagnostics={refreshDiagnostics} onRead={onRead} /></TooltipProvider></LocaleProvider>);
  return submitted;
}

it.each([
  ["openai", { openai_text_capability: "responses_only" }],
  ["gemini", { auth_type: "gemini_api_key" }],
] as const)("keeps the handoff service during %s prefill and releases it on the next draft", async (family, expected) => {
  const user = userEvent.setup();
  const submitted = renderAttachment(family);
  const endpoint = await screen.findByRole("combobox", { name: "选择服务" });
  await user.click(screen.getByRole("combobox", { name: /从已有/ }));
  await user.click(screen.getByRole("option", { name: "conn-1" }));
  expect(endpoint).toBeDisabled();
  expect(endpoint).toHaveTextContent("endpoint-2");
  await user.click(screen.getByRole("button", { name: "保存服务连接" }));
  await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
  expect(submitted).toHaveBeenCalledOnce();
  expect(submitted).toHaveBeenCalledWith(expect.objectContaining({ ...expected, endpoint_id: 102, upstream_model_id: "upstream" }));
  await user.click(screen.getByRole("button", { name: "New" }));
  expect(screen.getByRole("combobox", { name: "选择服务" })).toBeEnabled();
});

it("refreshes the ordered destinations and routing evidence after editing a binding", async () => {
  const refresh = vi.fn();
  const submitted = renderAttachment("gemini", null, refresh);
  fireEvent.click(await screen.findByRole("button", { name: "Edit" }));
  fireEvent.change(screen.getByDisplayValue("conn-1"), { target: { value: "updated" } });
  fireEvent.click(screen.getByRole("button", { name: "保存服务连接" }));
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  expect(submitted).toHaveBeenCalledWith(expect.objectContaining({ name: "updated" }));
  await waitFor(() => expect(screen.getByRole("status")).toHaveTextContent("updated"));
  expect(refresh).toHaveBeenCalledOnce();
});

it("does not offer to save a handoff for a missing service", async () => {
  const notify = vi.spyOn(toast, "error");
  const submitted = renderAttachment("openai", 999);
  await waitFor(() => expect(notify).toHaveBeenCalledWith(expect.stringContaining("所选内容已不存在")));
  expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  expect(submitted).not.toHaveBeenCalled();
});

it("keeps the latest model choices after a slower connection readback resolves", async () => {
  const child = { ...entryModelListItem([]), id: 2, model_id: "child" };
  let release!: () => void;
  const previous = new Promise<typeof child[]>(resolve => { release = () => resolve([{ ...child, is_enabled: false }]); });
  renderAttachment("openai");
  const save = await screen.findByRole("button", { name: "保存服务连接" });
  vi.spyOn(api.models, "list").mockReturnValueOnce(previous).mockResolvedValueOnce([child]);
  fireEvent.click(save);
  const choices = screen.getByTestId("target-models");
  await waitFor(() => expect(choices).toHaveTextContent("child"));
  await act(async () => { release(); await previous; });
  expect(choices).toHaveTextContent("child");
});

it("closes a committed draft and recovers a failed target read without repeating the write", async () => {
  const warning = vi.spyOn(toast, "warning");
  const error = vi.spyOn(toast, "error");
  const submitted = renderAttachment("openai");
  rewriteTestServer.use(http.get("/api/models/1/targets", () => HttpResponse.json({}, { status: 503 })));
  fireEvent.click(await screen.findByRole("button", { name: "保存服务连接" }));
  await waitFor(() => expect(warning.mock.calls.length + error.mock.calls.length).toBe(1));
  expect(error).not.toHaveBeenCalled();
  expect(warning).toHaveBeenCalledWith(expect.stringMatching(/服务连接已创建.*刷新/));
  expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  fireEvent.click(screen.getByRole("button", { name: "Refresh" }));
  expect(await screen.findByText("conn-1, conn-2")).toBeVisible();
  expect(submitted).toHaveBeenCalledOnce();
});

it("does not replace a refreshed order with a late post-create target read", async () => {
  const previous = [terminalTargetRow(1, 0), terminalTargetRow(2, 1)];
  let release!: () => void;
  const pending = new Promise<typeof previous>(resolve => { release = () => resolve(previous); });
  const read = vi.spyOn(api.models.targets, "list").mockReturnValueOnce(pending);
  renderAttachment("openai");
  fireEvent.click(await screen.findByRole("button", { name: "保存服务连接" }));
  await waitFor(() => expect(read).toHaveBeenCalledOnce());
  const latest = entryModelListItem([terminalTargetRow(2, 0), terminalTargetRow(1, 1)]);
  vi.spyOn(api.models, "get").mockResolvedValueOnce(latest);
  fireEvent.click(screen.getByRole("button", { name: "Refresh" }));
  expect(await screen.findByText("conn-2, conn-1")).toBeVisible();
  await act(async () => { release(); await pending; });
  expect(screen.getByRole("status")).toHaveTextContent("conn-2, conn-1");
});

it.each(["Refresh", "Refresh pricing"])("keeps a later %s when the post-create target read finishes first", async (action) => {
  let detailRead!: Promise<void>;
  let releaseTargets!: () => void;
  const targets = [terminalTargetRow(1, 0), terminalTargetRow(2, 1)];
  const pending = new Promise<typeof targets>(resolve => { releaseTargets = () => resolve(targets); });
  const read = vi.spyOn(api.models.targets, "list").mockReturnValueOnce(pending);
  renderAttachment("openai", 102, undefined, (next) => { detailRead = next; });
  fireEvent.click(await screen.findByRole("button", { name: "保存服务连接" }));
  await waitFor(() => expect(read).toHaveBeenCalledOnce());
  const latest = entryModelListItem([terminalTargetRow(2, 0), terminalTargetRow(1, 1)]);
  let releaseDetail!: () => void;
  vi.spyOn(api.models, "get").mockReturnValueOnce(new Promise(resolve => { releaseDetail = () => resolve(latest); }));
  fireEvent.click(screen.getByRole("button", { name: action }));
  await act(async () => { releaseTargets(); await pending; });
  await act(async () => { releaseDetail(); await detailRead; });
  expect(screen.getByRole("status")).toHaveTextContent("conn-2, conn-1");
});

it.each(["Refresh", "Refresh pricing"])("does not let an earlier %s overwrite a committed binding", async (action) => {
  let read!: Promise<void>;
  renderAttachment("openai", null, undefined, (pending) => { read = pending; });
  const refresh = await screen.findByRole("button", { name: action });
  let release!: () => void;
  const stale = entryModelListItem([terminalTargetRow(1, 0)]);
  vi.spyOn(api.models, "get").mockReturnValueOnce(new Promise(resolve => { release = () => resolve(stale); }));
  vi.spyOn(api.models.connections, "list").mockResolvedValueOnce([stale.access_targets[0].connection!]);
  fireEvent.click(refresh);
  fireEvent.click(screen.getByRole("button", { name: "Edit" }));
  fireEvent.change(screen.getByDisplayValue("conn-1"), { target: { value: "updated" } });
  fireEvent.click(screen.getByRole("button", { name: "保存服务连接" }));
  await waitFor(() => expect(screen.getByRole("status")).toHaveTextContent("updated"));
  await act(async () => { release(); await read; });
  expect(screen.getByRole("status")).toHaveTextContent("updated");
  fireEvent.click(screen.getByRole("button", { name: "Edit" }));
  expect(screen.getByDisplayValue("updated")).toBeVisible();
});

it("reports only a current pricing refresh failure after a binding was saved", async () => {
  let read!: Promise<void>;
  renderAttachment("openai", null, undefined, (pending) => { read = pending; });
  const refresh = await screen.findByRole("button", { name: "Refresh pricing" });
  let reject!: () => void;
  const failure = new Error("read failed");
  vi.spyOn(api.models, "get").mockReturnValueOnce(new Promise((_, fail) => { reject = () => fail(failure); }))
    .mockRejectedValueOnce(failure);
  fireEvent.click(refresh);
  fireEvent.click(screen.getByRole("button", { name: "Edit" }));
  fireEvent.click(screen.getByRole("button", { name: "保存服务连接" }));
  await waitFor(() => expect(screen.getByRole("status")).toHaveTextContent("updated"));
  reject();
  await expect(read).resolves.toBeUndefined();
  fireEvent.click(refresh);
  await expect(read).rejects.toBe(failure);
});

it("ignores an old rejection after editing the service name during a save", async () => {
  vi.stubGlobal("ResizeObserver", class { observe() {} unobserve() {} disconnect() {} });
  let reject!: (error: ApiError) => void;
  const pending = new Promise<never>((_, fail) => { reject = fail; });
  const create = vi.spyOn(api.models.connections, "create").mockReturnValue(pending);
  render(<LocaleProvider><TooltipProvider><InlineDialog /></TooltipProvider></LocaleProvider>);
  const name = screen.getByLabelText("名称");
  const address = screen.getByLabelText("基础 URL");
  fireEvent.change(name, { target: { value: "old-name" } });
  fireEvent.change(address, { target: { value: "https://example.invalid" } });
  fireEvent.change(screen.getByLabelText("API 密钥"), { target: { value: "fixture" } });
  fireEvent.click(screen.getByRole("button", { name: "保存服务连接" }));
  await waitFor(() => expect(create).toHaveBeenCalledOnce());
  fireEvent.submit(name.closest("form")!);
  fireEvent.change(name, { target: { value: "new" } });
  address.focus();
  await act(async () => reject(new ApiError("invalid", 422, {
    field: "endpoint_create.name", reason: "name_too_long", limit: 6,
  })));
  expect(create).toHaveBeenCalledOnce();
  expect(screen.getByRole("button", { name: "保存服务连接" })).toBeEnabled();
  expect(name).toHaveValue("new");
  expect(name).toHaveAttribute("aria-invalid", "false");
  expect(address).toHaveFocus();
});

it.each([
  ["name_too_long", "名称最多 128 个字符"],
  ["name_required", "请为服务填写一个便于识别的名称"],
])("keeps a flat %s error on the inline service name", async (reason, message) => {
  vi.stubGlobal("ResizeObserver", class { observe() {} unobserve() {} disconnect() {} });
  const notify = vi.spyOn(toast, "error");
  const create = vi.spyOn(api.models.connections, "create").mockRejectedValue(new ApiError("request failed", 422, {
    field: "endpoint_create.name", path: "endpoint_create.name", reason, limit: 128, detail: "internal detail",
  }));
  render(<LocaleProvider><TooltipProvider><InlineDialog /></TooltipProvider></LocaleProvider>);
  const name = screen.getByLabelText("名称");
  fireEvent.change(name, { target: { value: "draft" } });
  fireEvent.change(screen.getByLabelText("基础 URL"), { target: { value: "https://example.invalid" } });
  fireEvent.change(screen.getByLabelText("API 密钥"), { target: { value: "fixture" } });
  fireEvent.click(screen.getByRole("button", { name: "保存服务连接" }));
  await waitFor(() => expect(name).toHaveAttribute("aria-invalid", "true"));
  expect(create).toHaveBeenCalledOnce();
  expect(name).toHaveAccessibleDescription(message);
  expect(name).toHaveValue("draft");
  expect(notify).not.toHaveBeenCalled();
  fireEvent.change(name, { target: { value: "corrected" } });
  expect(screen.queryByText(message)).not.toBeInTheDocument();
});

import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { toast } from "sonner";
import { LocaleProvider } from "@/i18n/LocaleProvider";
import { api, ApiError } from "@/lib/api";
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
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

it("ignores an old rejection after editing the service name during a save", async () => {
  vi.stubGlobal("ResizeObserver", class { observe() {} unobserve() {} disconnect() {} });
  let reject!: (error: ApiError) => void;
  const pending = new Promise<never>((_, fail) => { reject = fail; });
  const create = vi.spyOn(api.models.connections, "create").mockReturnValueOnce(pending);
  render(<LocaleProvider><TooltipProvider><InlineDialog /></TooltipProvider></LocaleProvider>);
  const name = screen.getByLabelText("名称");
  const address = screen.getByLabelText("基础 URL");
  fireEvent.change(name, { target: { value: "old-name" } });
  fireEvent.change(address, { target: { value: "https://example.invalid" } });
  fireEvent.change(screen.getByLabelText("API 密钥"), { target: { value: "fixture" } });
  fireEvent.click(screen.getByRole("button", { name: "保存服务连接" }));
  await waitFor(() => expect(create).toHaveBeenCalledOnce());
  fireEvent.change(name, { target: { value: "new" } });
  address.focus();
  await act(async () => reject(new ApiError("invalid", 422, {
    field: "endpoint_create.name", reason: "name_too_long", limit: 6,
  })));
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

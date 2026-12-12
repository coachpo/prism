import { useState } from "react"
import { fireEvent, render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"
import { LocaleProvider } from "@/i18n/LocaleProvider"
import { getStaticMessages } from "@/i18n/staticMessages"
import { api, ApiError } from "@/lib/api"
import type { Endpoint } from "@/lib/types"
import { EndpointDialog } from "./EndpointDialog"
import { useEndpointFormMutations } from "./useEndpointFormMutations"

const copy = getStaticMessages().endpointsUi
const endpoint: Endpoint = {
  id: 21, name: "测试服务", base_url: "https://service.test", has_api_key: true,
  api_key_fingerprint: "test-key", api_key_updated_at: "2026-09-12T00:00:00Z",
  config_revision: 4, created_at: "2026-09-12T00:00:00Z", updated_at: "2026-09-12T00:00:00Z",
}

function Harness({ onContinue = vi.fn(), edit = false }: { onContinue?: (endpoint: Endpoint) => void; edit?: boolean }) {
  const [open, setOpen] = useState(true)
  const forms = useEndpointFormMutations({ commitEndpoints: vi.fn(), references: { addEndpoint: vi.fn(), invalidateEndpoint: vi.fn() } })
  if (edit && !forms.editingEndpoint) return <button onClick={() => forms.setEditingEndpoint(endpoint)}>Edit</button>
  return <LocaleProvider><EndpointDialog open={open} mode={edit ? "edit" : "create"} initialValues={forms.editingEndpoint ?? undefined}
    onOpenChange={setOpen} onSubmit={edit ? forms.handleUpdate : forms.handleCreate} onVerify={forms.handleVerify}
    onContinue={onContinue} serverError={forms.endpointDialogError} fieldErrors={forms.endpointFieldErrors} /></LocaleProvider>
}

function fillDraft() {
  fireEvent.change(screen.getByRole("textbox", { name: /服务名称/ }), { target: { value: endpoint.name } })
  fireEvent.change(screen.getByRole("textbox", { name: /服务接入地址/ }), { target: { value: endpoint.base_url } })
  fireEvent.change(screen.getByLabelText(/API 密钥/), { target: { value: "test-only-key" } })
}

async function selectGoogleKey(user: ReturnType<typeof userEvent.setup>) {
  await user.click(screen.getByRole("combobox", { name: copy.verifyFamily }))
  await user.click(screen.getByRole("option", { name: "Gemini" }))
  await user.click(screen.getByRole("combobox", { name: "认证方式" }))
  await user.click(screen.getByRole("option", { name: "Google 官方服务（API 密钥）" }))
}

describe("service save workflow", () => {
  it("validates before either action and keeps save independent of verification", async () => {
    const create = vi.spyOn(api.endpoints, "create").mockResolvedValue(endpoint)
    const verify = vi.spyOn(api.endpoints, "verify")
    render(<Harness />)
    fireEvent.click(screen.getByRole("button", { name: copy.saveAndVerify }))
    expect(await screen.findByText(copy.nameRequired)).toBeVisible()
    expect(screen.getByText(copy.baseUrlInvalid)).toBeVisible()
    expect(create).not.toHaveBeenCalled()
    fillDraft()
    fireEvent.change(screen.getByRole("textbox", { name: /服务接入地址/ }), { target: { value: `${endpoint.base_url}/v1` } })
    expect(screen.getByText(copy.baseUrlVersionWarning)).toBeVisible()
    fireEvent.click(screen.getByRole("button", { name: copy.useServiceRoot }))
    expect(screen.getByRole("textbox", { name: /服务接入地址/ })).toHaveValue(endpoint.base_url)
    fireEvent.click(screen.getByRole("button", { name: copy.saveAndVerify }))
    expect(await screen.findByRole("alert")).toHaveTextContent(copy.verifyFamilyRequired)
    fireEvent.click(screen.getByRole("button", { name: copy.saveOnly }))
    expect(await screen.findByText(copy.savedTitle)).toBeVisible()
    expect(verify).not.toHaveBeenCalled()
    expect(create).toHaveBeenCalledTimes(1)
    expect(screen.queryByRole("button", { name: copy.saveOnly })).not.toBeInTheDocument()
    expect(screen.getAllByRole("dialog")).toHaveLength(1)
  })

  it("retains a failed draft and clears the error on successful retry before handing off", async () => {
    const create = vi.spyOn(api.endpoints, "create").mockRejectedValueOnce(new ApiError("sql: secret internal path", 503, {})).mockResolvedValueOnce(endpoint)
    const onContinue = vi.fn()
    render(<Harness onContinue={onContinue} />)
    fillDraft()
    fireEvent.click(screen.getByRole("button", { name: copy.saveOnly }))
    expect(await screen.findByTestId("endpoint-form-server-error")).toHaveTextContent("若刚才保存过内容，请先刷新确认结果")
    expect(screen.queryByText(/sql:/)).not.toBeInTheDocument()
    expect(screen.getByRole("textbox", { name: /服务名称/ })).toHaveValue(endpoint.name)
    expect(screen.getByLabelText(/API 密钥/)).toHaveValue("test-only-key")
    fireEvent.click(screen.getByRole("button", { name: copy.saveOnly }))
    await screen.findByText(copy.savedTitle)
    expect(screen.queryByTestId("endpoint-form-server-error")).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole("button", { name: getStaticMessages().endpointsPage.attachToModel }))
    expect(onContinue).toHaveBeenCalledWith(endpoint)
    expect(create).toHaveBeenCalledTimes(2)
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument())
  })

  it.each([
    ["OpenAI", false, { api_family: "openai" }],
    ["Gemini", false, { api_family: "gemini" }],
    ["Gemini", true, { api_family: "gemini", auth_type: "gemini_api_key" }],
    ["Anthropic", true, { api_family: "anthropic" }],
  ] as const)("retries the saved %s revision without another create (selected Google key: %s)", async (label, selectedGoogleKey, probe) => {
    HTMLElement.prototype.hasPointerCapture ??= () => false
    HTMLElement.prototype.setPointerCapture ??= () => {}
    HTMLElement.prototype.releasePointerCapture ??= () => {}
    HTMLElement.prototype.scrollIntoView ??= () => {}
    const user = userEvent.setup()
    const create = vi.spyOn(api.endpoints, "create").mockResolvedValue(endpoint)
    const auth_type = "auth_type" in probe ? probe.auth_type : probe.api_family
    const verify = vi.spyOn(api.endpoints, "verify").mockResolvedValue({ endpoint_id: endpoint.id, api_family: probe.api_family, auth_type, config_revision: 4, api_key_fingerprint: "test-key", is_current: true, outcome: "unreachable", probe_path: "/internal-probe", upstream_status: null, duration_ms: 1, error_summary: "dial tcp internal.test: sql" })
    render(<Harness />)
    fillDraft()
    if (selectedGoogleKey) await selectGoogleKey(user)
    if (!selectedGoogleKey || label !== "Gemini") {
      await user.click(screen.getByRole("combobox", { name: copy.verifyFamily }))
      await user.click(screen.getByRole("option", { name: label }))
    }
    if (label !== "Gemini") expect(screen.queryByRole("combobox", { name: "认证方式" })).not.toBeInTheDocument()
    await user.click(screen.getByRole("button", { name: copy.saveAndVerify }))
    expect(await screen.findByTestId("verify-result")).toHaveTextContent("无法连接模型服务")
    expect(verify).toHaveBeenCalledWith(endpoint.id, { ...probe, expected_config_revision: 4 })
    expect(create.mock.calls[0][0]).not.toHaveProperty("auth_type")
    expect(create).toHaveBeenCalledTimes(1)
    expect(screen.queryByText(/internal/)).not.toBeInTheDocument()
    expect(screen.getByRole("button", { name: copy.returnToServices })).toBeEnabled()
    await user.click(screen.getByRole("button", { name: copy.verifyRetry }))
    await waitFor(() => expect(verify).toHaveBeenCalledTimes(2))
    expect(verify).toHaveBeenLastCalledWith(endpoint.id, { ...probe, expected_config_revision: 4 })
    expect(create).toHaveBeenCalledTimes(1)
  })

  it("retries with the current service revision and the same Gemini scheme, without re-saving the edit", async () => {
    HTMLElement.prototype.hasPointerCapture ??= () => false
    HTMLElement.prototype.scrollIntoView ??= () => {}
    const user = userEvent.setup()
    const update = vi.spyOn(api.endpoints, "update").mockResolvedValue({ ...endpoint, config_revision: 5 })
    const changed = { ...endpoint, name: "变更后的服务", base_url: "https://replacement.test", config_revision: 6 }
    const verify = vi.spyOn(api.endpoints, "verify")
      .mockRejectedValueOnce(new ApiError("stale", 409, { detail: { code: "endpoint_config_changed", endpoint: changed } }))
      .mockResolvedValueOnce({ endpoint_id: endpoint.id, api_family: "gemini", auth_type: "gemini_api_key", config_revision: 6, api_key_fingerprint: "test-key", is_current: true, outcome: "verified", probe_path: "/v1beta/models", upstream_status: 200, duration_ms: 1, error_summary: null })
    render(<Harness edit />)
    await user.click(screen.getByRole("button", { name: "Edit" }))
    await selectGoogleKey(user)
    await user.click(screen.getByRole("button", { name: copy.saveAndVerify }))
    expect(await screen.findByTestId("verify-result-error")).toHaveTextContent(copy.verifyResultConfigChanged)
    expect(screen.getByTestId("endpoint-form")).toHaveTextContent(changed.base_url)
    expect(screen.getByTestId("endpoint-form")).toHaveTextContent(changed.name)
    expect(screen.queryByText(endpoint.base_url)).not.toBeInTheDocument()
    expect(verify).toHaveBeenCalledOnce()
    expect(update.mock.calls[0][1]).not.toHaveProperty("auth_type")
    await user.click(screen.getByRole("button", { name: copy.verifyRetry }))
    expect(await screen.findByTestId("verify-result")).toHaveTextContent(copy.verifyResultVerified)
    expect(update).toHaveBeenCalledOnce()
    expect(verify.mock.calls.map(([, request]) => request)).toEqual([5, 6].map(expected_config_revision => ({
      api_family: "gemini", auth_type: "gemini_api_key", expected_config_revision,
    })))
  })

  it("hands off the displayed service after a verification conflict without probing again", async () => {
    HTMLElement.prototype.hasPointerCapture ??= () => false
    HTMLElement.prototype.scrollIntoView ??= () => {}
    const user = userEvent.setup()
    const current = { ...endpoint, config_revision: 5, base_url: "https://updated.test" }
    const create = vi.spyOn(api.endpoints, "create").mockResolvedValue(endpoint)
    const verify = vi.spyOn(api.endpoints, "verify").mockRejectedValueOnce(
      new ApiError("stale", 409, { detail: { code: "endpoint_config_changed", endpoint: current } }),
    )
    const onContinue = vi.fn()
    render(<Harness onContinue={onContinue} />)
    fillDraft()
    await selectGoogleKey(user)
    await user.click(screen.getByRole("button", { name: copy.saveAndVerify }))
    expect(await screen.findByText(current.base_url)).toBeVisible()
    await user.click(screen.getByRole("button", { name: getStaticMessages().endpointsPage.attachToModel }))
    expect(onContinue).toHaveBeenCalledExactlyOnceWith(current)
    expect(create).toHaveBeenCalledOnce()
    expect(verify).toHaveBeenCalledOnce()
  })
})

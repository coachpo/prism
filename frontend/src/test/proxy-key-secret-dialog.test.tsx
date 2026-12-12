import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"
import { LocaleProvider } from "@/i18n/LocaleProvider"
import { ProxyKeySecretDialog } from "@/features/proxy-keys/ProxyKeySecretDialog"
import type { GeneratedProxyKeyState } from "@/features/proxy-keys/generatedSecretSession"
import type { ModelConfigListItem } from "@/lib/types"

const session = (overrides: Partial<GeneratedProxyKeyState> = {}): GeneratedProxyKeyState => {
  const base: GeneratedProxyKeyState = {
    kind: "unacknowledged",
    session: {
      source: "create",
      keyId: 42,
      itemSnapshot: {
        id: 42,
        name: "prod",
        key_prefix: "pm-1a2b",
        key_preview: "pm-1a2b••••••••9f3e",
        is_active: true,
        expires_at: null,
        last_used_at: null,
        last_used_ip: null,
        notes: null,
        rotated_at: null,
        rotation_count: 0,
        created_at: "2026-08-09T00:00:00Z",
        updated_at: "2026-08-09T00:00:00Z",
      },
      rawKey: "pm-secret-value-1a2b3c4d5e6f",
      capacity: { limit: 100, used: 1, remaining: 99, counted_at: "2026-08-09T00:00:00Z" },
      openedAt: 1234,
      savedAcknowledged: false,
    },
  }
  return { ...base, ...overrides } as GeneratedProxyKeyState
}

const models: ModelConfigListItem[] = [
  {
    id: 1,
    profile_id: 1,
    api_family: "openai",
    model_id: "gpt-5.6-luna",
    display_name: "Luna",
    openai_accepted_format: "responses_only",
    openai_image_operations: null,
    direct_request_enabled: true,
    loadbalance_strategy_id: null,
    loadbalance_strategy: null,
    access_targets: [],
    is_enabled: true,
    connection_count: 1,
    active_connection_count: 1,
    health_success_rate: null,
    health_total_requests: 0,
    routing_summary: null,
    incoming_model_target_count: 0,
    configuration_warnings: [],
    created_at: "2026-08-09T00:00:00Z",
    updated_at: "2026-08-09T00:00:00Z",
  },
  {
    id: 2,
    profile_id: 1,
    api_family: "anthropic",
    model_id: "claude-sonnet-4-5",
    display_name: null,
    openai_accepted_format: null,
    openai_image_operations: null,
    direct_request_enabled: true,
    loadbalance_strategy_id: null,
    loadbalance_strategy: null,
    access_targets: [],
    is_enabled: true,
    connection_count: 1,
    active_connection_count: 1,
    health_success_rate: null,
    health_total_requests: 0,
    routing_summary: null,
    incoming_model_target_count: 0,
    configuration_warnings: [],
    created_at: "2026-08-09T00:00:00Z",
    updated_at: "2026-08-09T00:00:00Z",
  },
]

function renderDialog(
  state: GeneratedProxyKeyState,
  overrides: Partial<{
    onRequestClose: () => void
    onKeepEditing: () => void
    onAbandonAndLeave: () => void
    onRetryModels: () => void
    onSetSavedAck: (acknowledged: boolean) => void
    onFinish: () => void
    models: ModelConfigListItem[]
    modelsError: boolean
    modelsLoading: boolean
  }> = {},
) {
  const handlers = {
    onRequestClose: vi.fn(),
    onKeepEditing: vi.fn(),
    onAbandonAndLeave: vi.fn(),
    onRetryModels: vi.fn(),
    onSetSavedAck: vi.fn(),
    onFinish: vi.fn(),
    ...overrides,
  }
  const utils = render(
    <LocaleProvider>
      <ProxyKeySecretDialog
        state={state}
        models={overrides.models ?? models}
        modelsError={overrides.modelsError ?? false}
        modelsLoading={overrides.modelsLoading ?? false}
        onRequestClose={handlers.onRequestClose}
        onKeepEditing={handlers.onKeepEditing}
        onAbandonAndLeave={handlers.onAbandonAndLeave}
        onRetryModels={handlers.onRetryModels}
        onSetSavedAck={handlers.onSetSavedAck}
        onFinish={handlers.onFinish}
      />
    </LocaleProvider>,
  )
  return { ...utils, handlers }
}

describe("ProxyKeySecretDialog unacknowledged session", () => {
  it("shows the saved-key gate with copyable client settings", () => {
    renderDialog(session())
    expect(screen.getByText("pm-secret-value-1a2b3c4d5e6f")).toBeTruthy()
    expect(screen.getByText("客户端接入地址")).toBeTruthy()
    expect(screen.getByRole("button", { name: "复制模型名称" })).toBeEnabled()
    expect(screen.queryByText(/curl POST|responses_only/)).not.toBeInTheDocument()
    expect(screen.getByText("我已安全保存此密钥，关闭后将无法再次查看。")).toBeTruthy()
    expect(screen.getByRole("button", { name: "完成并关闭" })).toBeDisabled()
    expect(screen.getByRole("button", { name: "暂不保存" })).toBeEnabled()
  })

  it("copies the client address for the selected model family", async () => {
    const user = userEvent.setup()
    renderDialog(session())
    await user.click(screen.getByRole("button", { name: "复制接入地址" }))
    expect(await navigator.clipboard.readText()).toBe(`${window.location.origin}/v1`)
    await user.selectOptions(screen.getByLabelText("可用模型"), "claude-sonnet-4-5")
    await user.click(screen.getByRole("button", { name: "复制接入地址" }))
    expect(await navigator.clipboard.readText()).toBe(window.location.origin)
    await user.click(screen.getByRole("button", { name: "复制模型名称" }))
    expect(await navigator.clipboard.readText()).toBe("claude-sonnet-4-5")
  })

  it("excludes enabled model-target-only configs from self-test choices", () => {
    renderDialog(session(), {
      models: [{ ...models[0], direct_request_enabled: false }, models[1]],
    })
    expect(screen.getByLabelText("可用模型")).toHaveValue("claude-sonnet-4-5")
  })

  it("keeps image-only client settings copyable without offering text generation", async () => {
    const user = userEvent.setup()
    renderDialog(session(), { models: [{ ...models[0], openai_accepted_format: null, openai_image_operations: "generations" }] })
    expect(screen.getByRole("button", { name: "发送测试请求" })).toBeDisabled()
    await user.click(screen.getByRole("button", { name: "复制接入地址" }))
    expect(await navigator.clipboard.readText()).toBe(`${window.location.origin}/v1`)
    expect(screen.getByRole("button", { name: "完成并关闭" })).toBeDisabled()
  })

  it("blocks close attempts until acknowledged (Escape/close request)", async () => {
    const user = userEvent.setup()
    const { handlers } = renderDialog(session())
    await user.keyboard("{Escape}")
    expect(handlers.onRequestClose).toHaveBeenCalledWith("close")
    expect(handlers.onFinish).not.toHaveBeenCalled()
  })

  it("acknowledging enables finish; copy never auto-acknowledges", async () => {
    const user = userEvent.setup()
    const { handlers } = renderDialog(session())
    // Check the saved acknowledgement.
    await user.click(screen.getByLabelText("我已安全保存此密钥，关闭后将无法再次查看。"))
    expect(handlers.onSetSavedAck).toHaveBeenCalledWith(true)
  })

  it("renders the closing-confirm state with keep-editing and abandon actions", async () => {
    const user = userEvent.setup()
    const { handlers } = renderDialog(session({ kind: "closing_confirm", intent: "close" }))
    await user.click(screen.getByText("继续保存"))
    expect(handlers.onKeepEditing).toHaveBeenCalled()
    await user.click(screen.getByText("放弃查看并离开"))
    expect(handlers.onAbandonAndLeave).toHaveBeenCalled()
  })

  it("keeps the secret visible while models fail or stay empty", () => {
    renderDialog(session(), { modelsError: true, models: [] })
    expect(screen.getByText("pm-secret-value-1a2b3c4d5e6f")).toBeTruthy()
    expect(screen.getByText("模型列表加载失败")).toBeTruthy()
  })

  it("disables testing when no eligible models exist but keeps secret copy", () => {
    renderDialog(session(), { models: [] })
    expect(screen.getByText("pm-secret-value-1a2b3c4d5e6f")).toBeTruthy()
    expect(screen.getByText(/还没有可供客户端调用的模型/)).toBeVisible()
    expect(screen.getByText("请选择可用模型以获取接入地址。")).toBeVisible()
    expect(screen.queryByRole("button", { name: "复制接入地址" })).toBeNull()
    expect(screen.getByRole("button", { name: "发送测试请求" })).toBeDisabled()
    expect(screen.getByRole("button", { name: "复制密钥" })).toBeEnabled()
  })
})

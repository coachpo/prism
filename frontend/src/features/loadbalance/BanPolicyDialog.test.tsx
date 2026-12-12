import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { expect, it, vi } from "vitest"
import { LocaleProvider } from "@/i18n/LocaleProvider"
import type { StrategyPreviewResponse } from "@/lib/types"
import { BanPolicyDialog } from "./BanPolicyDialog"
import { DEFAULT_BAN_POLICY_FORM_VALUES, type BanPolicyFormValues } from "./banPolicySchemas"

const preview = vi.hoisted((): StrategyPreviewResponse => ({
  normalized_policy: {} as StrategyPreviewResponse["normalized_policy"],
  steps: [{ failure_ordinal: 1, cycle_retry_attempt: 1, cumulative_retry_attempt: 1, nominal_delay_ms: 5000, jitter_min_delay_ms: 4000, jitter_max_delay_ms: 6000, cycle_exhausted: false, ban_transition: { mode: "until_reset", duration_seconds: 0 } }],
  shown_step_count: 1, has_more: false, termination_reason: "ban_transition", cycle_exhaustion_after_attempt: 3,
  ban_projection: { mode: "until_reset", cumulative_retry_attempt_threshold: 1, transition_at_cumulative_failure: 1, duration_seconds: 0 },
}))
vi.mock("@/lib/api", async () => ({ ApiError: (await import("@/lib/api/request")).ApiError, api: { loadbalanceStrategies: { preview: async () => preview } } }))

HTMLElement.prototype.hasPointerCapture ??= () => false
HTMLElement.prototype.scrollIntoView ??= () => {}

function renderDialog(initialValues: BanPolicyFormValues = DEFAULT_BAN_POLICY_FORM_VALUES) {
  render(<LocaleProvider><BanPolicyDialog
    editingStrategy={null} initialValues={initialValues} open saving={false} saveError={null}
    onClose={vi.fn()} onOpenChange={vi.fn()} onSave={vi.fn()}
  /></LocaleProvider>)
}

// The preview's loading state is a status region too, so read what every one of them says.
const announced = () => screen.getAllByRole("status").map((region) => region.textContent).join("\n")

it("announces a ban mode switch with the mode label, never the mode value", async () => {
  const user = userEvent.setup()
  renderDialog()
  await user.click(screen.getByRole("combobox", { name: "封禁模式" }))
  await user.click(screen.getByRole("option", { name: "直到重置" }))
  expect(announced()).toContain("直到重置")
  expect(announced()).not.toContain("until_reset")
})

it("announces a system-adjusted field with the field label, never the field key", async () => {
  const user = userEvent.setup()
  renderDialog({ ...DEFAULT_BAN_POLICY_FORM_VALUES, ban_mode: "temporary", ban_cumulative_retry_attempt_threshold: 2, ban_duration_seconds: 900 })
  await user.click(screen.getByRole("button", { name: "一键同步为 3" }))
  expect(announced()).toContain("累计重试次数阈值")
  expect(announced()).not.toContain("ban_cumulative_retry_attempt_threshold")
})

it("labels the previewed ban mode, never showing the mode value", async () => {
  renderDialog()
  expect(await screen.findByText(/^封禁投影/)).toHaveTextContent("封禁投影：直到重置")
  expect(screen.getByText("触发直到重置封禁")).toBeInTheDocument()
  expect(screen.queryByText(/until_reset/)).not.toBeInTheDocument()
})

it("explains an invalid draft in the preview without raw validation output", async () => {
  renderDialog({ ...DEFAULT_BAN_POLICY_FORM_VALUES, ban_mode: "temporary", ban_cumulative_retry_attempt_threshold: 2, ban_duration_seconds: 900 })
  expect(await screen.findByText("填写有效的值后会显示效果预览。")).toBeInTheDocument()
  expect(screen.queryByRole("alert")).not.toBeInTheDocument()
  expect(screen.queryByText(/ban_cumulative_retry_attempt_threshold/)).not.toBeInTheDocument()
})

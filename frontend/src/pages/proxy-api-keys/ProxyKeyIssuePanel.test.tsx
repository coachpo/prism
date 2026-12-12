import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { useState } from "react"
import { expect, it, vi } from "vitest"
import { LocaleProvider } from "@/i18n/LocaleProvider"
import type { ResolvedExpiryInput } from "./ProxyKeyExpiryField"
import { ProxyKeyIssuePanel } from "./ProxyKeyIssuePanel"

vi.mock("@/hooks/useTimezone", () => ({ useTimezone: () => ({ timezone: "UTC", loading: false }) }))
// The checkbox inside a form measures its hidden input; jsdom has no ResizeObserver.
vi.stubGlobal("ResizeObserver", class { observe() {} unobserve() {} disconnect() {} })

const ignore = () => {}

function IssueSheet() {
  const [expiresAt, setExpiresAt] = useState("")
  const [resolved, setResolved] = useState<ResolvedExpiryInput | null>(null)
  return <LocaleProvider><ProxyKeyIssuePanel
    authAvailable capacity={{ limit: 10, used: 1, remaining: 9, counted_at: "2026-08-26T00:00:00Z" }} createDisabled={false}
    creatingProxyKey={false} handleCreateSubmit={ignore} onOpenChange={ignore} open proxyKeyLimit={10} remainingKeys={9}
    proxyKeyName="ci" proxyKeyNotes="" setProxyKeyName={ignore} setProxyKeyNotes={ignore}
    proxyKeyExpiresAt={expiresAt} proxyKeyExpiresResolved={resolved} setProxyKeyExpiresAt={setExpiresAt} setProxyKeyExpiresResolved={setResolved}
  /></LocaleProvider>
}

it("clearing a chosen expiry returns the field to never-expires instead of keeping the stale date", async () => {
  const user = userEvent.setup()
  render(<IssueSheet />)
  await user.click(screen.getByLabelText("永不过期"))
  await user.type(screen.getByLabelText("过期时间"), "2026-08-09T15:30")
  await user.click(screen.getByRole("button", { name: "清除过期时间" }))
  expect(screen.getByRole("checkbox", { name: "永不过期" })).toBeChecked()
  expect(screen.queryByDisplayValue("2026-08-09T15:30")).not.toBeInTheDocument()
  await user.click(screen.getByLabelText("永不过期"))
  expect(screen.getByLabelText("过期时间")).toHaveValue("")
})

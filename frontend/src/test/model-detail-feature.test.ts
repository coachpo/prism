import { describe, expect, it } from "vitest"
import { moveConnectionInList } from "@/pages/model-detail/connectionCollectionState"
import { modelDetailSearchSchema, normalizeModelDetailTab } from "@/features/models/detail/modelDetailSchemas"
import type { Connection } from "@/lib/types"
import { canCopyTerminalTargetToModel } from "@/pages/model-detail/terminalTargetCopyCompatibility"
import { buildConnectionDraftPayload, buildConnectionUpdatePayload } from "@/pages/model-detail/connectionDataSupport"
import {
  createDefaultConnectionForm,
  createEditConnectionForm,
} from "@/pages/model-detail/useModelDetailDialogState"

function createConnection(id: number, priority: number, name: string): Connection {
  return {
    id,
    profile_id: 1,
    model_config_id: 42,
    api_family: "openai",
    endpoint_id: id + 100,
    endpoint: undefined,
    is_active: true,
    priority,
    name,
    auth_type: null,
    upstream_model_id: null,
    custom_headers: null,
    custom_headers_redacted: null,
    openai_text_capability: "responses_only",
    openai_image_capability: null,
    custom_request_parameters: null,
    routing_schedule: null,
    routing_schedule_state: null,
    pricing_template_id: null,
    qps_limit: null,
    max_in_flight_non_stream: null,
    max_in_flight_stream: null,
    pricing_template: null,
    created_at: "2026-06-11T00:00:00Z",
    updated_at: "2026-06-11T00:00:00Z",
  }
}

describe("model detail feature contracts", () => {
  it("normalizes dead tab search away and keeps one-shot parameters only", () => {
    // Old ?tab=connections|events URLs normalize to the canonical default tab.
    expect(modelDetailSearchSchema.parse({ tab: "events" })).toEqual({ tab: "connections" })
    expect(modelDetailSearchSchema.parse({ tab: "connections" })).toEqual({ tab: "connections" })
    expect(modelDetailSearchSchema.parse({ tab: "stale" })).toEqual({ tab: "connections" })
    expect(normalizeModelDetailTab("events")).toBe("connections")
    // Supported one-shot parameters survive; endpoint_id is only legal with
    // the create-terminal-target action.
    expect(modelDetailSearchSchema.parse({ action: "create-terminal-target", endpoint_id: "3", focus_connection_id: "15" })).toMatchObject({
      action: "create-terminal-target",
      endpoint_id: "3",
      focus_connection_id: "15",
    })
    expect(modelDetailSearchSchema.parse({ focus_connection_id: "15" })).toMatchObject({ focus_connection_id: "15" })
  })

  it("optimistic reorder helper resequences priorities and preserves rollback input", () => {
    const previous = [
      createConnection(501, 0, "Primary"),
      createConnection(502, 1, "Secondary"),
      createConnection(503, 2, "Tertiary"),
    ]

    const next = moveConnectionInList(previous, 0, 2)

    expect(next.map((connection) => [connection.id, connection.priority])).toEqual([
      [502, 0],
      [503, 1],
      [501, 2],
    ])
    expect(previous.map((connection) => [connection.id, connection.priority])).toEqual([
      [501, 0],
      [502, 1],
      [503, 2],
    ])
  })

  it("filters copy destinations by strict text equality and image containment", () => {
    const model = {
      api_family: "openai" as const,
      openai_accepted_format: null,
      openai_image_operations: "generations" as const,
    }
    expect(canCopyTerminalTargetToModel(model, null, "generations_and_edits")).toBe(true)
    expect(canCopyTerminalTargetToModel(model, null, null)).toBe(false)
    expect(canCopyTerminalTargetToModel(
      { ...model, openai_accepted_format: "responses_only" },
      null,
      "generations_and_edits",
    )).toBe(false)
    expect(canCopyTerminalTargetToModel(
      { ...model, api_family: "anthropic" },
      null,
      null,
    )).toBe(true)
  })

  it("restores Gemini API key auth and only patches an explicit switch back to Bearer", () => {
    const stored = { ...createConnection(6, 0, "Google"), api_family: "gemini" as const, auth_type: "gemini_api_key", openai_text_capability: null }
    const form = createEditConnectionForm(stored)
    expect(form.auth_type).toBe("gemini_api_key")
    const patch = (auth_type: string) => buildConnectionUpdatePayload(buildConnectionDraftPayload({
      apiFamily: "gemini", createMode: "select", selectedEndpointId: String(stored.endpoint_id),
      newEndpointForm: { name: "", base_url: "", api_key: "" }, connectionForm: { ...form, auth_type },
      headerRows: [], customRequestParametersValue: null, routingScheduleValue: null, editingConnection: stored, endpointSourceDefaultName: null,
    }).payload!, stored)
    expect(patch("gemini_api_key")).not.toHaveProperty("auth_type")
    expect(patch("gemini").auth_type).toBe("gemini")
  })

  it("keeps an image-only owner's absent text capability out of the draft", () => {
    // gpt-image-2 declares openai_accepted_format=null. Substituting a default
    // here made every create and every PATCH — a rename included — fail the
    // backend's strict equality check with a 422.
    expect(createDefaultConnectionForm("openai", null).openai_text_capability).toBeNull()
    const stored = { ...createConnection(6, 0, "image target"), openai_text_capability: null }
    expect(createEditConnectionForm(stored).openai_text_capability).toBeNull()

    const { payload } = buildConnectionDraftPayload({
      apiFamily: "openai",
      createMode: "select",
      selectedEndpointId: "3",
      newEndpointForm: { name: "", base_url: "", api_key: "" },
      connectionForm: createDefaultConnectionForm("openai", null),
      headerRows: [],
      customRequestParametersValue: null,
      routingScheduleValue: null,
      editingConnection: null,
      endpointSourceDefaultName: null,
    })
    expect(payload?.openai_text_capability).toBeNull()
  })
})

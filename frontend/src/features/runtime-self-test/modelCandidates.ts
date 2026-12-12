import type { ModelConfigListItem } from "@/lib/types"

// A direct entry can be usable by an image client without supporting the
// text prompt sent by the dashboard. Keep it selectable for address copying.
export function supportsTextVerification(model: Pick<ModelConfigListItem, "api_family" | "openai_accepted_format">) {
  return model.api_family !== "openai" || model.openai_accepted_format !== null
}

export function runtimeSelfTestModelCandidates(
  models: ModelConfigListItem[],
): ModelConfigListItem[] {
  return models.filter(
    (model) => model.is_enabled && model.direct_request_enabled === true,
  )
}

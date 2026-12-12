import { encodeObserveReturn, type ObserveReturnPayload } from "@/lib/observeReturn"
import type { LoadbalanceEventDetail } from "@/lib/types"
import type { RoutingHealthSearch } from "./routingHealthSearch"

export function eventRequestSearch(detail: LoadbalanceEventDetail, sourceSearch: RoutingHealthSearch) {
  const filters = detail.request_context_filters
  if (!filters || detail.request_context_unavailable_reason != null) return null

  // The validated return token restores the source event context (window,
  // filters, sort, cursor and the opened event) when returning from Requests.
  const observeReturnPayload: ObserveReturnPayload = {
    v: 1,
    event_id: detail.event_id,
    preset: (sourceSearch.preset as ObserveReturnPayload["preset"]) || "24h",
    from_time: typeof sourceSearch.from_time === "string" ? sourceSearch.from_time : undefined,
    to_time: typeof sourceSearch.to_time === "string" ? sourceSearch.to_time : undefined,
    event_type: savedFilter(sourceSearch.event_type),
    event_failure_kind: savedFilter(sourceSearch.event_failure_kind),
    event_admission_reason: savedFilter(sourceSearch.event_admission_reason),
    event_model_id: typeof sourceSearch.event_model_id === "string" ? sourceSearch.event_model_id : undefined,
    event_endpoint_id: typeof sourceSearch.event_endpoint_id === "string" ? sourceSearch.event_endpoint_id : undefined,
    event_terminal_target_id: typeof sourceSearch.event_terminal_target_id === "string" ? sourceSearch.event_terminal_target_id : undefined,
    event_sort_order: sourceSearch.event_sort_order === "asc" ? "asc" : "desc",
    event_cursor: typeof sourceSearch.event_cursor === "string" ? sourceSearch.event_cursor : undefined,
    runtime_model_id: typeof sourceSearch.runtime_model_id === "string" ? sourceSearch.runtime_model_id : undefined,
    runtime_endpoint_id: typeof sourceSearch.runtime_endpoint_id === "string" ? sourceSearch.runtime_endpoint_id : undefined,
    runtime_terminal_target_id: typeof sourceSearch.runtime_terminal_target_id === "string" ? sourceSearch.runtime_terminal_target_id : undefined,
    runtime_cursor: typeof sourceSearch.runtime_cursor === "string" ? sourceSearch.runtime_cursor : undefined,
    runtime_state: savedFilter(sourceSearch.runtime_state),
  }
  return {
    from_time: filters.from_time,
    to_time: filters.to_time,
    // Events identify the model owning the attempted connection, not the
    // client's entry or the request's eventual winner after failover.
    attempt_target_model_id: filters.model_id ?? undefined,
    endpoint_id: filters.endpoint_id?.toString(),
    terminal_target_id: filters.terminal_target_id?.toString(),
    observe_return: encodeObserveReturn(observeReturnPayload),
  }
}

function savedFilter(value: unknown): string | string[] | undefined {
  if (typeof value === "string") return value
  return Array.isArray(value) && value.every(item => typeof item === "string") ? value : undefined
}

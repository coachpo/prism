import type { UsageErrorsResponse } from "@/lib/api/observability";

/**
 * Projects the backend-authored error cohort into the canonical Requests
 * attempts view. Comma joining preserves repeated OR values and `__null__`;
 * separate keys remain an AND conjunction.
 */
export function buildRequestsSearch(
  requestFilters: Record<string, string[]>,
  requestsContext: UsageErrorsResponse["requests_context"],
): Record<string, string> {
  const search: Record<string, string> = {
    view: "attempts",
    query_context: requestsContext.query_context,
  };
  for (const [key, values] of Object.entries(requestFilters)) {
    search[key] = values.join(",");
  }
  return search;
}

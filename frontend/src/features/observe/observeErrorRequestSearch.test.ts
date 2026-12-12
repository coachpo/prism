import { describe, expect, it } from "vitest";

import { buildRequestsSearch } from "@/features/observe/observeErrorRequestSearch";

const requestFilters = {
  row_kind: ["upstream"],
  attempt_result: ["stream_error", "transport_error", "__null__"],
  endpoint_id: ["11", "12"],
};

describe("Observe Errors request-log deep links", () => {
  it.each(["ingress", "final_execution", "route_attempt"] as const)(
    "uses attempts view and preserves the signed repeated cohort for %s",
    (scope) => {
      expect(
        buildRequestsSearch(
          requestFilters,
          {
            view: "attempts",
            query_context: `signed-${scope}`,
            final_from_time: "2026-08-01T00:00:00Z",
            final_to_time: "2026-08-02T00:00:00Z",
            base_request_filters: {},
          },
        ),
      ).toEqual({
        view: "attempts",
        query_context: `signed-${scope}`,
        row_kind: "upstream",
        attempt_result: "stream_error,transport_error,__null__",
        endpoint_id: "11,12",
      });
    },
  );
});

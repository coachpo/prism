import { beforeEach, describe, expect, it, vi } from "vitest";

import { getStaticMessages } from "@/i18n/staticMessages";
import { ApiError } from "@/lib/api/request";

import { downloadRequestLogsCsv } from "./requestLogsCsv";

const mocks = vi.hoisted(() => ({
  exportCsv: vi.fn(),
  toastError: vi.fn(),
}));

vi.mock("@/lib/api", async () => ({
  ApiError: (await import("@/lib/api/request")).ApiError,
  api: { stats: { exportCsv: mocks.exportCsv } },
}));

vi.mock("sonner", () => ({ toast: { error: mocks.toastError } }));

const copy = getStaticMessages().requestLogs;

describe("request log CSV export failures", () => {
  beforeEach(() => {
    vi.spyOn(console, "error").mockImplementation(() => undefined);
    mocks.toastError.mockReset();
  });

  it.each([
    ["the 31-day range limit", new ApiError("x", 422, null, null, "export_range_exceeded"), copy.exportCsvRangeExceeded],
    ["the 100,000-row limit", new ApiError("x", 422, null, null, "request_export_too_large"), copy.exportCsvTooLarge],
    ["another rejected export query", new ApiError("x", 422, null, null, "export_range_required"), copy.exportCsvRejected],
    ["an unavailable server", new ApiError("Prism 暂时无法完成操作。", 503, null), "Prism 暂时无法完成操作。"],
  ])("explains %s in a toast", async (_case, error, reason) => {
    mocks.exportCsv.mockRejectedValueOnce(error);

    await downloadRequestLogsCsv();

    expect(mocks.toastError).toHaveBeenCalledWith(copy.exportCsvFailed, {
      description: reason,
    });
  });
});

import { describe, expect, it, vi } from "vitest";

import { api } from "@/lib/api";
import type { CostingSettingsResponse } from "@/lib/types";
import {
  clearUserTimezonePreference, currentUserTimezonePreference, formatTimezoneOffset,
  formatTimezonePreview, getUserTimezonePreference, primeUserTimezonePreference,
} from "./timezone";

it("keeps the saved timezone when an invalidated preference read finishes later", async () => {
  let release!: (value: CostingSettingsResponse) => void;
  const load = vi.spyOn(api.settings.costing, "get")
    .mockReturnValueOnce(new Promise((resolve) => { release = resolve; }))
    .mockResolvedValueOnce({ timezone_preference: "Europe/Helsinki" } as CostingSettingsResponse);
  const old = getUserTimezonePreference("1:0");
  clearUserTimezonePreference();
  await getUserTimezonePreference("1:0");
  release({ timezone_preference: "UTC" } as CostingSettingsResponse);
  await old;
  expect(await getUserTimezonePreference("1:0")).toBe("Europe/Helsinki");
  expect(load).toHaveBeenCalledTimes(2);
});

it("preserves an explicit browser timezone through a late read, but not a session change", async () => {
  let release!: (value: CostingSettingsResponse) => void;
  const load = vi.spyOn(api.settings.costing, "get")
    .mockReturnValueOnce(new Promise((resolve) => { release = resolve; }))
    .mockResolvedValueOnce({ timezone_preference: "Europe/Riga" } as CostingSettingsResponse);
  const old = getUserTimezonePreference("1:0", true);
  primeUserTimezonePreference(null);
  release({ timezone_preference: "UTC" } as CostingSettingsResponse);
  await old;
  expect(await getUserTimezonePreference("1:0")).toBeNull();
  clearUserTimezonePreference();
  expect(currentUserTimezonePreference()).toBeUndefined();
  expect(await getUserTimezonePreference("1:0")).toBe("Europe/Riga");
  expect(load).toHaveBeenCalledTimes(2);
});

describe("timezone presentation", () => {
  it("keeps IANA daylight-saving offsets tied to the supplied instant", () => {
    expect(formatTimezoneOffset("Europe/Helsinki", new Date("2026-01-15T12:00:00Z"))).toBe("UTC+02:00");
    expect(formatTimezoneOffset("Europe/Helsinki", new Date("2026-07-15T12:00:00Z"))).toBe("UTC+03:00");
  });

  it("formats the preview through the current locale and timezone", () => {
    expect(formatTimezonePreview("UTC", new Date("2026-01-02T03:04:00Z"))).toBe("2026-01-02 03:04");
  });
});

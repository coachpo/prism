import { expect, it, vi } from "vitest";
import { createReferenceDataStore } from "./referenceDataRegistry";

it.each(["clear", "force", "set", "revision"])("does not republish a late lookup after %s", async (action) => {
  let release!: (data: string) => void;
  const pending = new Promise<string>((resolve) => { release = resolve; });
  const load = vi.fn().mockReturnValueOnce(pending).mockResolvedValueOnce("fresh").mockResolvedValue("unexpected reload");
  const store = createReferenceDataStore({ models: { load } });
  const previous = store.get("models", 1);
  const revision = action === "revision" ? 2 : 1;
  if (action === "clear") store.clear();
  if (action === "set") store.set("models", revision, "fresh");
  if (action !== "clear") expect(await store.get("models", revision, action === "force")).toBe("fresh");
  release("stale");
  await previous;
  expect(await store.get("models", revision)).toBe("fresh");
  expect(load).toHaveBeenCalledTimes(action === "set" ? 1 : 2);
});

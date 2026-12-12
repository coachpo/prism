import { act, renderHook, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { afterEach, expect, it, vi } from "vitest";
import { entryModelListItem, terminalTargetRow } from "@/features/models/modelExitMapping.test-fixtures";
import { DEFAULT_BAN_POLICY_FIELDS } from "@/lib/loadbalanceRoutingPolicy";
import { clearSharedReferenceData, getSharedConnectionOptions, getSharedModels, setSharedConnectionOptions, setSharedLoadbalanceStrategies, setSharedModels } from "@/lib/referenceData";
import { rewriteTestServer } from "@/test/msw/server";
import { useModelDeletion } from "./useModelDeletion";
import { useModelEnablementMutations } from "./useModelEnablementMutations";
import { useModelsCollection } from "./useModelsCollection";

afterEach(() => clearSharedReferenceData());

function deferredRequest() {
  let release!: () => void;
  const pending = new Promise<void>(resolve => { release = resolve; });
  return { pending, release, started: vi.fn() };
}

it("does not restore a deleted model from a late pre-delete refresh", async () => {
  const model = seedDetailReferences();
  const { pending: pendingResponse, release, started } = deferredRequest();
  rewriteTestServer.use(http.get("/api/models", async () => {
    started();
    await pendingResponse;
    return HttpResponse.json([model]);
  }, { once: true }));
  const list = renderHook(() => useModelsCollection(0));
  const deletion = renderHook(() => useModelDeletion(list.result.current.retryLoad));
  await waitFor(() => expect(list.result.current.models).toHaveLength(1));
  let pending!: Promise<unknown>;
  act(() => { pending = list.result.current.refreshModels(); });
  await waitFor(() => expect(started).toHaveBeenCalledOnce());
  act(() => deletion.result.current.setDeleteTarget(model));
  await act(() => deletion.result.current.handleDelete());
  expect(deletion.result.current.deleteError).not.toBeNull();
  await act(() => deletion.result.current.handleDelete());
  await waitFor(() => expect(list.result.current.loading).toBe(false));
  expect(list.result.current.loadError).toBeNull();
  expect(list.result.current.models).toEqual([]);
  await act(async () => { release(); await pending; });
  expect(list.result.current.models.map(row => row.id)).toEqual([]);
  expect((await getSharedModels(0)).map(row => row.id)).toEqual([]);
});

function seedSiblings() {
  const removed = seedDetailReferences();
  const sibling = { ...removed, id: 2, model_id: "sibling", is_enabled: true };
  const updated = { ...sibling, is_enabled: false };
  setSharedModels(0, [removed, sibling]);
  rewriteTestServer.use(http.delete("/api/models/1", () => HttpResponse.json({ deleted: true })));
  return { removed, sibling, updated };
}

it("keeps a completed deletion when a sibling update arrives during the reload", async () => {
  const { removed, sibling, updated } = seedSiblings();
  const { pending, release, started } = deferredRequest();
  rewriteTestServer.use(
    http.get("/api/models", async () => {
      started();
      await pending;
      return HttpResponse.json([sibling]);
    }, { once: true }),
    http.get("/api/models", () => HttpResponse.json([updated])),
  );
  const list = renderHook(() => useModelsCollection(0));
  const deletion = renderHook(() => useModelDeletion(list.result.current.retryLoad));
  await waitFor(() => expect(list.result.current.models).toHaveLength(2));
  act(() => deletion.result.current.setDeleteTarget(removed));
  await act(() => deletion.result.current.handleDelete());
  await waitFor(() => expect(started).toHaveBeenCalledOnce());
  act(() => list.result.current.commitModels(rows => rows.map(row => row.id === 2 ? updated : row)));
  release();
  await waitFor(() => expect(list.result.current.loading).toBe(false));
  expect(list.result.current.models.map(row => [row.id, row.is_enabled])).toEqual([[2, false]]);
  expect(list.result.current.loadbalanceStrategies[0].attached_model_count).toBe(0);
  expect((await getSharedModels(0)).map(row => row.id)).toEqual([2]);
});

function failedReloadWithPendingToggle(failedPath: string) {
  const { removed, sibling, updated } = seedSiblings();
  const { pending, release, started } = deferredRequest();
  const recovery = vi.fn(() => HttpResponse.json([updated]));
  let persisted = sibling;
  rewriteTestServer.use(
    http.put("/api/models/2", async () => {
      started();
      await pending;
      persisted = updated;
      return HttpResponse.json({ model: updated, configuration_warnings: [] });
    }),
    http.get(failedPath, () => HttpResponse.json({}, { status: 500 }), { once: true }),
    http.get("/api/models", () => persisted === sibling ? HttpResponse.json([sibling]) : recovery()),
  );
  return { removed, sibling, started, release, recovery };
}

it.each(["/api/models", "/api/loadbalance/strategies"])(
  "does not restore a deleted model on retry after a failed reload and a late sibling write (%s)",
  async failedPath => {
    const { removed, sibling, started, release, recovery } = failedReloadWithPendingToggle(failedPath);
    const list = renderHook(() => useModelsCollection(0));
    const deletion = renderHook(() => useModelDeletion(list.result.current.retryLoad));
    const toggle = renderHook(() => useModelEnablementMutations({ commitModels: list.result.current.commitModels }));
    await waitFor(() => expect(list.result.current.models).toHaveLength(2));
    let write!: Promise<boolean>;
    act(() => { write = toggle.result.current.setModelEnabled(sibling, false); });
    await waitFor(() => expect(started).toHaveBeenCalledOnce());
    act(() => deletion.result.current.setDeleteTarget(removed));
    await act(() => deletion.result.current.handleDelete());
    await waitFor(() => expect(list.result.current.loadError).not.toBeNull());
    await act(async () => { release(); expect(await write).toBe(true); });
    expect(list.result.current.loadError).not.toBeNull();
    expect(recovery).not.toHaveBeenCalled();
    act(() => list.result.current.retryLoad());
    await waitFor(() => expect(list.result.current.loading).toBe(false));
    expect(list.result.current.loadError).toBeNull();
    expect(list.result.current.models.map(row => [row.id, row.is_enabled])).toEqual([[2, false]]);
    expect(list.result.current.loadbalanceStrategies[0].attached_model_count).toBe(0);
    expect((await getSharedModels(0)).map(row => row.id)).toEqual([2]);
    expect(recovery).toHaveBeenCalledOnce();
  },
);

function seedDetailReferences() {
  const strategy = { ...DEFAULT_BAN_POLICY_FIELDS, id: 8, name: "routing", profile_id: 1, legacy_strategy_type: "single" as const,
    attached_model_count: 1, is_default: true, created_at: "t", updated_at: "t" };
  const target = terminalTargetRow(1, 0);
  const model = { ...entryModelListItem([target]), loadbalance_strategy_id: strategy.id, loadbalance_strategy: strategy };
  setSharedModels(0, [model]);
  setSharedConnectionOptions(0, [target.connection!]);
  setSharedLoadbalanceStrategies(0, [strategy]);
  rewriteTestServer.use(
    http.delete("/api/models/1", () => HttpResponse.json({}, { status: 409 }), { once: true }),
    http.delete("/api/models/1", () => HttpResponse.json({ deleted: true })),
    http.get("/api/models", () => HttpResponse.json([])),
    http.get("/api/endpoints/connections", () => HttpResponse.json({ items: [] })),
    http.get("/api/loadbalance/strategies", () => HttpResponse.json([{ ...strategy, attached_model_count: 0 }])),
  );
  return model;
}

it("refreshes the returning list and dependent choices only after a confirmed detail deletion", async () => {
  const model = seedDetailReferences();
  const onDeleted = vi.fn();
  const { result } = renderHook(() => useModelDeletion(onDeleted));
  act(() => result.current.setDeleteTarget(model));
  await act(() => result.current.handleDelete());
  expect(onDeleted).not.toHaveBeenCalled();
  expect(await getSharedModels(0)).toEqual([model]);
  await act(() => result.current.handleDelete());
  expect(onDeleted).toHaveBeenCalledOnce();
  const list = renderHook(() => useModelsCollection(0));
  await waitFor(() => expect(list.result.current.loading).toBe(false));
  expect(list.result.current.loadError).toBeNull();
  expect(list.result.current.models.map(row => row.id)).toEqual([]);
  expect(list.result.current.loadbalanceStrategies[0].attached_model_count).toBe(0);
  expect(await getSharedConnectionOptions(0)).toEqual([]);
});

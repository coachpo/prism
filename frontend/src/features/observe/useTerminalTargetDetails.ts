import { useCallback, useEffect, useRef, useState } from "react";
import { api } from "@/lib/api";
import type { Endpoint } from "@/lib/types";
import type { TerminalTargetStatisticsResponse } from "@/lib/api/observability";
import { useObserveReadCycle } from "./observeReadCycleContext";
import type { ObservePreset } from "./observeSearch";

export type TerminalTargetScope = "final_execution" | "route_attempt";
type TargetPage = { offset: number; limit?: number };
type EndpointRead = {
  basis: string;
  controller: AbortController;
  page: TargetPage;
};
export type EndpointDetail = {
  phase: "loading" | "ready" | "error";
  requestedOffset: number;
  error: string | null;
  response: TerminalTargetStatisticsResponse | null;
};

/** Lazy endpoint observations retain last-good data only within the same scope and preset. */
export function useTerminalTargetDetails(preset: ObservePreset, scope: TerminalTargetScope) {
  const { track, revision } = useObserveReadCycle();
  // null until a list read succeeds: an unread list must not read as an empty one.
  const [endpoints, setEndpoints] = useState<Endpoint[] | null>(null);
  const [endpointsFailed, setEndpointsFailed] = useState(false);
  const [endpointsReloadKey, setEndpointsReloadKey] = useState(0);
  const [expanded, setExpanded] = useState<ReadonlySet<number>>(() => new Set());
  const [snapshot, setSnapshot] = useState<{ basis: string; details: ReadonlyMap<number, EndpointDetail> }>(() => ({ basis: `${preset}:${scope}`, details: new Map() }));
  const basis = `${preset}:${scope}`;
  const details = snapshot.basis === basis ? snapshot.details : new Map<number, EndpointDetail>();
  const reads = useRef(new Map<number, EndpointRead>());

  useEffect(() => {
    const controller = new AbortController();
    void track(api.endpoints.list(controller.signal)).then(items => {
      if (controller.signal.aborted) return;
      setEndpoints(items);
      setEndpointsFailed(false);
    }).catch(() => { if (!controller.signal.aborted) setEndpointsFailed(true); });
    return () => controller.abort();
  }, [endpointsReloadKey, revision, track]);

  const load = useCallback((endpointId: number, requestedPage?: TargetPage) => {
    const last = reads.current.get(endpointId);
    last?.controller.abort();
    const controller = new AbortController();
    // Retry and refresh only the selected page of this endpoint. A new basis
    // starts from the first page even when the same service remains expanded.
    const page = requestedPage ?? (last?.basis === basis ? last.page : { offset: 0 });
    const requestedOffset = page.offset;
    reads.current.set(endpointId, { basis, controller, page });
    const update = (change: (previous?: EndpointDetail) => EndpointDetail) => setSnapshot(previous => {
      const next = new Map(previous.basis === basis ? previous.details : []);
      next.set(endpointId, change(next.get(endpointId)));
      return { basis, details: next };
    });
    update(previous => ({ phase: "loading", requestedOffset, error: null, response: previous?.response ?? null }));
    void track(api.stats.endpointTerminalTargets(endpointId, { preset, scope, ...page }, controller.signal)).then(response => {
      if (!controller.signal.aborted) update(() => ({ phase: "ready", requestedOffset, error: null, response }));
    }).catch((error: unknown) => {
      if (!controller.signal.aborted) update(previous => ({ phase: "error", requestedOffset, error: error instanceof Error ? error.message : String(error), response: previous?.response ?? null }));
    });
  }, [basis, preset, scope, track]);

  useEffect(() => {
    const currentReads = reads.current;
    for (const id of currentReads.keys()) load(id);
    return () => { for (const read of currentReads.values()) read.controller.abort(); };
  }, [load, revision]);

  const toggleEndpoint = (id: number) => {
    const next = new Set(expanded);
    if (next.has(id)) next.delete(id);
    else {
      next.add(id);
      if (!details.get(id) || details.get(id)?.phase === "error") load(id);
    }
    setExpanded(next);
  };
  return { endpoints, endpointsFailed, retryEndpoints: () => setEndpointsReloadKey(value => value + 1), expanded, details, load, toggleEndpoint };
}

import { useCallback, useEffect, useRef, useState } from "react";
import { toast } from "sonner";

import { api } from "@/lib/api";
import { ApiError } from "@/lib/api/request";
import { getStaticMessages } from "@/i18n/staticMessages";
import type { QueryCoverage, RequestLogListItem } from "@/lib/types";
import type { ChainIngressItem, ChainResponse } from "@/lib/types/request-logs";
import type { RequestLogPageState } from "./queryParams";
import {
  buildRequestLogQueryParams,
  EMPTY_REQUEST_LOG_FILTER_OPTIONS,
  requestLogQuerySignature,
  type RequestLogFilterOptions,
} from "./requestLogQuery";
import {
  appendUniqueRequestItems,
  flattenChainItems,
  mergeChainRowPage,
} from "./requestLogChainProjection";

interface RequestLogsLoadFailure {
  message: string;
  stale: boolean;
}

export type ChainRowReadState = { pending: boolean; error: string | null };

interface UseRequestLogIngressChainsParams {
  revision: number;
  state: RequestLogPageState;
  enabled: boolean;
  setChainCursor: (cursor: string) => void;
}

function cursorRejected(error: unknown, kind: "chain" | "row") {
  if (!(error instanceof ApiError)) return false;
  if (error.status === 400) return error.code === `${kind}_cursor_invalid`;
  if (error.status === 422) return error.code === `${kind}_cursor_scope_mismatch`;
  return error.status === 410 && (
    error.code === "request_snapshot_revoked" ||
    error.code === "request_snapshot_stale" ||
    (kind === "chain" && error.code === "chain_cursor_version_retired")
  );
}

interface ChainPageCounts {
  ingress: number;
  attempts: number;
  rows: number;
}

export function useRequestLogIngressChains({
  revision,
  state,
  enabled,
  setChainCursor,
}: UseRequestLogIngressChainsParams) {
  const messages = getStaticMessages();
  const [items, setItems] = useState<RequestLogListItem[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(enabled);
  const [settledRead, setSettledRead] = useState<{ signature: string; revision: number } | null>(null);
  const currentSignature = JSON.stringify(buildRequestLogQueryParams(state));
  const awaitingRead = settledRead?.signature !== currentSignature || settledRead?.revision !== revision;
  const [failure, setFailure] = useState<RequestLogsLoadFailure | null>(null);
  const [lastLoadedAt, setLastLoadedAt] = useState<string | null>(null);
  const [filterOptions, setFilterOptions] = useState<RequestLogFilterOptions>(
    EMPTY_REQUEST_LOG_FILTER_OPTIONS,
  );
  const [filterOptionsLoaded, setFilterOptionsLoaded] = useState(false);
  const [nextChainCursor, setNextChainCursor] = useState<string | null>(null);
  const [hasMoreChains, setHasMoreChains] = useState(false);
  const [chains, setChains] = useState<ChainIngressItem[]>([]);
  const [ranking, setRanking] = useState<ChainResponse["ranking"] | null>(null);
  const [chainPageCounts, setChainPageCounts] = useState<ChainPageCounts>({
    ingress: 0,
    attempts: 0,
    rows: 0,
  });
  const [coverage, setCoverage] = useState<QueryCoverage | null>(null);
  const [readKind, setReadKind] = useState<"initial" | "replace" | "refresh">(
    "initial",
  );
  const [chainRowReads, setChainRowReads] = useState<
    Record<string, ChainRowReadState>
  >({});

  const fetchIdRef = useRef(0);
  // Cursor history belongs to the filter cohort; pending and stale rows belong to an exact page.
  const loadedPageSignatureRef = useRef<string | null>(null);
  const chainSignatureRef = useRef<string | null>(null);
  const chainQueryParamsRef = useRef<ReturnType<typeof buildRequestLogQueryParams> | null>(
    null,
  );
  const chainCursorHistoryRef = useRef(new Map<string, string>());
  const chainPageStartRef = useRef(new Map<string, number>());
  const rowLoadsInFlightRef = useRef(new Set<string>());

  const clearPage = useCallback(() => {
    setItems([]);
    setChains([]);
    setRanking(null);
    setTotal(0);
    setNextChainCursor(null);
    setHasMoreChains(false);
    setChainPageCounts({ ingress: 0, attempts: 0, rows: 0 });
    setCoverage(null);
    chainQueryParamsRef.current = null;
    loadedPageSignatureRef.current = null;
    setLastLoadedAt(null);
  }, []);

  const resetPagination = useCallback(() => {
    fetchIdRef.current += 1;
    chainCursorHistoryRef.current.clear();
    chainPageStartRef.current.clear();
    setChainRowReads({});
    clearPage();
    setLoading(true);
    toast.info(messages.requestLogs.pageExpired);
    if (state.chain_cursor) setChainCursor("");
  }, [clearPage, messages.requestLogs.pageExpired, setChainCursor, state.chain_cursor]);

  const fetchChains = useCallback(() => {
    const id = ++fetchIdRef.current;
    setLoading(true);
    setFailure(null);
    const params = buildRequestLogQueryParams(state);
    const signature = requestLogQuerySignature(state, params);
    const pageSignature = JSON.stringify(params);
    setReadKind(
      loadedPageSignatureRef.current === null
        ? "initial"
        : loadedPageSignatureRef.current === pageSignature
          ? "refresh"
          : "replace",
    );
    setChainRowReads({});
    if (state.view !== "ingress_chains" || chainSignatureRef.current !== signature) {
      chainCursorHistoryRef.current.clear();
      chainPageStartRef.current.clear();
      chainSignatureRef.current =
        state.view === "ingress_chains" ? signature : null;
    }

    api.stats
      .chains(params)
      .then((chain: ChainResponse) => {
        if (id !== fetchIdRef.current) return;
        const currentCursor = state.chain_cursor || "";
        const currentPageStart = currentCursor
          ? (chainPageStartRef.current.get(currentCursor) ?? null)
          : 0;
        if (chain.next_chain_cursor) {
          chainCursorHistoryRef.current.set(
            chain.next_chain_cursor,
            currentCursor,
          );
          if (currentPageStart !== null) {
            chainPageStartRef.current.set(
              chain.next_chain_cursor,
              currentPageStart + chain.page_ingress_count,
            );
          }
        }
        setItems(flattenChainItems(chain));
        setChains(chain.items);
        setRanking(chain.ranking ?? null);
        setTotal(chain.retained_ingress_total);
        setNextChainCursor(chain.next_chain_cursor);
        setHasMoreChains(chain.has_more_chains);
        chainQueryParamsRef.current = {
          ...params,
          chain_cursor: undefined,
          row_cursor: undefined,
        };
        setChainPageCounts({
          ingress: chain.page_ingress_count,
          attempts: chain.page_upstream_attempt_count,
          rows: chain.page_request_log_row_count,
        });
        setCoverage(chain.source_coverage ?? null);
        setFilterOptions({
          models: chain.filter_options.ingress_models,
          endpoints: chain.filter_options.endpoints,
          clients: chain.filter_options.clients,
          resolved_target_models: chain.filter_options.attempt_target_models,
        });
        setFilterOptionsLoaded(true);
        loadedPageSignatureRef.current = pageSignature;
        setLastLoadedAt(new Date().toISOString());
      })
      .catch((error: unknown) => {
        if (id !== fetchIdRef.current) return;
        if (params.chain_cursor && cursorRejected(error, "chain")) {
          resetPagination();
          return;
        }
        const stale = loadedPageSignatureRef.current === pageSignature;
        if (!stale) clearPage();
        setFailure({
          message:
            error instanceof Error
              ? error.message
              : messages.requestLogs.loadFailed,
          stale,
        });
      })
      .finally(() => {
        if (id === fetchIdRef.current) {
          setLoading(false);
          setSettledRead({ signature: JSON.stringify(params), revision });
        }
      });
  }, [
    clearPage,
    messages.requestLogs.loadFailed,
    resetPagination,
    revision,
    state,
  ]);

  useEffect(() => {
    if (!enabled) return;
    const timer = setTimeout(fetchChains, 300);
    return () => {
      clearTimeout(timer);
      // Revoke both outer and inner reads before the next page's debounce.
      // A late cursor error must not navigate away from a newer selection.
      fetchIdRef.current += 1;
    };
  }, [enabled, fetchChains]);

  const refresh = useCallback(() => {
    if (enabled) fetchChains();
  }, [enabled, fetchChains]);

  const loadMoreChainRows = useCallback(
    async (ingressRequestId: string, rowCursor: string) => {
      const baseParams = chainQueryParamsRef.current;
      const normalizedIngress = ingressRequestId.trim();
      const normalizedCursor = rowCursor.trim();
      if (!enabled || loading || awaitingRead || !baseParams || !normalizedIngress || !normalizedCursor) {
        return;
      }

      const id = fetchIdRef.current;
      const loadKey = `${id}:${normalizedIngress}:${normalizedCursor}`;
      if (rowLoadsInFlightRef.current.has(loadKey)) return;
      rowLoadsInFlightRef.current.add(loadKey);
      setChainRowReads((current) => ({
        ...current,
        [normalizedIngress]: { pending: true, error: null },
      }));

      try {
        const response = await api.stats.chains({
          ...baseParams,
          view: "ingress_chains",
          ingress_request_id: normalizedIngress,
          chain_limit: 1,
          chain_cursor: undefined,
          row_cursor: normalizedCursor,
        });
        if (id !== fetchIdRef.current || baseParams !== chainQueryParamsRef.current) return;

        const page = response.items.find(
          (item) => item.ingress_request_id === normalizedIngress,
        );
        if (
          !page ||
          (!page.retained_rows_page_complete &&
            page.next_row_cursor === normalizedCursor)
        ) {
          throw new Error(messages.requestLogs.loadFailed);
        }

        setChains((current) =>
          current.map((chain) =>
            chain.ingress_request_id === normalizedIngress
              ? mergeChainRowPage(chain, page)
              : chain,
          ),
        );
        setItems((current) =>
          appendUniqueRequestItems(current, flattenChainItems(response)),
        );
        setLastLoadedAt(new Date().toISOString());
        setChainRowReads((current) => ({
          ...current,
          [normalizedIngress]: { pending: false, error: null },
        }));
      } catch (error) {
        if (id !== fetchIdRef.current || baseParams !== chainQueryParamsRef.current) return;
        if (cursorRejected(error, "row")) {
          resetPagination();
          if (!state.chain_cursor) fetchChains();
          return;
        }
        setChainRowReads((current) => ({
          ...current,
          [normalizedIngress]: {
            pending: false,
            error:
              error instanceof Error
                ? error.message
                : messages.requestLogs.loadFailed,
          },
        }));
      } finally {
        rowLoadsInFlightRef.current.delete(loadKey);
      }
    },
    [awaitingRead, enabled, fetchChains, loading, messages.requestLogs.loadFailed, resetPagination, state.chain_cursor],
  );

  const currentChainCursor = state.chain_cursor || "";
  const previousChainCursor =
    enabled && currentChainCursor
      ? (chainCursorHistoryRef.current.get(currentChainCursor) ?? "")
      : null;
  const chainPageStart = enabled
    ? currentChainCursor
      ? (chainPageStartRef.current.get(currentChainCursor) ?? null)
      : 0
    : null;

  return {
    ranking: enabled && loadedPageSignatureRef.current === currentSignature ? ranking : null,
    chainPageCounts: enabled
      ? chainPageCounts
      : { ingress: 0, attempts: 0, rows: 0 },
    chainRowReads: enabled ? chainRowReads : {},
    chains: enabled ? chains : [],
    // Committed metadata remains available to the page coordinator while this
    // chain lane is inactive; rows, loading, errors, and actions remain local.
    coverage,
    error: enabled ? (failure?.message ?? null) : null,
    filterOptions,
    filterOptionsLoaded,
    hasMoreChains: enabled ? hasMoreChains : false,
    hasMoreRows: false,
    items: enabled ? items : [],
    lastLoadedAt,
    loading: enabled && (loading || awaitingRead),
    loadMoreChainRows,
    nextChainCursor: enabled ? nextChainCursor : null,
    previousChainCursor,
    chainPageStart,
    readKind: !enabled || lastLoadedAt === null ? "initial" : awaitingRead
      ? settledRead?.signature === currentSignature ? "refresh" : "replace"
      : readKind,
    refresh,
    stale: enabled ? (failure?.stale ?? false) : false,
    total: enabled ? total : 0,
    totalIsExact: true,
  };
}

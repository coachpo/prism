import { useCallback, useEffect, useRef, useState } from "react";

import { getStaticMessages } from "@/i18n/staticMessages";
import {
  clearSharedReferenceData,
  getSharedLoadbalanceStrategies,
  getSharedModels,
  setSharedLoadbalanceStrategies,
  setSharedModels,
} from "@/lib/referenceData";
import type { ManagedModelConfigListItem } from "@/lib/api/models";
import type { LoadbalanceStrategy } from "@/lib/types";

function sortStrategies(strategies: LoadbalanceStrategy[]) {
  return [...strategies].sort((left, right) => {
    const updatedAtDelta =
      new Date(right.updated_at).getTime() -
      new Date(left.updated_at).getTime();
    return updatedAtDelta !== 0 ? updatedAtDelta : right.id - left.id;
  });
}

export function useModelsCollection(revision: number) {
  const [loadbalanceStrategies, setLoadbalanceStrategies] = useState<
    LoadbalanceStrategy[]
  >([]);
  const [models, setModels] = useState<ManagedModelConfigListItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [refreshing, setRefreshing] = useState(false);
  const [staleAt, setStaleAt] = useState<string | null>(null);
  const [loadAttempt, setLoadAttempt] = useState(0);
  // A rendered row can remain useful after a failed refresh, but a single
  // model PUT cannot attest to membership of the entire shared collection.
  const confirmedModels = useRef<ManagedModelConfigListItem[] | null>(null);
  const activeRead = useRef<{ changed: boolean } | null>(null);
  const lastReadAt = useRef<string | null>(null);

  const readModels = useCallback(async (force: boolean) => {
    const full = !force || lastReadAt.current === null;
    const read = { changed: false };
    activeRead.current = read;
    confirmedModels.current = null;
    setRefreshing(!full);
    if (full) {
      lastReadAt.current = null;
      setLoading(true);
      setLoadError(null);
    }

    try {
      const [strategies, rows] = await Promise.all([
        full ? getSharedLoadbalanceStrategies(revision) : null,
        getSharedModels(revision, force),
      ]);
      // A write during the read invalidated its model snapshot. Coalesce
      // sibling writes and await fresh membership before reporting success.
      let next = rows;
      while (activeRead.current === read && read.changed) {
        read.changed = false;
        next = await getSharedModels(revision);
      }
      if (activeRead.current === read) {
        confirmedModels.current = next;
        lastReadAt.current = new Date().toISOString();
        setStaleAt(null);
        setModels(next);
        if (strategies !== null) setLoadbalanceStrategies(strategies);
      }
      return next;
    } catch (error) {
      if (activeRead.current === read) {
        if (full) {
          setLoadError(error instanceof Error
            ? error.message
            : getStaticMessages().modelsData.fetchFailed);
        } else {
          setStaleAt(lastReadAt.current);
        }
      }
      throw error;
    } finally {
      if (activeRead.current === read) {
        activeRead.current = null;
        if (full) setLoading(false);
        else setRefreshing(false);
      }
    }
  }, [revision]);

  useEffect(() => {
    void readModels(false).catch((error) => console.error(error));
    return () => {
      activeRead.current = null;
      confirmedModels.current = null;
    };
  }, [loadAttempt, readModels]);

  const retryLoad = useCallback(() => {
    // Deletion retires membership immediately, before the next effect runs.
    activeRead.current = null;
    confirmedModels.current = null;
    lastReadAt.current = null;
    setLoading(true);
    setModels([]);
    setLoadAttempt((current) => current + 1);
  }, []);

  const refreshModels = useCallback(() => readModels(true), [readModels]);

  const commitModels = useCallback(
    (
      updater: (
        current: ManagedModelConfigListItem[],
      ) => ManagedModelConfigListItem[],
    ) => {
      const current = confirmedModels.current;
      if (current === null) {
        clearSharedReferenceData("models", revision);
        if (activeRead.current) activeRead.current.changed = true;
        setModels(updater);
        return;
      }
      const next = updater(current);
      confirmedModels.current = next;
      setModels(next);
      setSharedModels(revision, next);
    },
    [revision],
  );

  const readSortedLoadbalanceStrategies = useCallback(
    async (forceRefresh = false) => {
      const strategies = forceRefresh
        ? await getSharedLoadbalanceStrategies(revision, true)
        : await getSharedLoadbalanceStrategies(revision);
      return sortStrategies(strategies);
    },
    [revision],
  );

  const publishLoadbalanceStrategies = useCallback(
    (strategies: LoadbalanceStrategy[]) => {
      setSharedLoadbalanceStrategies(revision, strategies);
    },
    [revision],
  );

  const replaceLoadbalanceStrategies = useCallback(
    (strategies: LoadbalanceStrategy[]) => {
      setLoadbalanceStrategies(sortStrategies(strategies));
    },
    [],
  );

  const refreshStrategiesAfterDialogClose = useCallback(() => {
    void readSortedLoadbalanceStrategies().then(replaceLoadbalanceStrategies);
  }, [readSortedLoadbalanceStrategies, replaceLoadbalanceStrategies]);

  return {
    commitModels,
    loadError,
    loadbalanceStrategies,
    loading,
    models,
    publishLoadbalanceStrategies,
    readSortedLoadbalanceStrategies,
    refreshStrategiesAfterDialogClose,
    replaceLoadbalanceStrategies,
    refreshModels,
    refreshing,
    retryLoad,
    staleAt,
  };
}

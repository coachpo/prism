import { useCallback, useEffect, useRef, useState } from "react";
import { api } from "@/lib/api";
import { getStaticMessages } from "@/i18n/staticMessages";
import type {
  GlobalRetentionJobDetail,
  GlobalRetentionJobSummary,
} from "@/lib/types";

export function useRetentionJobDetails() {
  const messages = getStaticMessages();
  const [selectedJob, selectJob] =
    useState<GlobalRetentionJobSummary | null>(null);
  const [jobDetail, setJobDetail] = useState<GlobalRetentionJobDetail | null>(
    null,
  );
  /** Detail dialog reads: base detail plus one lane per evidence list. */
  const [jobDetailBaseLoading, setJobDetailBaseLoading] = useState(false);
  const [jobDetailBaseError, setJobDetailBaseError] = useState<string | null>(
    null,
  );
  const [checkpointsLane, setCheckpointsLane] = useState<{
    loading: boolean;
    error: string | null;
  }>({ loading: false, error: null });
  const [partitionsLane, setPartitionsLane] = useState<{
    loading: boolean;
    error: string | null;
  }>({ loading: false, error: null });
  const sessionRef = useRef<AbortController | null>(null);
  useEffect(() => () => sessionRef.current?.abort(), []);

  // Evidence cursors belong to one opening, even when the same job is
  // reopened or retried before a previous page returns.
  const setSelectedJob = useCallback((job: GlobalRetentionJobSummary | null) => {
    sessionRef.current?.abort();
    sessionRef.current = null;
    selectJob(job);
    setJobDetail(null);
    setJobDetailBaseLoading(false);
    setJobDetailBaseError(null);
    setCheckpointsLane({ loading: false, error: null });
    setPartitionsLane({ loading: false, error: null });
  }, []);

  const openJobDetail = useCallback(
    async (job: GlobalRetentionJobSummary) => {
      setSelectedJob(job);
      const session = new AbortController();
      sessionRef.current = session;
      setJobDetailBaseLoading(true);
      try {
        const detail = await api.settings.retention.jobs.get(job.id, session.signal);
        if (!session.signal.aborted) setJobDetail(detail);
      } catch {
        if (!session.signal.aborted) setJobDetailBaseError(messages.settingsRetentionDeletion.jobDetailFailed);
      } finally {
        if (!session.signal.aborted) setJobDetailBaseLoading(false);
      }
    },
    [messages.settingsRetentionDeletion.jobDetailFailed, setSelectedJob],
  );

  /** One evidence lane's append read; the sibling lane is never touched. */
  const loadJobEvidence = useCallback(
    async (kind: "checkpoints" | "partitions") => {
      const signal = sessionRef.current?.signal;
      const cursor = jobDetail?.[kind].next_cursor;
      if (!selectedJob || !signal || !cursor) return;
      if (kind === "checkpoints" ? checkpointsLane.loading : partitionsLane.loading) return;
      const setLane =
        kind === "checkpoints" ? setCheckpointsLane : setPartitionsLane;
      setLane({ loading: true, error: null });
      try {
        if (kind === "checkpoints") {
          const page = await api.settings.retention.jobs.checkpoints(
            selectedJob.id,
            { cursor },
            signal,
          );
          if (signal.aborted) return;
          setJobDetail((current) =>
            current
              ? {
                  ...current,
                  checkpoints: {
                    ...page,
                    items: [...current.checkpoints.items, ...page.items],
                  },
                }
              : current,
          );
        } else {
          const page = await api.settings.retention.jobs.partitions(
            selectedJob.id,
            { cursor },
            signal,
          );
          if (signal.aborted) return;
          setJobDetail((current) =>
            current
              ? {
                  ...current,
                  partitions: {
                    ...page,
                    items: [...current.partitions.items, ...page.items],
                  },
                }
              : current,
          );
        }
        setLane({ loading: false, error: null });
      } catch {
        if (signal.aborted) return;
        // The failure belongs to this lane only: its own rows stay, its own
        // retry re-reads the same cursor, and the other lane keeps scrolling.
        setLane({
          loading: false,
          error: messages.settingsRetentionDeletion.jobDetailFailed,
        });
      }
    },
    [messages.settingsRetentionDeletion.jobDetailFailed, selectedJob, jobDetail, checkpointsLane.loading, partitionsLane.loading],
  );

  return {
    selectedJob,
    jobDetail,
    jobDetailBaseLoading,
    jobDetailBaseError,
    checkpointsLane,
    partitionsLane,
    openJobDetail,
    setSelectedJob,
    loadMoreJobCheckpoints: () => {
      void loadJobEvidence("checkpoints");
    },
    loadMoreJobPartitions: () => {
      void loadJobEvidence("partitions");
    },
  };
}

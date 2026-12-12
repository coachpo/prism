import { useState } from "react";
import { toast } from "sonner";
import {
  AlertDialog, AlertDialogCancel, AlertDialogContent, AlertDialogDescription,
  AlertDialogFooter, AlertDialogHeader, AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { useLocale } from "@/i18n/useLocale";
import { api, ApiError } from "@/lib/api";
import type { CostingSettingsUpdate } from "@/lib/types";
import { OperatorCallout } from "@/shared/design-system";
import { previewUnusedFxArchive, reloadMigrationSettings, type UnusedFxArchive } from "../../costing/currencyMigrationProtocol";

interface ArchiveUnusedFxDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  currentCosting: CostingSettingsUpdate;
  onArchived: () => Promise<void>;
}

type ArchiveState = "idle" | "previewing" | "committing" | "refreshing" | "refreshFailed";

export function ArchiveUnusedFxDialog({ open, onOpenChange, currentCosting, onArchived }: ArchiveUnusedFxDialogProps) {
  const { messages } = useLocale();
  const copy = messages.settingsCurrencyMigration;
  const [state, setState] = useState<ArchiveState>("idle");
  const [error, setError] = useState<string | null>(null);
  const [preview, setPreview] = useState<UnusedFxArchive | null>(null);
  const busy = state !== "idle" && state !== "refreshFailed";
  const committed = state === "refreshing" || state === "refreshFailed";

  function close() {
    setError(null);
    setPreview(null);
    setState("idle");
    onOpenChange(false);
  }

  async function handlePreview() {
    setError(null);
    setState("previewing");
    try {
      const source = error === null ? currentCosting : await reloadMigrationSettings();
      setPreview(await previewUnusedFxArchive(source));
    } catch {
      setError(copy.archivePreviewFailed);
    } finally {
      setState("idle");
    }
  }

  async function refreshSettings(count: number) {
    setError(null);
    setState("refreshing");
    try {
      await onArchived();
    } catch {
      setState("refreshFailed");
      setError(copy.archiveRefreshFailed(count));
      return;
    }
    toast.success(copy.archiveSucceeded(count));
    close();
  }

  async function handleCommit(review: UnusedFxArchive) {
    setError(null);
    setState("committing");
    try {
      await api.settings.costing.currencyMigrationCommit(review.commit);
    } catch (cause) {
      const stale = cause instanceof ApiError && cause.status === 409;
      if (stale) setPreview(null);
      setError(stale ? copy.archiveStale : copy.archiveFailed);
      setState("idle");
      return;
    }
    await refreshSettings(review.count);
  }

  return (
    <AlertDialog open={open} onOpenChange={(next) => { if (!next && !busy) close(); }}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{copy.archiveButton}</AlertDialogTitle>
          <AlertDialogDescription>{copy.archiveDescription}</AlertDialogDescription>
        </AlertDialogHeader>
        {error ? <OperatorCallout intent="danger" role="alert" description={error} /> : null}
        {preview && !committed ? (
          <OperatorCallout intent="success" description={copy.archiveSummary(preview.count)} />
        ) : null}
        <AlertDialogFooter>
          <AlertDialogCancel disabled={busy}>{committed ? messages.common.close : copy.cancel}</AlertDialogCancel>
          {!preview ? (
            <Button type="button" onClick={handlePreview} disabled={busy}>
              {busy && <Spinner aria-hidden="true" />}
              {busy ? copy.previewing : copy.archivePreview}
            </Button>
          ) : committed ? (
            <Button type="button" onClick={() => refreshSettings(preview.count)} disabled={busy}>
              {busy && <Spinner aria-hidden="true" />}
              {busy ? copy.refreshing : copy.retryRefresh}
            </Button>
          ) : (
            <Button type="button" variant="destructive" onClick={() => handleCommit(preview)} disabled={busy}>
              {busy && <Spinner aria-hidden="true" />}
              {busy ? copy.archiving : copy.archiveCommit}
            </Button>
          )}
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}

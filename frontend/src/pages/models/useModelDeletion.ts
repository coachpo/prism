import { useCallback, useState } from "react";

import { api } from "@/lib/api";
import type { ManagedModelConfigListItem } from "@/lib/api/models";
import { clearSharedReferenceData } from "@/lib/referenceData";
import { getStaticMessages } from "@/i18n/staticMessages";
import { toast } from "sonner";

export function useModelDeletion(onDeleted: () => void) {
  const [deleteTarget, setDeleteTargetState] =
    useState<ManagedModelConfigListItem | null>(null);
  const [deleteError, setDeleteError] = useState<string | null>(null);

  const setDeleteTarget = useCallback(
    (model: ManagedModelConfigListItem | null) => {
      setDeleteError(null);
      setDeleteTargetState(model);
    },
    [],
  );

  const handleDelete = useCallback(async () => {
    const messages = getStaticMessages();
    if (!deleteTarget) return;
    setDeleteError(null);
    try {
      await api.models.delete(deleteTarget.id);
    } catch (error) {
      // 对话框保持打开，原因就写在里面：稍纵即逝的 toast 说不清下一步。
      setDeleteError(
        error instanceof Error
          ? error.message
          : messages.modelsData.deleteFailed,
      );
      return;
    }

    // Removing the owner also removes private connections and changes the
    // incoming counts of its targets and the attachment count of its strategy.
    // Retire those snapshots before either host opens the model list.
    clearSharedReferenceData("models");
    clearSharedReferenceData("connections");
    clearSharedReferenceData("loadbalanceStrategies");
    setDeleteTargetState(null);
    toast.success(messages.modelsData.deleted);
    onDeleted();
  }, [deleteTarget, onDeleted]);

  return { deleteError, deleteTarget, handleDelete, setDeleteTarget };
}

import { useCallback, useEffect, useRef, useState } from "react";
import { toast } from "sonner";
import { inlineEndpointNameError, useInlineNameSubmission } from "@/features/endpoints/inlineEndpointName";

import { getStaticMessages } from "@/i18n/staticMessages";
import { api } from "@/lib/api";
import { ApiError } from "@/lib/api/request";
import { clearSharedReferenceData } from "@/lib/referenceData";
import type { ApiFamily, Connection, ModelAccessTarget, ModelConfig } from "@/lib/types";
import {
  isOwnedConnectionTarget,
} from "./modelAccessTargetProjection";
import { buildConnectionUpdatePayload } from "./connectionDataSupport";
import type { ConnectionSubmitPreparationInput } from "./connectionSubmitPreparation";
import {
  prepareConnectionSubmit,
} from "./connectionSubmitPreparation";
import type { CommitModelDetailConnection } from "./useModelDetailConnectionReconciliation";
import {
  upstreamModelIdIssueFromError,
  upstreamModelIdIssueMessage,
  validateUpstreamModelIdField,
} from "./upstreamModelIdField";

interface UseModelDetailConnectionSubmitInput
  extends Omit<
    ConnectionSubmitPreparationInput,
    "apiFamily" | "editingConnection"
  > {
  id: string | undefined;
  revision: number;
  model: ModelConfig | null;
  modelApiFamily: ApiFamily | null;
  editingConnection: Connection | null;
  setRoutingScheduleError: (
    error: import("./routingScheduleDraft").RoutingScheduleDraftError | null,
  ) => void;
  setCustomRequestParametersError: (
    error:
      | import("./customRequestParameters").CustomRequestParametersParseError
      | null,
  ) => void;
  setUpstreamModelIdError: (error: string | null) => void;
  setEndpointNameError: (error: string | null) => void;
  setIsConnectionDialogOpen: (open: boolean) => void;
  applyTargets: (targets: ModelAccessTarget[]) => void;
  commitConnection: CommitModelDetailConnection;
}

function isCustomRequestParametersValidationError(
  error: unknown,
): error is ApiError {
  if (!(error instanceof ApiError) || error.status !== 422) return false;
  const detail = error.detail;
  return Boolean(
    detail &&
      typeof detail === "object" &&
      (detail as { detail?: unknown }).detail ===
        "Invalid custom request parameters",
  );
}

function customRequestParametersErrorFromServerBody(
  body: Record<string, unknown>,
) {
  const reason =
    typeof body.reason === "string"
      ? (body.reason as import("./customRequestParameters").CustomRequestParametersParseError["reason"])
      : "not_object";
  return {
    reason,
    path:
      typeof body.path === "string"
        ? body.path
        : "custom_request_parameters",
    limit: typeof body.limit === "number" ? body.limit : undefined,
  };
}

export function useModelDetailConnectionSubmit({
  id,
  revision,
  model,
  modelApiFamily,
  createMode,
  selectedEndpointId,
  newEndpointForm,
  connectionForm,
  headerRows,
  customRequestParametersDraft,
  setCustomRequestParametersError,
  setUpstreamModelIdError,
  setEndpointNameError,
  editingConnection,
  endpointSourceDefaultName,
  routingScheduleDraft,
  setRoutingScheduleError,
  setIsConnectionDialogOpen,
  applyTargets,
  commitConnection,
}: UseModelDetailConnectionSubmitInput) {
  const modelConfigId = id ? Number.parseInt(id, 10) : NaN;
  const beginNameSubmission = useInlineNameSubmission(createMode === "new" ? newEndpointForm.name : null);
  const [connectionSubmitting, setConnectionSubmitting] = useState(false);
  const targetRead = useRef(0);

  // The dialog is already closed during readback. A newer detail snapshot
  // or target mutation owns the mixed order, even if this GET finishes last.
  useEffect(() => {
    return () => { targetRead.current += 1; };
  }, [model?.access_targets]);

  const handleConnectionSubmit = useCallback(
    async (event: Pick<Event, "preventDefault">) => {
      event.preventDefault();
      if (connectionSubmitting || !id || !Number.isFinite(modelConfigId)) return;
      const nameIsCurrent = beginNameSubmission();
      setEndpointNameError(null);
      if (createMode === "new" && !newEndpointForm.name.trim()) {
        setEndpointNameError(getStaticMessages().endpointsUi.nameRequired);
        return;
      }

      const upstreamModelIdIssue = validateUpstreamModelIdField(
        connectionForm.upstream_model_id,
        true,
      );
      if (upstreamModelIdIssue) {
        setUpstreamModelIdError(
          upstreamModelIdIssueMessage(
            upstreamModelIdIssue,
            editingConnection ? "edit" : "create",
          ),
        );
        return;
      }
      setUpstreamModelIdError(null);

      const preparation = prepareConnectionSubmit({
        apiFamily: modelApiFamily,
        createMode,
        selectedEndpointId,
        newEndpointForm,
        connectionForm,
        headerRows,
        customRequestParametersDraft,
        routingScheduleDraft,
        editingConnection,
        endpointSourceDefaultName,
      });
      if (preparation.kind === "custom_request_parameters_error") {
        setCustomRequestParametersError(preparation.error);
        return;
      }
      setCustomRequestParametersError(null);
      if (preparation.kind === "routing_schedule_error") {
        setRoutingScheduleError(preparation.error);
        return;
      }
      setRoutingScheduleError(null);
      if (preparation.kind === "payload_error") {
        if (preparation.errorMessage) toast.error(preparation.errorMessage);
        return;
      }

      const copy = getStaticMessages().modelDetailData;
      if (editingConnection && !isOwnedConnectionTarget(model, modelConfigId, editingConnection.id)) {
        toast.error(copy.terminalTargetOwnerMismatch);
        return;
      }

      let saved: Connection;
      setConnectionSubmitting(true);
      try {
        const response = editingConnection
          ? await api.models.connections.update(
              modelConfigId,
              editingConnection.id,
              buildConnectionUpdatePayload(preparation.payload, editingConnection),
            )
          : await api.models.connections.create(modelConfigId, preparation.payload);
        saved = response.connection;
      } catch (error) {
        const nameError = createMode === "new" && inlineEndpointNameError(error);
        if (nameError) {
          if (nameIsCurrent()) setEndpointNameError(nameError);
          return;
        }
        if (isRoutingScheduleValidationError(error)) {
          const body = error.detail as Record<string, unknown>;
          setRoutingScheduleError({
            reason: String(body.reason ?? "") as import("./routingScheduleDraft").RoutingScheduleDraftError["reason"],
            windowIndex:
              typeof body.index === "number" ? body.index : undefined,
          });
          return;
        }
        if (isCustomRequestParametersValidationError(error)) {
          setCustomRequestParametersError(
            customRequestParametersErrorFromServerBody(
              error.detail as Record<string, unknown>,
            ),
          );
          return;
        }
        const upstreamModelIdIssue = upstreamModelIdIssueFromError(error);
        if (upstreamModelIdIssue) {
          setUpstreamModelIdError(
            upstreamModelIdIssueMessage(
              upstreamModelIdIssue,
              editingConnection ? "edit" : "create",
            ),
          );
          return;
        }
        toast.error(error instanceof Error ? error.message : copy.saveConnectionFailed);
        return;
      } finally {
        setConnectionSubmitting(false);
      }

      // The write is final. Retire the draft before refreshing the mixed list:
      // the connection response carries row IDs, not complete Model Targets.
      setIsConnectionDialogOpen(false);
      clearSharedReferenceData(undefined, revision);
      if (!commitConnection(saved)) return;
      const read = ++targetRead.current;
      let targets: ModelAccessTarget[];
      try {
        targets = await api.models.targets.list(modelConfigId);
      } catch {
        if (read === targetRead.current) {
          toast.warning(editingConnection ? copy.connectionUpdatedRefreshFailed : copy.connectionCreatedRefreshFailed);
        }
        return;
      }
      if (read !== targetRead.current) return;
      applyTargets(targets);
      toast.success(editingConnection ? copy.connectionUpdated : copy.connectionCreated);
    },
    [
      applyTargets,
      beginNameSubmission,
      commitConnection,
      connectionForm,
      connectionSubmitting,
      createMode,
      customRequestParametersDraft,
      editingConnection,
      endpointSourceDefaultName,
      headerRows,
      id,
      model,
      modelApiFamily,
      modelConfigId,
      newEndpointForm,
      routingScheduleDraft,
      revision,
      selectedEndpointId,
      setCustomRequestParametersError,
      setEndpointNameError,
      setIsConnectionDialogOpen,
      setRoutingScheduleError,
      setUpstreamModelIdError,
    ],
  );

  return { connectionSubmitting, handleConnectionSubmit };
}

function isRoutingScheduleValidationError(
  error: unknown,
): error is ApiError {
  if (!(error instanceof ApiError)) return false;
  const detail = error.detail as Record<string, unknown> | undefined;
  return Boolean(detail && detail.field === "routing_schedule");
}

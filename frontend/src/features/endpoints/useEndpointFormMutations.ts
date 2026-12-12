import { useCallback, useState } from "react";

import type { GeminiAuthType } from "@/features/models/GeminiAuthTypeField";
import { getStaticMessages } from "@/i18n/staticMessages";
import { api } from "@/lib/api";
import {
  extractEndpointFieldErrors,
  innerDetail,
  isEndpointConfigChangedError,
  isEndpointStaleError,
} from "@/lib/api/endpointErrors";
import type { Endpoint, EndpointVerifyResult } from "@/lib/types";
import { extractServerValidation } from "@/shared/forms/serverValidation";
import type { EndpointReferenceController } from "./useEndpointReferences";
import {
  buildEndpointCreatePayload,
  buildEndpointUpdatePayload,
  type EndpointFormValues,
} from "./endpointSchemas";

export type EndpointProbe =
  | { api_family: "openai" | "anthropic" }
  | { api_family: "gemini"; auth_type?: GeminiAuthType };

export type EndpointSubmitResult = {
  endpoint: Endpoint;
  probe?: EndpointProbe;
  verifyResult?: EndpointVerifyResult;
  verifyError?: string;
};

type EndpointFormReferences = Pick<
  EndpointReferenceController,
  "addEndpoint" | "invalidateEndpoint"
>;

type EndpointFormMutationOptions = {
  commitEndpoints: (updater: (current: Endpoint[]) => Endpoint[]) => void;
  references: EndpointFormReferences;
};

export function useEndpointFormMutations({
  commitEndpoints,
  references,
}: EndpointFormMutationOptions) {
  const { addEndpoint, invalidateEndpoint } = references;
  const [isCreateOpen, setIsCreateOpen] = useState(false);
  const [editingEndpoint, setEditingEndpointState] =
    useState<Endpoint | null>(null);
  const [endpointDialogError, setEndpointDialogError] = useState<string | null>(
    null,
  );
  const [endpointFieldErrors, setEndpointFieldErrors] = useState<
    Record<string, string> | null
  >(null);

  const replaceEndpoint = useCallback(
    (endpoint: Endpoint) => {
      commitEndpoints((current) =>
        current.map((item) => (item.id === endpoint.id ? endpoint : item)),
      );
    },
    [commitEndpoints],
  );

  const openCreateDialog = useCallback((open: boolean) => {
    if (open) {
      setEndpointDialogError(null);
      setEndpointFieldErrors(null);
    }
    setIsCreateOpen(open);
  }, []);

  const setEditingEndpoint = useCallback((endpoint: Endpoint | null) => {
    if (endpoint) {
      setEndpointDialogError(null);
      setEndpointFieldErrors(null);
    }
    setEditingEndpointState(endpoint);
  }, []);

  // Retry the same probe against the latest known revision, never the save.
  const handleVerify = useCallback(
    async (endpoint: Endpoint, probe: EndpointProbe): Promise<EndpointSubmitResult> => {
      const messages = getStaticMessages();
      try {
        const verifyResult = await api.endpoints.verify(endpoint.id, {
          ...probe,
          expected_config_revision: endpoint.config_revision,
        });
        return { endpoint, probe, verifyResult };
      } catch (error) {
        if (isEndpointConfigChangedError(error)) {
          const current = innerDetail<{ endpoint: Endpoint }>(error)?.endpoint;
          if (current) {
            replaceEndpoint(current);
            return { endpoint: current, probe, verifyError: messages.endpointsUi.verifyResultConfigChanged };
          }
        }
        return {
          endpoint,
          probe,
          verifyError: messages.endpointsData.verifyFailed,
        };
      }
    },
    [replaceEndpoint],
  );

  const handleCreate = useCallback(
    async (values: EndpointFormValues, probe?: EndpointProbe) => {
      const messages = getStaticMessages();
      setEndpointDialogError(null);
      setEndpointFieldErrors(null);
      try {
        const created = await api.endpoints.create(
          buildEndpointCreatePayload(values),
        );
        commitEndpoints((current) => [...current, created]);
        addEndpoint(created.id);
        return probe ? handleVerify(created, probe) : { endpoint: created };
      } catch (error) {
        const fieldErrors = extractEndpointFieldErrors(error);
        if (fieldErrors) setEndpointFieldErrors(fieldErrors);
        setEndpointDialogError(extractServerValidation(error, messages.endpointsData.createFailed).summary);
        return null;
      }
    },
    [
      commitEndpoints,
      handleVerify,
      addEndpoint,
    ],
  );

  const handleUpdate = useCallback(
    async (values: EndpointFormValues, probe?: EndpointProbe) => {
      const messages = getStaticMessages();
      if (!editingEndpoint) return null;
      setEndpointDialogError(null);
      setEndpointFieldErrors(null);
      try {
        const updated = await api.endpoints.update(
          editingEndpoint.id,
          buildEndpointUpdatePayload(values, editingEndpoint.updated_at),
        );
        replaceEndpoint(updated);
        invalidateEndpoint(updated.id);
        return probe ? handleVerify(updated, probe) : { endpoint: updated };
      } catch (error) {
        if (isEndpointStaleError(error)) {
          const stale = innerDetail<{ endpoint: Endpoint }>(error);
          const current = stale?.endpoint;
          if (current) {
            replaceEndpoint(current);
          }
          setEndpointDialogError(messages.endpointsData.endpointStale);
          return null;
        }
        const fieldErrors = extractEndpointFieldErrors(error);
        if (fieldErrors) setEndpointFieldErrors(fieldErrors);
        setEndpointDialogError(extractServerValidation(error, messages.endpointsData.updateFailed).summary);
        return null;
      }
    },
    [
      editingEndpoint,
      handleVerify,
      invalidateEndpoint,
      replaceEndpoint,
    ],
  );

  return {
    endpointDialogError,
    endpointFieldErrors,
    editingEndpoint,
    handleCreate,
    handleUpdate,
    handleVerify,
    isCreateOpen,
    setEditingEndpoint,
    setIsCreateOpen: openCreateDialog,
  };
}

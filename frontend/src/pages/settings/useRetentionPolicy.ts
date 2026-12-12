import { useCallback, useEffect, useRef, useState } from "react";
import { toast } from "sonner";
import { api, ApiError } from "@/lib/api";
import { getStaticMessages } from "@/i18n/staticMessages";
import type { RetentionPreflightResponse, RetentionSettingsResponse } from "@/lib/types";
import {
  evaluateRetentionDraft,
  retentionPolicyDraft,
  type RetentionDayInput,
  type RetentionPolicyDraft,
} from "./retentionPolicyDraft";
import {
  isStaleRetentionPreflightError,
  newRetentionOperationId,
  retentionPreflightFactsComplete,
} from "./retentionProtocol";
import type { SettingsSaveSection } from "./settingsSaveTypes";

interface UseRetentionPolicyInput {
  enabled: boolean;
  onJobsMutation: () => void | Promise<void>;
  setRecentlySavedSection?: (section: SettingsSaveSection | null) => void;
}

interface PolicyConfirmation {
  // A discarded token leaves the dialog open to explain why it cannot be submitted.
  preflight: RetentionPreflightResponse | null;
  phrase: string;
}

function needsPolicyRefresh(error: unknown) {
  return isStaleRetentionPreflightError(error) ||
    (error instanceof ApiError && error.code === "retention_settings_changed");
}

export function useRetentionPolicy({
  enabled,
  onJobsMutation,
  setRecentlySavedSection,
}: UseRetentionPolicyInput) {
  const copy = getStaticMessages().settingsRetentionDeletion;
  const [retentionSettingsLoading, setRetentionSettingsLoading] = useState(true);
  const [retentionSettingsSaving, setRetentionSettingsSaving] = useState(false);
  const [retentionSettings, setRetentionSettings] = useState<RetentionSettingsResponse | null>(null);
  const [edits, setEdits] = useState<RetentionPolicyDraft | null>(null);
  const [confirmation, setConfirmation] = useState<PolicyConfirmation | null>(null);
  const [policyPreflightLoading, setPolicyPreflightLoading] = useState(false);
  const previewGeneration = useRef(0);
  const readGeneration = useRef(0);

  const saved = retentionSettings && retentionPolicyDraft(retentionSettings.policies);
  const retentionDraft = edits ?? saved;
  const change = saved && retentionDraft && evaluateRetentionDraft(saved, retentionDraft);
  const policyPreflight = confirmation?.preflight ?? null;
  const policyConfirmationPhrase = confirmation?.phrase ?? "";
  const isPolicyPhraseValid = policyPreflight !== null &&
    policyConfirmationPhrase.trim() === policyPreflight.confirmation_keyword;
  const isPolicyPreflightSemanticallyComplete = retentionPreflightFactsComplete(policyPreflight);
  const isPolicyPreflightValid = isPolicyPhraseValid && isPolicyPreflightSemanticallyComplete;

  // A preview belongs to one draft. An in-flight response must not restore a
  // cancelled confirmation or authorize a later edit, even with the same days.
  const discardPreview = useCallback(() => {
    previewGeneration.current += 1;
    setPolicyPreflightLoading(false);
    setConfirmation(null);
  }, []);

  const fetchRetentionSettings = useCallback(async () => {
    const generation = ++readGeneration.current;
    setRetentionSettingsLoading(true);
    try {
      const next = await api.settings.retention.get();
      if (generation !== readGeneration.current) return;
      setRetentionSettings(next);
      setEdits(null);
    } catch (error) {
      if (generation !== readGeneration.current) return;
      toast.error(error instanceof Error ? error.message : copy.retentionLoadedFailed);
    } finally {
      if (generation === readGeneration.current) setRetentionSettingsLoading(false);
    }
  }, [copy.retentionLoadedFailed]);

  useEffect(() => {
    if (!enabled) return;
    void fetchRetentionSettings();
    return () => {
      readGeneration.current += 1;
      discardPreview();
    };
  }, [enabled, fetchRetentionSettings, discardPreview]);

  function setRetentionDays(key: keyof RetentionPolicyDraft, value: RetentionDayInput) {
    if (!saved) return;
    discardPreview();
    setEdits((current) => ({ ...(current ?? saved), [key]: value }));
  }

  function applyRecommendation() {
    const recommendation = retentionSettings?.recommendations[0];
    if (!recommendation) return;
    discardPreview();
    setEdits(recommendation.policies);
  }

  async function submitRetentionSettings() {
    if (!retentionSettings || !change?.dirty || !change.policies || retentionSettingsSaving) return;
    if (change.destructive && !isPolicyPreflightValid) return;
    setRetentionSettingsSaving(true);
    try {
      const response = await api.settings.retention.update({
        operation_id: policyPreflight?.operation_id ?? newRetentionOperationId("retention-policy"),
        expected_revision: retentionSettings.revision,
        policies: change.policies,
        ...(change.destructive && policyPreflight
          ? {
              preflight_token: policyPreflight.preflight_token,
              confirmation: { keyword: policyConfirmationPhrase.trim() },
            }
          : {}),
      });
      readGeneration.current += 1;
      setRetentionSettingsLoading(false);
      setRetentionSettings(response.settings);
      setEdits(null);
      discardPreview();
      setRecentlySavedSection?.("retention");
      toast.success(copy.retentionUpdated);
      void onJobsMutation();
    } catch (error) {
      if (change.destructive) setConfirmation({ preflight: null, phrase: "" });
      if (needsPolicyRefresh(error)) void fetchRetentionSettings();
      toast.error(error instanceof Error ? error.message : copy.retentionUpdateFailed);
    } finally {
      setRetentionSettingsSaving(false);
    }
  }

  async function handleSaveRetentionSettings() {
    if (!retentionSettings || !change?.dirty || !change.policies || policyPreflightLoading || retentionSettingsSaving) return;
    if (!change.destructive) return submitRetentionSettings();

    const generation = ++previewGeneration.current;
    setPolicyPreflightLoading(true);
    try {
      const preflight = await api.settings.retention.preflight({
        kind: "policy_change",
        operation_id: newRetentionOperationId("retention-policy"),
        preflight_attempt_id: newRetentionOperationId("retention-preview"),
        expected_settings_revision: retentionSettings.revision,
        policies: change.policies,
      });
      if (generation !== previewGeneration.current) return;
      setConfirmation({ preflight, phrase: "" });
    } catch (error) {
      if (generation !== previewGeneration.current) return;
      if (needsPolicyRefresh(error)) void fetchRetentionSettings();
      toast.error(error instanceof Error ? error.message : copy.preflightFailed);
    } finally {
      if (generation === previewGeneration.current) setPolicyPreflightLoading(false);
    }
  }

  return {
    handleSaveRetentionSettings,
    isPolicyPhraseValid,
    isPolicyPreflightSemanticallyComplete,
    isPolicyPreflightValid,
    policyConfirmOpen: confirmation !== null,
    policyConfirmationPhrase,
    policyIsDestructive: change?.destructive ?? false,
    policyPreflight,
    policyPreflightLoading,
    retentionSettings,
    retentionDraft,
    retentionHasInvalidValue: change?.policies === null,
    retentionSettingsDirty: change?.dirty ?? false,
    retentionSettingsLoading,
    retentionSettingsSaving,
    setPolicyConfirmOpen(open: boolean) {
      if (!open && !retentionSettingsSaving) discardPreview();
    },
    setPolicyConfirmationPhrase(phrase: string) {
      setConfirmation((current) => current && { ...current, phrase });
    },
    setRetentionDays,
    submitRetentionSettings,
    applyRecommendation,
    refreshRetentionSettings: fetchRetentionSettings,
  };
}

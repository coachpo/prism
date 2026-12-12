import { getStaticMessages } from "@/i18n/staticMessages";
import { ApiError } from "@/lib/api/request";
import type { ModelImageConflictDetails } from "@/lib/types";

function isImageConflict(value: unknown): value is ModelImageConflictDetails {
  if (!value || typeof value !== "object") return false;
  const { referring_model_ids, target_model_ids, terminal_targets } = value as Partial<ModelImageConflictDetails>;
  return [referring_model_ids, target_model_ids].every(
    ids => Array.isArray(ids) && ids.every(id => typeof id === "string"),
  ) && Array.isArray(terminal_targets) && terminal_targets.every(
    target => typeof target?.id === "number" && typeof target.endpoint_name === "string" && Number.isInteger(target.position),
  );
}

/** Keep server diagnostics in engineering evidence, never in a model form. */
export function getModelSaveErrorMessage(error: unknown): string {
  const copy = getStaticMessages().modelsData;
  if (error instanceof ApiError) {
    if (error.status === 409 && error.code === "openai_image_operations_conflict" && isImageConflict(error.details)) {
      const { referring_model_ids, target_model_ids, terminal_targets } = error.details;
      const services = terminal_targets.map(target => copy.imageConflictTarget(target.endpoint_name, target.position + 1));
      return copy.imageConflict(referring_model_ids, target_model_ids, services);
    }
    if (error.status === 409) return copy.saveConflict;
    if (error.status === 400 || error.status === 422) return copy.saveInvalid;
  }
  return copy.saveFailed;
}

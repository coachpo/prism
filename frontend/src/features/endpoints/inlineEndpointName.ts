import { useCallback, useLayoutEffect, useRef } from "react";
import { getStaticMessages } from "@/i18n/staticMessages";
import { ApiError } from "@/lib/api/request";
import { extractServerValidation } from "@/shared/forms/serverValidation";

// A response belongs to the submitted name, not a later edit or dialog.
export function useInlineNameSubmission(name: string | null) {
  const generation = useRef(0);
  useLayoutEffect(() => () => { generation.current += 1; }, [name]);
  return useCallback(() => {
    const submitted = ++generation.current;
    return () => submitted === generation.current;
  }, []);
}

export function inlineEndpointNameError(error: unknown): string | null {
  if (!(error instanceof ApiError) || error.status !== 422) return null;
  const issue = extractServerValidation(error, "").issues.find(
    item => item.field === "endpoint_create.name",
  );
  if (!issue) return null;
  const copy = getStaticMessages().endpointsUi;
  if (issue.reason === "name_required") return copy.nameRequired;
  if (issue.reason === "name_too_long" && issue.limit !== undefined) return copy.nameTooLong(issue.limit);
  return issue.message;
}

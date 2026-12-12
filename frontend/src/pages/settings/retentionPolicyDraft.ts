import type {
  RetentionPolicyDays,
  RetentionPolicyReadValue,
  RetentionSettingsPolicies,
  RetentionSettingsResponsePolicies,
} from "@/lib/types";

// Strings belong to the custom input, including a temporarily empty field.
// Only an explicit "no automatic cleanup" selection means null.
export type RetentionDayInput = RetentionPolicyDays | string;
export type RetentionPolicyDraft = Record<keyof RetentionSettingsPolicies, RetentionDayInput>;

function dayInput(day: RetentionPolicyDays | RetentionPolicyReadValue): RetentionDayInput {
  if (day === null || typeof day === "number") return day;
  return day.raw_integer ?? day.value ?? null;
}

export function retentionPolicyDraft(policies: RetentionSettingsResponsePolicies): RetentionPolicyDraft {
  return {
    request_logs_retention_days: dayInput(policies.request_logs_retention_days),
    statistics_retention_days: dayInput(policies.statistics_retention_days),
    audit_logs_retention_days: dayInput(policies.audit_logs_retention_days),
    loadbalance_events_retention_days: dayInput(policies.loadbalance_events_retention_days),
  };
}

export function validRetentionDays(value: RetentionDayInput) {
  return value === null || (/^\d+$/.test(String(value)) && Number(value) >= 1 && Number(value) <= 36500);
}

function days(value: RetentionDayInput) {
  return value === null ? null : Number(value);
}

export function evaluateRetentionDraft(saved: RetentionPolicyDraft, draft: RetentionPolicyDraft) {
  const keys = Object.keys(saved) as (keyof RetentionPolicyDraft)[];
  const changed = keys.filter((key) => validRetentionDays(draft[key])
    ? days(saved[key]) !== days(draft[key])
    : saved[key] !== draft[key]);
  const policies: RetentionSettingsPolicies | null = Object.values(draft).every(validRetentionDays)
    ? {
        request_logs_retention_days: days(draft.request_logs_retention_days),
        statistics_retention_days: days(draft.statistics_retention_days),
        audit_logs_retention_days: days(draft.audit_logs_retention_days),
        loadbalance_events_retention_days: days(draft.loadbalance_events_retention_days),
      }
    : null;
  const destructive = policies !== null && changed.some((key) => {
    const before = days(saved[key]);
    const after = policies[key];
    return after !== null && (before === null || after < before);
  });
  return { dirty: changed.length > 0, destructive, policies };
}

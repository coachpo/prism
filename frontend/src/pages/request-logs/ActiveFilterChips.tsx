import { X } from "lucide-react";

import { Button } from "@/components/ui/button";
import { useLocale } from "@/i18n/useLocale";
import { applyRequestLogStatePatch } from "./queryParams";
import { requestLogWindow } from "./requestLogQuery";
import type { useRequestLogPageState } from "./useRequestLogPageState";
import { formatUnpricedReasonLabel } from "@/lib/costing";
import { getTimeLabel } from "./FiltersBar.constants";

type Actions = ReturnType<typeof useRequestLogPageState>;

type Chip = {
  key: string;
  label: string;
  onClear: () => void;
  value: string;
};

/**
 * Every filter actually in effect, as a closable chip.
 *
 * A deep link can arrive carrying half a dozen conditions that live behind a
 * collapsed "more filters" panel. Without this row the list looks like it is
 * showing everything while it is showing a slice, which is the same class of
 * mistake as painting a partial result as a complete one.
 */
export function ActiveFilterChips({ actions }: { actions: Actions }) {
  const { messages } = useLocale();
  const copy = messages.requestLogs;
  const { state } = actions;

  const knownLabels: Record<string, string> = {
    completed: copy.attemptResultCompleted, failed: copy.finalFailedChip,
    client_disconnected: copy.attemptResultClientDisconnected,
    priced: copy.pricingStatusPriced, unpriced: copy.pricingStatusUnpriced,
    ineligible: copy.pricingStatusIneligible, unknown: copy.unknown,
    "2xx": copy.twoHundredsOnly, "4xx": copy.fourHundredsOnly, "5xx": copy.fiveHundredsOnly,
    standard: copy.pricingCardStandard, tier_base: copy.pricingCardTierBase,
    tier_above: copy.pricingCardTierAbove, peak: copy.pricingCardPeak, offpeak: copy.pricingCardOffpeak,
    not_evaluated: copy.pricingSelectionNotEvaluated, not_applicable: copy.pricingSelectionNotApplicable,
    selected: copy.pricingSelectionSelected, unresolved: copy.pricingSelectionUnresolved,
  };
  const enumKeys = new Set(["final_result", "ingress_final_result", "status_family", "pricing_status", "pricing_card_role", "pricing_selection_state"]);
  const chips: Chip[] = [];
  const push = (key: string, label: string, value: string | null | undefined, onClear: () => void) => {
    if (!value) return;
    const visibleValue = key === "unpriced_reason" ? formatUnpricedReasonLabel(value) : enumKeys.has(key) ? value.split(",").map(item => knownLabels[item] ?? copy.unknown).join("、") : value;
    chips.push({ key, label, onClear, value: visibleValue });
  };

  // 按请求 ID 定位是 URL 里最强的一个条件，却是唯一不出现在生效筛选条里的。
  push("request_id", copy.requestId, state.request_id, () => actions.clearRequest());
  push("ingress_request_id", copy.ingressRequestId, state.ingress_request_id, () => actions.setIngressRequestId(""));
  push("ingress_model_id", copy.entryModel, state.model_id, () => actions.setModelId(""));
  push("attempt_target_model_id", copy.attemptTargetModel, state.resolved_target_model_id, () => actions.setResolvedTargetModelId(""));
  push("final_target_model_id", copy.finalTargetModel, state.final_target_model_id, () =>
    actions.replaceState(
      applyRequestLogStatePatch(state, { final_target_model_id: "" }),
    ),
  );
  push("final_result", copy.finalResult, state.final_result, () =>
    actions.replaceState(
      applyRequestLogStatePatch(state, { final_result: "" }),
    ),
  );
  push("endpoint_id", copy.endpoint, state.endpoint_id, () => actions.setEndpointId(""));
  push("terminal_target_id", copy.terminalTarget, state.terminal_target_id, () => actions.setTerminalTargetId(""));
  push("proxy_api_key_id", copy.proxyApiKey, state.proxy_api_key_id, () => actions.setProxyApiKeyId(""));
  push("client_rule_id", copy.clientRule, state.client_rule_id, () => actions.setClientRuleId(""));
  push("status_code", copy.statusCode, state.status_code, () => actions.setStatusCode(""));
  push("error_text", copy.errorText, state.error_text, () => actions.setErrorText(""));
  push("unpriced_reason", copy.unpricedReason, state.unpriced_reason, () => actions.setUnpricedReason(""));
  push("pricing_card_role", copy.pricingCardRole, state.pricing_card_role, () => actions.setPricingCardRole(""));
  push("pricing_selection_state", copy.pricingSelectionState, state.pricing_selection_state, () => actions.setPricingSelectionState(""));

  if (state.status_family !== "all") {
    push("status_family", copy.statusFamily, state.status_family, () => actions.setStatusFamily("all"));
  }
  if (state.pricing_status !== "all") {
    push("pricing_status", copy.pricedStatus, state.pricing_status, () => actions.setPricingStatus("all"));
  }
  if (state.ingress_final_result) {
    push("ingress_final_result", copy.finalResult, state.ingress_final_result, () => actions.setIngressFinalResult(""));
  }
  if (state.confirmed_failover) {
    push("confirmed_failover", copy.confirmedFailoverChip, copy.chipOn, () => actions.setConfirmedFailover(false));
  }
  const range = requestLogWindow(state);
  if (range !== "signed" && range !== "retained" && (range !== "24h" || state.explicitIngressDay)) {
    push("time_range", copy.timeRange, getTimeLabel(range), () => actions.setTimeRange("24h", false));
  }

  if (chips.length === 0 && range !== "signed") return null;

  return (
    <div
      data-testid="active-filter-chips"
      className="flex flex-wrap items-center gap-1.5"
      aria-label={copy.activeFiltersLabel}
    >
      {chips.length > 0 && (
        <span className="text-[11px] font-medium tracking-[0.04em] text-muted-foreground">
          {copy.activeFiltersLabel}
        </span>
      )}
      {chips.map((chip) => (
        <span
          key={chip.key}
          data-testid={`filter-chip-${chip.key}`}
          className="inline-flex h-5 items-center gap-1 rounded-[4px] border border-primary/25 bg-primary/10 pl-1.5 pr-0.5 text-xs text-primary"
        >
          <span className="text-muted-foreground">{chip.label}</span>
          <span className="max-w-40 truncate">{chip.value}</span>
          <button
            type="button"
            onClick={chip.onClear}
            aria-label={copy.removeFilterAria(chip.label)}
            className="flex size-4 items-center justify-center rounded-[3px] hover:bg-primary/20"
          >
            <X aria-hidden="true" className="size-3" />
          </button>
        </span>
      ))}
      {/* 全站只保留这一个「清除筛选条件」；28px 是最小命中区，20px 高的按钮
          恰恰出现在操作者最需要它的时候。 */}
      <Button
        type="button"
        variant="ghost"
        size="sm"
        className="h-7 px-2 text-xs"
        data-testid="request-logs-clear-filters"
        onClick={actions.clearFilters}
      >
        {range === "signed" ? copy.clearAnalysisFilters : messages.statistics.clearFilters}
      </Button>
    </div>
  );
}

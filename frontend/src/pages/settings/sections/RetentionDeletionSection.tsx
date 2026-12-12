import type { ReactNode } from "react";
import { Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Field, FieldDescription, FieldError, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { useLocale } from "@/i18n/useLocale";
import type { RetentionCoverageSummary, RetentionSettingsResponse } from "@/lib/types";
import { validRetentionDays, type RetentionDayInput, type RetentionPolicyDraft } from "../retentionPolicyDraft";
import { Skeleton } from "@/components/ui/skeleton";
import {
  OperatorCallout,
  OperatorInsetPanel,
  OperatorMissingValue,
  OperatorSectionCard,
  OperatorStatusBadge,
} from "@/shared/design-system";
import { useTimezone } from "@/hooks/useTimezone";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";

interface RetentionDeletionSectionProps {
  renderSectionSaveState: (section: "retention", isDirty: boolean) => ReactNode;
  retentionSettings: RetentionSettingsResponse | null;
  retentionDraft: RetentionPolicyDraft | null;
  retentionSettingsDirty: boolean;
  retentionSettingsLoading: boolean;
  retentionSettingsSaving: boolean;
  setRetentionDays: (key: keyof RetentionPolicyDraft, value: RetentionDayInput) => void;
  applyRecommendation: () => void;
}

const RETENTION_DAY_OPTIONS = [1, 7, 30, 90];

const COVERAGE_DATASETS = [
  ["request_logs", "requestLogsPolicy"],
  ["usage_request_events", "statisticsPolicy"],
  ["audit_logs", "auditLogsPolicy"],
  ["loadbalance_events", "loadbalanceEventsPolicy"],
] as const;

function toRetentionSelectValue(value: RetentionDayInput) {
  if (value === null) return "none";
  return typeof value === "number" && RETENTION_DAY_OPTIONS.includes(value) ? String(value) : "custom";
}

function formatCoverageTime(value: string | null | undefined, noCutoff: string, format: (value: string) => string) {
  if (!value) return noCutoff;
  return format(value);
}

function coverageState(coverage: RetentionCoverageSummary) {
  // owner 明确报告了缺口就不是完整覆盖，哪怕它同时把 complete 置为 true：
  // 缺口是「不能确认没有事件」的证据，界面不能只转述那个布尔值。
  if (coverageGaps(coverage).length > 0) return "partial";
  return coverage.complete && coverage.freshness === "fresh" ? "complete" : "partial";
}

function coverageGaps(coverage: RetentionCoverageSummary) {
  return Array.isArray(coverage.gaps) ? coverage.gaps : [];
}

/**
 * 缺口两端可能都是 null（该数据集与保留范围整段没有交集），那就只讲原因。
 * 两条呈现完全相同的缺口合并成一行：信息量一致，重复行只会读成渲染错误。
 */
function coverageGapLabels(
  coverage: RetentionCoverageSummary,
  copy: ReturnType<typeof useLocale>["messages"]["settingsRetentionDeletion"],
  format: (value: string) => string,
) {
  const labels = new Set<string>();
  for (const gap of coverageGaps(coverage)) {
    const reason = copy.coverageGapReason(
      typeof gap.reason === "string" ? gap.reason : "",
    );
    const from = typeof gap.from_time === "string" ? format(gap.from_time) : null;
    const to = typeof gap.to_time === "string" ? format(gap.to_time) : null;
    labels.add(from && to ? copy.coverageGapDetail(from, to, reason) : reason);
  }
  return [...labels];
}

type CoverageAxis = { start: number; end: number } | null;

/**
 * The shared time axis for the span bars: earliest known start to latest known
 * end across the datasets. Without a common axis the bars would be four
 * unrelated widths and could not be compared, which is the whole point of
 * showing them side by side.
 */
function coverageAxis(settings: RetentionSettingsResponse): CoverageAxis {
  const stamps: number[] = [];
  for (const [dataset] of COVERAGE_DATASETS) {
    const coverage = settings.actual_coverage?.[dataset as keyof RetentionSettingsResponse["actual_coverage"]];
    if (!coverage) continue;
    for (const value of [coverage.from_time, coverage.to_time]) {
      if (!value) continue;
      const parsed = new Date(value).getTime();
      if (Number.isFinite(parsed)) stamps.push(parsed);
    }
  }
  if (stamps.length < 2) return null;
  const start = Math.min(...stamps);
  const end = Math.max(...stamps);
  return end > start ? { start, end } : null;
}

function CoverageCard({
  axis,
  copy,
  coverage,
  format,
  label,
}: {
  axis: CoverageAxis;
  copy: ReturnType<typeof useLocale>["messages"]["settingsRetentionDeletion"];
  coverage: RetentionCoverageSummary | null;
  format: (value: string) => string;
  label: string;
}) {
  // Absent coverage is its own state: it does not mean the dataset is empty,
  // so it renders as unknown rather than as an empty span.
  if (!coverage) {
    return (
      <div className="flex flex-col gap-2 rounded-md border border-border bg-panel p-3" data-coverage-state="unknown">
        <div className="flex items-center gap-2">
          <OperatorStatusBadge intent="idle" preserveLabel label={copy.coverageStateUnknown} />
          <span className="text-xs font-medium">{label}</span>
        </div>
        <p className="text-xs text-muted-foreground">{copy.coverageStateUnknownReason}</p>
      </div>
    );
  }

  const state = coverageState(coverage);
  const fromLabel = formatCoverageTime(coverage.from_time, copy.noLogicalCutoff, format);
  const toLabel = coverage.to_time ? format(coverage.to_time) : null;
  const span = spanGeometry(axis, coverage);
  const gapLabels = coverageGapLabels(coverage, copy, format);

  return (
    <div className="flex flex-col gap-2 rounded-md border border-border bg-panel p-3" data-coverage-state={state}>
      <div className="flex flex-wrap items-center gap-2">
        <OperatorStatusBadge
          intent={state === "complete" ? "healthy" : "degraded"}
          preserveLabel
          label={state === "complete" ? copy.coverageStateComplete : copy.coverageStatePartial}
        />
        <span className="text-xs font-medium">{label}</span>
      </div>

      {span ? (
        <div
          className="h-1.5 w-full rounded-full bg-inset"
          role="img"
          aria-label={copy.coverageSpanAria(label, fromLabel, toLabel ?? copy.notAvailable)}
        >
          <div
            className={state === "complete" ? "h-full rounded-full bg-healthy" : "h-full rounded-full bg-degraded"}
            style={{ marginLeft: `${span.offsetPercent}%`, width: `${span.widthPercent}%` }}
          />
        </div>
      ) : (
        <p className="text-xs text-muted-foreground">{copy.coverageSpanUnknown}</p>
      )}

      <dl className="grid grid-cols-[auto_minmax(0,1fr)] gap-x-3 gap-y-0.5 text-xs">
        <dt className="text-muted-foreground">{copy.coverageFromLabel}</dt>
        <dd className="truncate font-mono tabular-nums">{fromLabel}</dd>
        <dt className="text-muted-foreground">{copy.coverageToLabel}</dt>
        <dd className="truncate font-mono tabular-nums">
          {toLabel ?? <OperatorMissingValue reason={copy.coverageToUnknownReason} />}
        </dd>
        <dt className="text-muted-foreground">{copy.coverageBasisLabel}</dt>
        {/* 「口径」这一栏说的是这个数从哪来、按什么算，不是后端字段路径。 */}
        <dd>{copy.coverageBasisSource(coverage.source)}</dd>
      </dl>

      {gapLabels.length > 0 ? (
        <div className="flex flex-col gap-0.5 text-xs">
          <p className="text-muted-foreground">{copy.coverageGapsTitle}</p>
          <ul className="list-inside list-disc">
            {gapLabels.map((gapLabel) => (
              <li key={gapLabel}>{gapLabel}</li>
            ))}
          </ul>
        </div>
      ) : null}
    </div>
  );
}

function spanGeometry(axis: CoverageAxis, coverage: RetentionCoverageSummary) {
  if (!axis) return null;
  // 边界未知就没有区间可画。用轴的两端顶替 null 会画出一条满格的条，
  // 把「起点终点都不知道」说成「覆盖了整段时间轴」，与 `?? 0` 同类。
  if (!coverage.from_time || !coverage.to_time) return null;
  const from = new Date(coverage.from_time).getTime();
  const to = new Date(coverage.to_time).getTime();
  if (!Number.isFinite(from) || !Number.isFinite(to) || to <= from) return null;
  const total = axis.end - axis.start;
  const offsetPercent = Math.max(0, Math.min(100, ((from - axis.start) / total) * 100));
  const widthPercent = Math.max(2, Math.min(100 - offsetPercent, ((to - from) / total) * 100));
  return { offsetPercent, widthPercent };
}

export function RetentionDeletionSection({
  renderSectionSaveState,
  retentionSettings,
  retentionDraft,
  retentionSettingsDirty,
  retentionSettingsLoading,
  retentionSettingsSaving,
  setRetentionDays,
  applyRecommendation,
}: RetentionDeletionSectionProps) {
  const { messages } = useLocale();
  const { format } = useTimezone();
  const copy = messages.settingsRetentionDeletion;

  return (
    <section id="retention" tabIndex={-1} className="scroll-mt-24">
      <OperatorSectionCard
        title={(
          <span className="flex items-center gap-2">
            <Trash2 data-icon="inline-start" />
            {copy.retentionPolicyTitle}
          </span>
        )}
        description={copy.retentionPolicyDescription}
        actions={renderSectionSaveState("retention", retentionSettingsDirty)}
        contentClassName="flex flex-col gap-4"
      >
        {retentionSettingsLoading ? (
          <div className="flex flex-col gap-2" aria-hidden="true">
            <Skeleton className="h-9 rounded" />
            <Skeleton className="h-9 rounded" />
            <Skeleton className="h-9 rounded" />
            <Skeleton className="h-9 rounded" />
          </div>
        ) : retentionSettings && retentionDraft ? (
          <>
            {retentionSettings.state === "repair_required" ? (
              <OperatorCallout intent="danger" title={copy.repairRequired} description={copy.repairRequiredDescription} />
            ) : null}
            {/* 卡头已经写了同样的标题和描述，这里不再复述一遍。四个字段共用的
                逻辑 cutoff 口径提到块级说明位，只讲一次而不是每个字段各讲一次。 */}
            <OperatorInsetPanel description={copy.logicalCutoffDescription}>
              <div className="grid gap-4 md:grid-cols-2">
                {([
                  { key: "request_logs_retention_days", label: copy.requestLogsPolicy },
                  { key: "statistics_retention_days", label: copy.statisticsPolicy },
                  { key: "audit_logs_retention_days", label: copy.auditLogsPolicy },
                  { key: "loadbalance_events_retention_days", label: copy.loadbalanceEventsPolicy },
                ] as const).map(({ key, label }) => {
                  const value = retentionDraft[key];
                  const selectValue = toRetentionSelectValue(value);
                  const invalid = !validRetentionDays(value);
                  return (
                    <Field key={key}>
                      <FieldLabel htmlFor={key}>{label}</FieldLabel>
                      <Select
                        value={selectValue}
                        disabled={retentionSettingsSaving}
                        onValueChange={(nextValue) => {
                          if (nextValue === "custom") setRetentionDays(key, String(value ?? ""));
                          else setRetentionDays(key, nextValue === "none" ? null : Number(nextValue));
                        }}
                      >
                        <SelectTrigger id={key}>
                          <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectGroup>
                            <SelectItem value="none">{copy.noAutomaticCleanup}</SelectItem>
                            {RETENTION_DAY_OPTIONS.map((days) => (
                              <SelectItem key={days} value={String(days)}>{copy.retentionDays(days)}</SelectItem>
                            ))}
                            <SelectItem value="custom">{copy.customRetention}</SelectItem>
                          </SelectGroup>
                        </SelectContent>
                      </Select>
                      {selectValue === "custom" ? (
                        <Input
                          type="number"
                          min={1}
                          max={36500}
                          step={1}
                          required
                          disabled={retentionSettingsSaving}
                          value={value ?? ""}
                          aria-label={copy.customRetentionValue(label)}
                          aria-invalid={invalid}
                          aria-describedby={invalid ? `${key}-error` : undefined}
                          onChange={(event) => setRetentionDays(key, event.target.value)}
                        />
                      ) : null}
                      {/* 只有值本身另有含义时才补一句：非法输入，或者选了「不自动清理」。
                          正常态的口径说明由整块的描述承担。 */}
                      {invalid ? (
                        <FieldError id={`${key}-error`}>{copy.retentionRangeInvalid}</FieldError>
                      ) : value === null ? (
                        <FieldDescription>{copy.noAutomaticCleanupDescription}</FieldDescription>
                      ) : null}
                    </Field>
                  );
                })}
              </div>
              {retentionSettings.recommendations[0] ? (
                <div className="mt-4 flex flex-col gap-2 rounded-lg border border-border bg-panel p-3 sm:flex-row sm:items-center sm:justify-between">
                  {/* 这块嵌在 OperatorInsetPanel（同样是 bg-inset + 边框）里，
                      用 panel 底色往上提一层，才不是同色套同色。 */}
                  <p className="text-sm text-muted-foreground">{copy.recommendationDescription}</p>
                  <Button type="button" variant="outline" size="sm" disabled={retentionSettingsSaving} onClick={applyRecommendation}>{copy.applyRecommendation}</Button>
                </div>
              ) : null}
            </OperatorInsetPanel>
            <OperatorInsetPanel title={copy.actualCoverageTitle} description={copy.actualCoverageDescription}>
              <div className="grid gap-3 md:grid-cols-2">
                {COVERAGE_DATASETS.map(([dataset, labelKey]) => (
                  <CoverageCard
                    key={dataset}
                    axis={coverageAxis(retentionSettings)}
                    copy={copy}
                    coverage={
                      retentionSettings.actual_coverage?.[
                        dataset as keyof RetentionSettingsResponse["actual_coverage"]
                      ] ?? null
                    }
                    format={format}
                    label={copy[labelKey]}
                  />
                ))}
              </div>
            </OperatorInsetPanel>
            <OperatorCallout intent="info" description={copy.coverageConsequence} />
          </>
        ) : (
          <OperatorCallout intent="warning" description={copy.retentionLoadedFailed} />
        )}

      </OperatorSectionCard>
    </section>
  );
}

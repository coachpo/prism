import { ObserveFragmentStamp } from "./ObserveFragmentStamp";
import { ObservePageGeneratedAtProvider, observePageGeneratedAt } from "./observeStampReference";
import { useAuth } from "@/context/useAuth";
import { useObserveReadCycle } from "./observeReadCycleContext";
import { ObserveReadCycleProvider } from "./ObserveReadCycleProvider";
import { useObserveAutoRefresh, type ObserveRefreshInterval } from "./useObserveAutoRefresh";
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { useCallback, useEffect, useMemo, useState } from "react";
import { Link, useNavigate, useSearch } from "@tanstack/react-router";
import { Button } from "@/components/ui/button";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { observeRoute } from "@/app/router/appRouter";
import { ObserveControlBar } from "@/features/observe/ObserveControlBar";
import { ObserveExportButton } from "@/features/observe/ObserveExportButton";
import { ObserveFreshnessBar } from "@/features/observe/ObserveFreshnessBar";
import { RoutingHealthEntryCard } from "@/features/observe/RoutingHealthEntryCard";
import { TerminalTargetDrillDown } from "@/features/observe/TerminalTargetDrillDown";
import {
  defaultMetricForScope,
  groupBelongsToScope,
  isObserveGroupBy,
  isObserveMetric,
  isObservePreset,
  isObserveScope,
  isValidMetricForScope,
  OBSERVE_SCOPES,
  type ObserveGroupBy,
  type ObserveMetric,
  type ObservePreset,
  type ObserveScope,
} from "@/features/observe/observeSearch";
import { ObserveActivityTable } from "@/features/observe/ObserveActivityTable";
import { ObserveErrorWorkbench } from "@/features/observe/ObserveErrorWorkbench";
import { ObserveMainChart } from "@/features/observe/ObserveMainChart";
import { ObserveScopedCoverageWarnings } from "@/features/observe/ObserveScopedCoverageWarnings";
import { useUsageSeriesFragment } from "@/features/observe/useObserveSeries";
import { NowStrip } from "@/features/observe/NowStrip";
import {
  useObserveAnalysisContext,
  useObserveFragments,
} from "@/features/observe/useObserveFragments";
import { WindowKpiGrid } from "@/features/observe/WindowKpiGrid";
import { SetupCard } from "@/features/observe/SetupCard";
import { useSetupCoordinator } from "@/features/observe/useSetupCoordinator";
import { useLocale } from "@/i18n/useLocale";
import { coverageNotice } from "@/shared/coverageNotice";
import {
  OperatorCallout,
  OperatorPageHeader,
  OperatorSectionCard,
} from "@/shared/design-system";

/**
 * One view, not two. `overview` and `analytics` used to render the same KPI
 * row and the same main chart twice; the window KPIs and the chart now render
 * once and the tab strip became a content switcher over what sits below them.
 *
 * `events` is still accepted by the search schema so old deep links parse, but
 * it never renders here: the router sends it to /observe/routing-health.
 */
const OBSERVE_VIEWS = [
  "trend",
  "errors",
  "activity",
  "terminal_targets",
] as const;

type ObserveView = (typeof OBSERVE_VIEWS)[number];

function resolveView(tab: string): ObserveView {
  // Both pre-redesign tabs rendered the main chart, so both legacy names land
  // on the trend view; the error panel and the drill-down, which used to be
  // stacked under `analytics`, now have switcher values of their own.
  if ((OBSERVE_VIEWS as readonly string[]).includes(tab))
    return tab as ObserveView;
  return "trend";
}

export function ObservePage() {
  const { phase } = useAuth();
  return <ObserveReadCycleProvider key={phase.session_epoch}><ObservePageContent /></ObserveReadCycleProvider>;
}

function ObservePageContent() {
  const cycle = useObserveReadCycle();
  const [refreshInterval, setRefreshInterval] = useState<ObserveRefreshInterval>(0);
  const { messages } = useLocale();
  const navigate = useNavigate();
  const search = useSearch({ from: observeRoute.id });

  const view = resolveView(search.tab);
  const preset = isObservePreset(search.preset) ? search.preset : "24h";
  const rawScope = isObserveScope(search.scope) ? search.scope : "ingress";
  const scope: ObserveScope = rawScope;
  const rawMetric = search.metric;
  const metric =
    isObserveMetric(rawMetric) && isValidMetricForScope(rawMetric, scope)
      ? rawMetric
      : defaultMetricForScope(scope);
  const parsedGroupBy = isObserveGroupBy(search.group_by)
    ? search.group_by
    : "none";
  // The error view renders no grouped ranking and carries no grouping control,
  // so a `group_by` in its URL is read-only-not-writable: it re-bases a read
  // nobody can see or undo. It is dropped instead of left dangling.
  const groupBy =
    view === "errors" || !groupBelongsToScope(parsedGroupBy, scope)
      ? "none"
      : parsedGroupBy;
  const needsMetricNormalize = rawMetric !== metric;
  const needsGroupNormalize = parsedGroupBy !== groupBy;
  /**
   * A scope switch that rewrites the metric or the grouping must say so: the
   * same URL, shared or reloaded, otherwise renders a different chart under an
   * unchanged-looking control strip.
   */
  const [scopeRewrite, setScopeRewrite] = useState<{
    fromMetric: ObserveMetric | null;
    toMetric: ObserveMetric;
    fromGroup: ObserveGroupBy | null;
  } | null>(null);
  useEffect(() => {
    if (!needsMetricNormalize && !needsGroupNormalize) return;
    const fromMetric =
      isObserveMetric(rawMetric) && !isValidMetricForScope(rawMetric, scope)
        ? rawMetric
        : null;
    const fromGroup =
      view !== "errors" &&
      parsedGroupBy !== "none" &&
      !groupBelongsToScope(parsedGroupBy, scope)
        ? parsedGroupBy
        : null;
    if (fromMetric || fromGroup) {
      // eslint-disable-next-line react-hooks/set-state-in-effect
      setScopeRewrite({ fromMetric, toMetric: metric, fromGroup });
    }
    void navigate({
      to: "/observe",
      search: {
        ...search,
        metric,
        group_by: groupBy === "none" ? undefined : groupBy,
      },
      replace: true,
      resetScroll: false,
    });
  }, [
    needsMetricNormalize,
    needsGroupNormalize,
    metric,
    groupBy,
    navigate,
    parsedGroupBy,
    rawMetric,
    search,
    scope,
    view,
  ]);

  const setSearch = useCallback(
    (patch: Record<string, string | undefined>) => {
      // Every control on this page — the view switcher, the metric and grouping
      // toggles, the window preset — writes to the URL. They are in-page state
      // changes, not navigations, so the router's default scroll reset would
      // yank the operator back to the top of a long page mid-inspection.
      void navigate({
        to: "/observe",
        search: { ...search, ...patch },
        resetScroll: false,
      });
    },
    [navigate, search],
  );

  const setView = useCallback(
    (value: string) => {
      // The switcher rides on the existing `tab` key so deep links keep working.
      if ((OBSERVE_VIEWS as readonly string[]).includes(value))
        setSearch({ tab: value });
    },
    [setSearch],
  );

  const setPreset = useCallback(
    (value: ObservePreset) => {
      setSearch({ preset: value });
    },
    [setSearch],
  );

  const fragments = useObserveFragments(preset);
  const usageNotice = coverageNotice(fragments.queryContext.data?.usage_coverage, messages.honesty);
  const analysisContext = useObserveAnalysisContext(preset, scope);
  const setup = useSetupCoordinator();
  const chartState = useMemo(
    () => ({ metric, groupBy, interval: search.interval ?? "auto", scope }),
    [metric, groupBy, scope, search.interval],
  );
  const seriesFragment = useUsageSeriesFragment(
    analysisContext.data?.query_context ?? null,
    chartState,
    analysisContext.phase,
    preset,
  );

  const refreshing =
    cycle.busy ||
    fragments.now.phase === "loading" ||
    fragments.summary.phase === "loading" ||
    analysisContext.phase === "loading" ||
    seriesFragment.phase === "loading" ||
    setup.loading;

  const refresh = useCallback(() => {
    if (cycle.isBusy()) return;
    fragments.refresh();
    analysisContext.refresh();
    setup.refresh();
    cycle.advance();
  }, [cycle, fragments, analysisContext, setup]);
  const visible = useObserveAutoRefresh(refreshInterval, refresh, cycle.isBusy);

  /** The bucket width the server actually applied, not the requested `auto`. */
  const effectiveInterval = seriesFragment.data?.interval ?? null;

  const configurationReady = setup.state.route_configured_count === 4;
  // 配置完成后，这张卡剩下的事是请用户用真实请求确认连接。所选时间范围内已有
  // 成功完成的请求时，它已无事可确认；汇总读取失败时无法作证，照旧显示。
  const setupStillUseful =
    fragments.summary.data !== null
      ? fragments.summary.data.completed_count === 0
      : fragments.summary.phase === "error";
  const setupCard = (
    <SetupCard
        state={setup.state}
        collapsed={setup.collapsed}
        cardRef={setup.cardRef}
        onBlurCapture={setup.handleBlurCapture}
        onRetry={setup.refresh}
        onToggle={setup.toggleDisclosure}
      />
  );

  return (
    <ObservePageGeneratedAtProvider value={observePageGeneratedAt(fragments.now, fragments.summary)}>
    <div
      data-testid="observe-page"
      className="flex flex-col gap-[var(--density-page-gap)]"
    >
      <OperatorPageHeader
        title={messages.observe.pageTitle}
        description={messages.observe.pageDescription}
        actions={
          <>
          <Button asChild size="sm">
            {configurationReady ? <Link to="/system/proxy-keys">{messages.setup.openClient}</Link> : <Link to="/route/models" search={{ action: "create" }}>{messages.setup.addModel}</Link>}
          </Button>
          <ObserveExportButton
            preset={preset}
            metric={metric}
            scope={scope}
            groupBy={groupBy}
            interval={search.interval ?? "auto"}
            costSegmentKey={search.cost_segment_key}
            queryContextFragment={analysisContext}
            summaryFragment={fragments.summary}
            nowFragment={fragments.now}
            seriesFragment={seriesFragment}
          />
          </>
        }
      />

      <ObserveFreshnessBar
        basis={messages.observe.windowBasis(
          messages.observe.presetName(preset),
        )}
        nowFragment={fragments.now}
        summaryFragment={fragments.summary}
        onRefresh={refresh}
        refreshing={refreshing}
      />

      <div className="flex flex-wrap items-center gap-2">
        <span id="observe-refresh-label" className="text-xs text-muted-foreground">{messages.observe.autoRefreshLabel}</span>
        <Select value={String(refreshInterval)} onValueChange={value => setRefreshInterval(Number(value) as ObserveRefreshInterval)}>
          <SelectTrigger aria-labelledby="observe-refresh-label" className="w-32"><SelectValue /></SelectTrigger>
          <SelectContent><SelectGroup>
            <SelectItem value="0">{messages.observe.autoRefreshOff}</SelectItem>
            <SelectItem value="30">{messages.observe.autoRefresh30}</SelectItem>
            <SelectItem value="60">{messages.observe.autoRefresh60}</SelectItem>
          </SelectGroup></SelectContent>
        </Select>
        {refreshInterval > 0 && <span role="status" className="text-xs text-muted-foreground">{visible ? messages.observe.autoRefreshWaiting : messages.observe.autoRefreshPaused}</span>}
      </div>

      {!configurationReady ? setupCard : null}



      <ObserveControlBar preset={preset} onPresetChange={setPreset} />

      {view !== "trend" && usageNotice ? (
        <OperatorCallout
          intent="warning"
          title={messages.observe.retentionCoverageTitle}
        >
          <p>{messages.observe.retentionCoverageDescription(usageNotice.reason)}</p>
          <Link
            className="mt-2 inline-flex text-sm font-medium text-primary underline-offset-4 hover:underline"
            to="/system/settings?scope=instance&section=retention"
          >
            {messages.observe.retentionCoverageLink}
          </Link>
        </OperatorCallout>
      ) : null}

      <Tabs
        value={view}
        onValueChange={setView}
        className="flex flex-col gap-3"
      >
        <TabsList
          aria-label={messages.observe.viewSwitcherLabel}
          className="grid h-8 w-full max-w-md grid-cols-4 rounded-md border border-border bg-inset p-0.5"
        >
          <TabsTrigger value="trend">{messages.observe.viewTrend}</TabsTrigger>
          <TabsTrigger value="errors">
            {messages.observe.viewErrors}
          </TabsTrigger>
          <TabsTrigger value="activity">
            {messages.observe.viewActivity}
          </TabsTrigger>
          <TabsTrigger value="terminal_targets">
            {messages.observe.viewTerminalTargets}
          </TabsTrigger>
        </TabsList>
      </Tabs>

      {view === "trend" ? (
        <>
          <ObserveFragmentStamp generatedAt={fragments.summary.data?.generated_at} from={fragments.summary.data?.coverage.from_time} to={fragments.summary.data?.coverage.to_time} />
          <WindowKpiGrid fragment={fragments.summary} onRetry={fragments.refresh} />
        </>
      ) : null}

      {view === "trend" || view === "errors" ? (
        <div className="flex flex-wrap items-center gap-2">
          <span className="text-xs font-medium text-muted-foreground">
            {messages.observe.analysisScopeLabel}
          </span>
          <ToggleGroup
            type="single"
            variant="outline"
            size="sm"
            value={scope}
            aria-label={messages.observe.analysisScopeLabel}
            onValueChange={(value) => {
              if (!value || !isObserveScope(value)) return;
              const nextScope = value as ObserveScope;
              const metricKept = isValidMetricForScope(metric, nextScope);
              const nextMetric = metricKept
                ? metric
                : defaultMetricForScope(nextScope);
              const groupKept = groupBelongsToScope(groupBy, nextScope);
              setScopeRewrite(
                metricKept && groupKept
                  ? null
                  : {
                      fromMetric: metricKept ? null : metric,
                      toMetric: nextMetric,
                      fromGroup: groupKept || groupBy === "none" ? null : groupBy,
                    },
              );
              setSearch({
                scope: nextScope === "ingress" ? undefined : nextScope,
                metric: nextMetric,
                group_by: groupKept ? groupBy : "none",
              });
            }}
          >
            {OBSERVE_SCOPES.map((value) => (
              <ToggleGroupItem key={value} value={value}>
                {messages.observe.analysisScopeName(value)}
              </ToggleGroupItem>
            ))}
          </ToggleGroup>
          <span className="text-xs text-muted-foreground">
            {messages.observe.analysisScopeBasis(scope)}
          </span>
        </div>
      ) : null}

      {(view === "trend" || view === "errors") &&
      analysisContext.phase === "ready" &&
      analysisContext.data ? (
        <ObserveScopedCoverageWarnings
          scope={scope}
          usageCoverage={analysisContext.data.usage_coverage}
          requestCoverage={analysisContext.data.request_coverage}
        />
      ) : null}

      {view === "trend" ? (
        <OperatorSectionCard
          title={messages.observe.mainChartTitle}
          // 这张图用的就是页级时间窗，新鲜度栏已经写过一次口径：只有块级
          // 口径与页级不同才需要在块上重述。桶宽是这张图独有的基准，留着。
          description={
            effectiveInterval
              ? messages.observe.bucketBasis(
                  messages.observe.intervalName(effectiveInterval),
                )
              : undefined
          }
        >
          {scopeRewrite ? (
            <OperatorCallout
              intent="muted"
              className="mb-3"
              data-testid="observe-scope-rewrite-notice"
              title={messages.observe.scopeRewriteTitle}
            >
              {scopeRewrite.fromMetric ? (
                <p>
                  {messages.observe.scopeRewriteMetric(
                    messages.observe.metricName(scopeRewrite.fromMetric),
                    messages.observe.metricName(scopeRewrite.toMetric),
                  )}
                </p>
              ) : null}
              {scopeRewrite.fromGroup ? (
                <p>
                  {messages.observe.scopeRewriteGroup(
                    messages.observe.groupName(scopeRewrite.fromGroup),
                  )}
                </p>
              ) : null}
            </OperatorCallout>
          ) : null}
          <ObserveFragmentStamp generatedAt={seriesFragment.data?.generated_at} from={seriesFragment.data?.coverage.from_time} to={seriesFragment.data?.coverage.to_time} stale={seriesFragment.stale} />
          <ObserveMainChart
            fragment={seriesFragment}
            metric={metric}
            groupBy={groupBy}
            interval={search.interval ?? "auto"}
            view={search.view === "table" ? "table" : "chart"}
            onViewChange={(next) =>
              setSearch({ view: next === "chart" ? undefined : next })
            }
            onMetricChange={(next) => {
              setScopeRewrite(null);
              setSearch({ metric: next });
            }}
            onGroupByChange={(next) => {
              setScopeRewrite(null);
              setSearch({ group_by: next });
            }}
            onIntervalChange={(next) => setSearch({ interval: next })}
            onRetry={seriesFragment.refresh}
            scope={scope}
          />
          <div className="mt-2 flex justify-end">
            {/* 趋势 → 错误是保持同口径的唯一入口：文字高 16px，命中区靠
                上下各 6px 的内边距补到 28px，视觉行高不变。 */}
            <button
              type="button"
              className="-my-1.5 inline-flex min-h-7 items-center py-1.5 text-xs text-primary underline-offset-4 hover:underline"
              onClick={() => setView("errors")}
            >
              {messages.observe.viewLinkedErrors}
            </button>
          </div>
        </OperatorSectionCard>
      ) : null}

      {view === "errors" ? (
        <OperatorSectionCard
          title={messages.observe.errorPanelTitle}
          description={messages.observe.errorPanelDescription}
        >
          <ObserveErrorWorkbench
            basisKey={preset}
            contextError={analysisContext.error}
            groupBy={groupBy}
            queryContext={
              analysisContext.data?.query_context ?? null
            }
            scope={scope}
          />
        </OperatorSectionCard>
      ) : null}

      {view === "activity" ? (
        <OperatorSectionCard
          className="gap-0"
          contentClassName="px-0"
          title={messages.observe.activityTitle}
          description={messages.observe.activityIngressDescription}
        >
          <ObserveActivityTable
            preset={preset}
            onPresetChange={setPreset}
            queryContext={fragments.queryContext.data?.query_context ?? null}
            contextError={fragments.queryContext.error}
            onContextRetry={refresh}
          />
        </OperatorSectionCard>
      ) : null}

      {view === "terminal_targets" ? (
        <OperatorSectionCard
          title={messages.observe.ttDrillDownTitle}
          description={messages.observe.terminalTargetWindowNote(
            messages.observe.presetName(preset),
          )}
        >
          <TerminalTargetDrillDown
            key={preset}
            preset={preset}
            scope={search.tt_scope === "route_attempt" ? "route_attempt" : "final_execution"}
            onScopeChange={(next) =>
              setSearch({
                tt_scope: next === "final_execution" ? undefined : next,
              })
            }
          />
        </OperatorSectionCard>
      ) : null}

      {view === "trend" ? (
      <OperatorSectionCard
        title={messages.observe.nowLabel}
        description={messages.observe.nowBasis}
      >
        <ObserveFragmentStamp generatedAt={fragments.now.data?.generated_at} />
        <NowStrip fragment={fragments.now} onRetry={fragments.refresh} />
      </OperatorSectionCard>
      ) : null}
      <RoutingHealthEntryCard />
      {configurationReady && setupStillUseful ? setupCard : null}
    </div>
    </ObservePageGeneratedAtProvider>
  );
}

export default ObservePage;

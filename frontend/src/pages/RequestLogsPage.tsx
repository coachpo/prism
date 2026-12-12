import { ChainRankingControls } from "./request-logs/ChainRankingControls";
import { useCallback, useEffect, useMemo, useState } from "react";
import { Link } from "@tanstack/react-router";
import { useTimezone } from "@/hooks/useTimezone";
import { coverageNotice } from "@/shared/coverageNotice";
import { useLocale } from "@/i18n/useLocale";
import { useRequestLogPageState } from "./request-logs/useRequestLogPageState";
import { useRequestLogDetail } from "./request-logs/useRequestLogDetail";
import { useRequestLogsPageData } from "./request-logs/useRequestLogsPageData";
import { downloadRequestLogsCsv } from "./request-logs/requestLogsCsv";
import { exactIngressReadsRetainedBounds } from "./request-logs/requestLogQuery";
import {
  DEFAULT_CHAIN_COLUMN_PREFERENCES,
  DEFAULT_COLUMN_PREFERENCES,
  loadChainColumnPreferences,
  loadColumnPreferences,
  saveChainColumnPreferences,
  saveColumnPreferences,
} from "./request-logs/requestLogColumnPreferences";
import { getChainColumns } from "./request-logs/chainColumns";
import { getColumns } from "./request-logs/columns";
import { RequestFocusBanner } from "./request-logs/RequestFocusBanner";
import { FiltersBar } from "./request-logs/FiltersBar";
import { RequestLogsTable } from "./request-logs/RequestLogsTable";
import { ColumnToggleMenu } from "./request-logs/ColumnToggleMenu";
import { RequestResponsiveFilters } from "./request-logs/RequestResponsiveFilters";
import { RequestComparisonPanel } from "./request-logs/RequestComparisonPanel";
import { RequestMobileSummary } from "./request-logs/RequestMobileSummary";
import { IngressChainsTable } from "./request-logs/IngressChainsTable";
import { RequestLogDetailSheet } from "./request-logs/RequestLogDetailSheet";
import { Download, ListFilter, SearchX } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import {
  OperatorCallout,
  OperatorClippedBadge,
  OperatorEmptyState,
  OperatorErrorState,
  OperatorFreshnessBar,
  OperatorMissingValue,
  OperatorPageHeader,
  OperatorPageShell,
  OperatorRetryButton,
  OperatorStalenessBadge,
} from "@/shared/design-system";
import { getTimeLabel } from "./request-logs/FiltersBar.constants";
import { ActiveFilterChips } from "./request-logs/ActiveFilterChips";
import { RequestLogsViewToolbar } from "./request-logs/RequestLogsViewToolbar";
import {
  decodeObserveReturn,
  observeReturnToSearch,
} from "@/lib/observeReturn";

export function RequestLogsPage() {
  const { format } = useTimezone();
  const { messages } = useLocale();
  const actions = useRequestLogPageState();
  const { state, isExactMode } = actions;
  const [exportingCsv, setExportingCsv] = useState(false);
  const exportCsv = async () => {
    setExportingCsv(true);
    try {
      await downloadRequestLogsCsv(state);
    } finally {
      setExportingCsv(false);
    }
  };
  const [columnPreferences, setColumnPreferences] = useState(() =>
    loadColumnPreferences(),
  );
  // 两个视图渲染的是两套列，列选择器必须按当前视图取定义与偏好，
  // 否则勾掉的项与表头对不上，勾了也毫无视觉变化。
  const [chainColumnPreferences, setChainColumnPreferences] = useState(() =>
    loadChainColumnPreferences(),
  );
  const isChainView = state.view === "ingress_chains";

  const handleToggleColumn = useCallback((key: string) => {
    setColumnPreferences((current) => {
      const nextKeys = current.visibleKeys.includes(key)
        ? current.visibleKeys.filter((visibleKey) => visibleKey !== key)
        : [...current.visibleKeys, key];
      const next = { version: 6 as const, visibleKeys: nextKeys };
      saveColumnPreferences(next);
      return next;
    });
  }, []);

  const handleResetColumns = useCallback(() => {
    const defaults = DEFAULT_COLUMN_PREFERENCES;
    saveColumnPreferences(defaults);
    setColumnPreferences(defaults);
  }, []);

  const handleToggleChainColumn = useCallback((key: string) => {
    setChainColumnPreferences((current) => {
      const nextKeys = current.visibleKeys.includes(key)
        ? current.visibleKeys.filter((visibleKey) => visibleKey !== key)
        : [...current.visibleKeys, key];
      const next = { version: 1 as const, visibleKeys: nextKeys };
      saveChainColumnPreferences(next);
      return next;
    });
  }, []);

  const handleResetChainColumns = useCallback(() => {
    const defaults = DEFAULT_CHAIN_COLUMN_PREFERENCES;
    saveChainColumnPreferences(defaults);
    setChainColumnPreferences(defaults);
  }, []);

  const columnToggleOptions = useMemo(
    () =>
      isChainView
        ? getChainColumns()
        : getColumns().map((column) => ({
            key: column.key,
            label: column.label,
          })),
    [isChainView],
  );

  const {
    items,
    total,
    totalIsExact,
    hasMoreRows,
    loading,
    error,
    stale,
    lastLoadedAt,
    filterOptions,
    filterOptionsLoaded,
    refresh,
    loadMoreChainRows,
    nextChainCursor,
    previousChainCursor,
    chainPageStart,
    hasMoreChains,
    chains,
    chainPageCounts,
    ranking,
    coverage: retainedCoverage,
    readKind,
    chainRowReads,
  } = useRequestLogsPageData({
    revision: 0, state, enabled: !isExactMode, setChainCursor: actions.setChainCursor,
  });

  // A page turn withdraws the old rows for skeletons; a same-scope refresh
  // keeps them rendered until its own read resolves.
  const replacingRows = loading && readKind === "replace";
  // The coordinator keeps the previous view's metadata for reuse. Only a
  // refresh, not a new window, can continue displaying that coverage.
  const awaitingWindow = loading && readKind !== "refresh";
  const coverage = awaitingWindow ? null : retainedCoverage;

  const selectedRequestId = useMemo(() => {
    if (isExactMode) {
      return /^[0-9]+$/.test(state.request_id) ? state.request_id : null;
    }
    return /^[0-9]+$/.test(state.selected_request_id)
      ? state.selected_request_id
      : null;
  }, [isExactMode, state.request_id, state.selected_request_id]);

  const {
    request: selectedRequest,
    loading: detailLoading,
    error: detailError,
    notFound: detailNotFound,
  } = useRequestLogDetail({
    requestId: selectedRequestId,
    enabled: selectedRequestId !== null,
  });

  // A failed list read owns the table area (Honesty Contract): it replaces the
  // table instead of letting an empty list and a zero total speak for it. When
  // the retained rows are still the ones this query asked for, the read keeps
  // them and the staleness badge carries the failure instead.
  const listReadFailed = error !== null && !stale;
  const showExactNotFound = isExactMode && !detailLoading && detailNotFound;
  const listVisibleRequestId = useMemo(() => {
    const parsed = items.find(
      (item) => item.request_log_id === selectedRequestId,
    );
    return parsed ? selectedRequestId : selectedRequestId;
  }, [items, selectedRequestId]);

  const sheetOpen = selectedRequest !== null;
  const selectedAttemptIndex =
    state.view === "attempts" && selectedRequestId !== null
      ? items.findIndex((item) => item.request_log_id === selectedRequestId)
      : -1;
  const observeReturn = decodeObserveReturn(state.observe_return);

  const handleSelectRequest = useCallback(
    (id: string) => {
      actions.selectRequest(id);
    },
    [actions],
  );

  useEffect(() => {
    if (!sheetOpen || state.view !== "attempts") return;
    const handleKeyDown = (event: KeyboardEvent) => {
      if (
        event.key === "ArrowDown" &&
        selectedAttemptIndex >= 0 &&
        selectedAttemptIndex < items.length - 1
      ) {
        event.preventDefault();
        handleSelectRequest(items[selectedAttemptIndex + 1].request_log_id);
      } else if (event.key === "ArrowUp" && selectedAttemptIndex > 0) {
        event.preventDefault();
        handleSelectRequest(items[selectedAttemptIndex - 1].request_log_id);
      }
    };
    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, [handleSelectRequest, items, selectedAttemptIndex, sheetOpen, state.view]);

  const handleCloseRequest = () => {
    if (isExactMode) {
      actions.clearRequest();
      return;
    }

    actions.clearSelectedRequest();
  };

  // 「全部」在后端解析成保留期内的全部，不是全部历史。选择器上写什么，
  // 这里就必须写出它实际解析成了哪个窗口，以及更早的记录去了哪里。
  const declaredWindowLabel =
    state.from_time && state.to_time
      ? `${format(state.from_time)} — ${format(state.to_time)}`
      : getTimeLabel(
          exactIngressReadsRetainedBounds(state) ? "all" : state.time_range,
        );
  const windowBasis = [
    messages.requestLogs.windowBasis(declaredWindowLabel),
    coverage
      ? messages.requestLogs.windowEffectiveRange(
          format(coverage.effective_from_time),
          format(coverage.effective_to_time),
        )
      : null,
  ]
    .filter(Boolean)
    .join(" · ");

  const notice = coverageNotice(coverage, messages.honesty);
  // 精确查找本来就读全部保留数据，「改为全部时间」不会多出任何一行。
  const canWidenToAllTime =
    state.time_range !== "all" &&
    !(state.from_time && state.to_time) &&
    !exactIngressReadsRetainedBounds(state);
  const emptyStateAction =
    canWidenToAllTime || actions.hasActiveFilters ? (
      <>
        {canWidenToAllTime ? (
          <Button
            variant="outline"
            size="sm"
            data-testid="request-logs-empty-all-time"
            onClick={() => actions.setTimeRange("all")}
          >
            {messages.requestLogs.emptySwitchToAllTime}
          </Button>
        ) : null}
        {actions.hasActiveFilters ? (
          <Button variant="ghost" size="sm" onClick={actions.clearFilters}>
            {messages.statistics.clearFilters}
          </Button>
        ) : null}
      </>
    ) : undefined;

  return (
    <OperatorPageShell className="pb-8">
      <OperatorPageHeader
        title={messages.requestLogs.requestLogsTitle}
        description={messages.requestLogs.requestLogsDescription}
        actions={
          <Button
            type="button"
            variant="outline"
            disabled={exportingCsv}
            onClick={() => void exportCsv()}
            data-testid="request-logs-export-csv"
          >
            {exportingCsv ? (
              <Spinner aria-hidden="true" data-icon="inline-start" />
            ) : (
              <Download data-icon="inline-start" />
            )}
            {messages.requestLogs.exportCsv}
          </Button>
        }
      />

      <OperatorFreshnessBar
        data-testid="request-logs-freshness-bar"
        updatedAt={
          !awaitingWindow && lastLoadedAt ? (
            messages.freshness.updatedAt(
              format(lastLoadedAt, {
                hour: "2-digit",
                minute: "2-digit",
                second: "2-digit",
              }),
            )
          ) : (
            <OperatorMissingValue reason={messages.freshness.neverLoaded} />
          )
        }
        basis={windowBasis}
        badges={notice && <OperatorClippedBadge {...notice} />}
      />

      {isExactMode && (
        <RequestFocusBanner
          requestId={state.request_id}
          onExit={actions.clearRequest}
        />
      )}

      {observeReturn ? (
        <OperatorCallout
          intent="info"
          description={messages.requestLogs.investigationReturnDescription}
          action={
            <Link
              to="/observe"
              search={observeReturnToSearch(observeReturn) as never}
              className="inline-flex min-h-8 items-center rounded-md px-2 text-sm font-medium text-primary hover:bg-inset"
            >
              {messages.requestLogs.returnToRoutingHealth}
            </Link>
          }
        />
      ) : null}

      <RequestResponsiveFilters>
        <FiltersBar
          actions={actions}
          filterOptions={filterOptions}
          filterOptionsLoaded={filterOptionsLoaded}
          onRefresh={refresh}
          isRefreshing={loading}
        />
      </RequestResponsiveFilters>
      <ActiveFilterChips actions={actions} />
      <ChainRankingControls actions={actions} ranking={ranking} pending={loading} />
      <RequestComparisonPanel items={items} />

      {detailError && (
        <OperatorCallout intent="danger" description={detailError} />
      )}

      {notice ? (
        <OperatorCallout
          intent="warning"
          title={messages.requestLogs.retentionCoverageTitle}
        >
          <p>{notice.reason}</p>
          <Link
            className="mt-2 inline-flex text-sm font-medium text-primary underline-offset-4 hover:underline"
            to="/system/settings?scope=instance&section=retention"
          >
            {messages.requestLogs.retentionCoverageLink}
          </Link>
        </OperatorCallout>
      ) : null}

      {showExactNotFound ? (
        <OperatorEmptyState
          className="rounded-lg border border-border bg-panel py-24"
          testId="request-log-not-found"
          icon={<SearchX className="h-6 w-6" />}
          title={messages.requestLogs.requestNotFound}
          description={messages.requestLogs.requestNotFoundDescription(
            state.request_id,
          )}
          action={
            <Button variant="outline" onClick={actions.clearRequest}>
              {messages.requestLogs.returnToRequestList}
            </Button>
          }
        />
      ) : (
        <>
          <RequestLogsViewToolbar
            view={state.view}
            onViewChange={actions.setView}
            summary={
              // 同一个数在多处渲染必然分歧，两个视图的总数口径又不同：这里只说
              // 口径，计数留给表卡头和分页行各一处。
              state.view === "ingress_chains"
                ? messages.requestLogs.viewBasisIngressChains
                : messages.requestLogs.viewBasisAttempts
            }
          >
            <ColumnToggleMenu
              columns={columnToggleOptions}
              visibleColumns={
                isChainView
                  ? chainColumnPreferences.visibleKeys
                  : columnPreferences.visibleKeys
              }
              onToggleColumn={
                isChainView ? handleToggleChainColumn : handleToggleColumn
              }
              onResetColumns={
                isChainView ? handleResetChainColumns : handleResetColumns
              }
            />
          </RequestLogsViewToolbar>
          {stale && lastLoadedAt ? (
            <OperatorStalenessBadge
              className="self-start"
              data-testid="request-logs-stale-badge"
              label={messages.honesty.lastSuccessful(format(lastLoadedAt))}
              reason={error ?? undefined}
            />
          ) : null}
          {listReadFailed ? (
            <OperatorErrorState
              testId="request-logs-load-error"
              title={messages.requestLogs.loadFailed}
              description={messages.honesty.readFailedDescription}
              action={
                <OperatorRetryButton onClick={refresh}>
                  {messages.common.retry}
                </OperatorRetryButton>
              }
            />
          ) : isExactMode ? (
            // 带 request_id 的深链把列表读取整个禁用了。空表格会替这次从未
            // 发出的读取断言「窗口内没有请求」，而同屏抽屉正显示着这一条。
            <OperatorEmptyState
              className="rounded-lg border border-border bg-panel py-16"
              testId="request-logs-exact-mode-notice"
              icon={<ListFilter className="h-6 w-6" />}
              title={messages.requestLogs.exactModeListNotLoaded}
              description={messages.requestLogs.exactModeListNotLoadedDescription(
                state.request_id,
              )}
              action={
                <Button variant="outline" onClick={actions.clearRequest}>
                  {messages.requestLogs.exactModeShowFullList}
                </Button>
              }
            />
          ) : state.view === "ingress_chains" ? (
            <RequestMobileSummary chains={chains} onSelect={handleSelectRequest} loading={replacingRows}
              hasPrevious={previousChainCursor !== null} hasNext={hasMoreChains}
              onPrevious={() => actions.setChainCursor(previousChainCursor ?? "")}
              onNext={() => { if (nextChainCursor) actions.setChainCursor(nextChainCursor); }}>
            <IngressChainsTable
              chains={chains}
              total={total}
              hasPreviousChains={previousChainCursor !== null}
              hasMoreChains={hasMoreChains}
              chainPageStart={chainPageStart}
              chainPageCounts={chainPageCounts}
              replacing={replacingRows}
              chainRowReads={chainRowReads}
              onLoadPreviousChains={() =>
                actions.setChainCursor(previousChainCursor ?? "")
              }
              onLoadNextChains={() => {
                if (nextChainCursor) actions.setChainCursor(nextChainCursor);
              }}
              onLoadMoreRows={loadMoreChainRows}
              onSelectRow={handleSelectRequest}
              loading={loading}
              coverageIncomplete={notice !== null}
              emptyAction={emptyStateAction}
              visibleColumns={chainColumnPreferences.visibleKeys}
              pageSize={state.chain_limit}
              onPageSizeChange={actions.setChainLimit}
              sortBy={state.sort_by}
              sortOrder={state.sort_order}
              onSortOrderChange={(order) =>
                actions.setSort("created_at", order)
              }
            />
            </RequestMobileSummary>
          ) : (
            <RequestLogsTable
              items={items}
              total={total}
              totalIsExact={totalIsExact}
              hasMoreRows={hasMoreRows}
              loading={loading}
              replacing={replacingRows}
              limit={state.limit}
              offset={state.offset}
              activeRequestId={listVisibleRequestId ?? null}
              onSelectRequest={handleSelectRequest}
              onSetLimit={actions.setLimit}
              coverageIncomplete={notice !== null}
              emptyAction={emptyStateAction}
              visibleColumns={columnPreferences.visibleKeys}
              sortBy={state.sort_by}
              sortOrder={state.sort_order}
              onSortChange={(key) => {
                const nextOrder =
                  state.sort_by === key && state.sort_order === "desc"
                    ? "asc"
                    : "desc";
                actions.setSort(key, nextOrder);
              }}
              onNextPage={() => {
                if (
                  state.view === "ingress_chains" &&
                  hasMoreChains &&
                  nextChainCursor
                ) {
                  actions.setChainCursor(nextChainCursor);
                } else if (hasMoreRows) {
                  actions.goToNextPage(total);
                }
              }}
              onPreviousPage={() => {
                if (state.view === "ingress_chains") {
                  actions.setChainCursor("");
                } else {
                  actions.goToPreviousPage();
                }
              }}
              formatTimestamp={format}
            />
          )}
        </>
      )}

      <RequestLogDetailSheet
        request={selectedRequest}
        open={sheetOpen}
        onClose={handleCloseRequest}
        formatTimestamp={format}
        canPrevious={selectedAttemptIndex > 0}
        canNext={
          selectedAttemptIndex >= 0 && selectedAttemptIndex < items.length - 1
        }
        onPrevious={() => {
          if (selectedAttemptIndex > 0)
            handleSelectRequest(items[selectedAttemptIndex - 1].request_log_id);
        }}
        onNext={() => {
          if (
            selectedAttemptIndex >= 0 &&
            selectedAttemptIndex < items.length - 1
          )
            handleSelectRequest(items[selectedAttemptIndex + 1].request_log_id);
        }}
      />
    </OperatorPageShell>
  );
}

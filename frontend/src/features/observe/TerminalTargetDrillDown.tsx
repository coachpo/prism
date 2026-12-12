import { useId } from "react";
import { useTerminalTargetDetails, type TerminalTargetScope } from "./useTerminalTargetDetails";
import { stampRepeatsPage, useObservePageGeneratedAt } from "./observeStampReference";
import { useTimezone } from "@/hooks/useTimezone";
import { coverageNotice } from "@/shared/coverageNotice";
import { OperationalTablePagination } from "@/shared/table/paginationControls";
import { OperationalTableSkeletonRows } from "@/shared/table/operationalTable";
import { Link } from "@tanstack/react-router";
import { ChevronDown, ChevronRight, RefreshCw } from "lucide-react";
import { useLocale } from "@/i18n/useLocale";
import { requestServiceLabel } from "@/pages/request-logs/requestFailurePresentation";
import { Button } from "@/components/ui/button";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import type { TerminalTargetStatistic, TerminalTargetStatisticsResponse } from "@/lib/api/observability";
import type { ObservePreset } from "@/features/observe/observeSearch";
import {
  OperatorClippedBadge,
  OperatorMissingValue,
  OperatorValueBadge,
  OperatorStalenessBadge,
} from "@/shared/design-system";

/**
 * Bounded Terminal Target drill-down (OB-28..33): expanding an Endpoint row
 * lazily loads the Terminal Target detail; unexpanded rows never run
 * high-cardinality queries. A 503 here degrades only this expansion area with
 * a retry action — the rest of the dashboard stays intact. Results are Top-N +
 * pagination; the same definitions as the model/endpoint tables apply.
 *
 * The window follows the page preset rather than a hard-coded 24h, and the
 * card header says which window that is. The caller keys this component on the
 * preset so a window change drops rows loaded under the previous basis instead
 * of leaving them on screen under a new label.
 *
 * Several endpoints stay open at once: comparing two exits is the reason this
 * view exists, and a single-open accordion made that comparison impossible.
 * A collapsed row keeps the summary of what it already loaded.
 */
export function TerminalTargetDrillDown({
  preset,
  scope,
  onScopeChange,
}: {
  preset: ObservePreset;
  /** 口径由 URL 承载：刷新与分享出去的链接要落在同一张表上。 */
  scope: TerminalTargetScope;
  onScopeChange: (scope: TerminalTargetScope) => void;
}) {
  const { messages } = useLocale();
  const scopeLabelId = useId();
  const { endpoints, endpointsFailed, retryEndpoints, expanded, details, load, toggleEndpoint } = useTerminalTargetDetails(preset, scope);
  const { format } = useTimezone();
  const pageGeneratedAt = useObservePageGeneratedAt();
  const changeScope = (nextScope: TerminalTargetScope) => { if (nextScope !== scope) onScopeChange(nextScope); };

  return (
    <section
      className="flex flex-col gap-1.5"
      data-testid="terminal-target-drill-down"
    >
      {/* 口径开关与它重新定基的表并置，并带可见标签：这两枚 pill 与上方
          「趋势 / 错误 / 活动 / 终端目标」视觉同构、语义不同，靠 aria-label
          区分对看得见的人不成立。 */}
      <div className="flex min-w-0 flex-wrap items-center gap-2">
        <span
          id={scopeLabelId}
          className="shrink-0 text-xs text-muted-foreground"
        >
          {messages.observe.terminalTargetScopeLabel}
        </span>
        <ToggleGroup
          type="single"
          variant="outline"
          size="sm"
          spacing={0}
          value={scope}
          aria-labelledby={scopeLabelId}
          onValueChange={(value) => {
            if (value) changeScope(value as TerminalTargetScope);
          }}
        >
          <ToggleGroupItem value="final_execution">
            {messages.observe.analysisScopeName("final_execution")}
          </ToggleGroupItem>
          <ToggleGroupItem value="route_attempt">
            {messages.observe.analysisScopeName("route_attempt")}
          </ToggleGroupItem>
        </ToggleGroup>
      </div>
      <p className="text-xs text-muted-foreground">
        {messages.observe.terminalTargetScopeBasis(scope)}
      </p>
      <div className="flex flex-col gap-1.5">
        {endpointsFailed ? (
          <div className="flex items-center gap-2">
            <p className="text-xs text-destructive">
              {messages.observe.ttDrillDownEndpointsFailed}
            </p>
            <Button
              variant="outline"
              size="sm"
              onClick={retryEndpoints}
            >
              <RefreshCw className="mr-1 h-3 w-3" />
              {messages.observe.retry}
            </Button>
          </div>
        ) : endpoints === null ? (
          <p role="status" className="text-xs text-muted-foreground">
            {messages.observe.ttDrillDownEndpointsLoading}
          </p>
        ) : endpoints.length === 0 ? (
          <p className="text-xs text-muted-foreground">
            {messages.observe.ttDrillDownNoEndpoints}
          </p>
        ) : null}
        {endpoints?.map((endpoint) => {
          const isOpen = expanded.has(endpoint.id);
          const detail = details.get(endpoint.id);
          const response = detail?.response;
          const changingPage = response && detail?.requestedOffset !== response.offset;
          const endpointLabel = endpoint.name ?? endpoint.base_url;
          // 展开的面板要声明自己是被这个触发器控制的区域，并借端点名做名字：
          // 否则读屏用户知道「已展开」，却没法从触发器跳到被展开的内容。
          const panelId = `tt-panel-${endpoint.id}`;
          const panelLabelId = `tt-panel-label-${endpoint.id}`;
          // 与页头同一次读取的时间不再重复；过期或另读的结果仍标出自己的时间。
          const stampShown =
            detail?.response != null &&
            (detail.phase === "error" ||
              !stampRepeatsPage(detail.response.generated_at, pageGeneratedAt));
          return (
            <div key={endpoint.id} className="rounded-lg border border-border">
              <button
                type="button"
                className="flex w-full items-center gap-2 px-3 py-2 text-left text-sm hover:bg-inset"
                onClick={() => toggleEndpoint(endpoint.id)}
                aria-expanded={isOpen}
                aria-controls={isOpen ? panelId : undefined}
                data-testid={`tt-endpoint-${endpoint.id}`}
              >
                {isOpen ? (
                  <ChevronDown className="size-4 shrink-0" />
                ) : (
                  <ChevronRight className="size-4 shrink-0" />
                )}
                <span id={panelLabelId} className="min-w-0 flex-1 truncate">
                  {endpointLabel}
                </span>
                {detail?.response ? (
                  <span className="flex flex-col items-end gap-1">
                    <EndpointSummary response={detail.response} scope={scope} />
                    {stampShown ? <span className="text-xs text-muted-foreground">{messages.observe.fragmentSampled}：<span className="font-mono tabular-nums">{format(detail.response.generated_at)}</span></span> : null}
                    {detail.phase === "error" && <OperatorStalenessBadge label={messages.observe.staleDataNote} reason={detail.error ?? undefined} />}
                  </span>
                ) : null}
                <span className="font-mono text-xs text-muted-foreground">
                  {endpoint.base_url}
                </span>
              </button>
              {isOpen ? (
                <div
                  id={panelId}
                  role="region"
                  aria-labelledby={panelLabelId}
                  className="border-t border-border px-3 py-2"
                >
                  {detail?.response && (stampShown || detail.response.coverage.complete === false) && <p className="text-xs text-muted-foreground">{messages.observe.fragmentSampled}：{format(detail.response.generated_at)}；{format(detail.response.coverage.effective_from_time)} — {format(detail.response.coverage.effective_to_time)}</p>}
                  {detail?.phase === "error" && (
                    <div
                      className="flex items-center gap-2"
                      data-testid="tt-drilldown-error"
                    >
                      {response && !changingPage ? (
                        <OperatorStalenessBadge label={messages.observe.staleDataNote} reason={detail.error ?? undefined} />
                      ) : (
                        <p role="alert" className="text-xs text-failing">
                          {response
                            ? messages.operationalTable.pageLoadFailed(Math.floor(detail.requestedOffset / response.limit) + 1)
                            : detail.error}
                        </p>
                      )}
                      <Button
                        variant="outline"
                        size="sm"
                        className="h-7 text-xs"
                        onClick={() => load(endpoint.id)}
                      >
                        <RefreshCw className="size-3" />
                        {messages.observe.retry}
                      </Button>
                      {response && changingPage && detail.requestedOffset > 0 && (
                        <Button variant="ghost" size="sm" onClick={() => load(endpoint.id, { offset: 0, limit: response.limit })}>
                          {messages.observe.ttFirstPage}
                        </Button>
                      )}
                    </div>
                  )}
                  {!detail || (detail.phase === "loading" && !response) ? (
                    <p role="status" className="text-xs text-muted-foreground" aria-busy="true">
                      {messages.observe.ttDrillDownLoading}
                    </p>
                  ) : response && !(detail.phase === "error" && changingPage) ? (
                    <TerminalTargetTable
                      endpointLabel={endpointLabel}
                      response={response}
                      scope={scope}
                      pendingOffset={detail.phase === "loading" ? detail.requestedOffset : null}
                      onPage={(offset) => load(endpoint.id, { offset, limit: response.limit })}
                    />
                  ) : null}
                </div>
              ) : null}
            </div>
          );
        })}
      </div>
    </section>
  );
}

/**
 * The collapsed row's state summary. Only rows that have actually been read
 * carry one: claiming `0 个终端目标` for a row nobody opened would report a
 * fact about the deployment that no read established.
 */
function EndpointSummary({
  response,
  scope,
}: {
  response: TerminalTargetStatisticsResponse;
  scope: TerminalTargetScope;
}) {
  const { formatNumber, messages } = useLocale();
  const copy = messages.observe;
  // 端点汇总由后端按全部终端目标给出；这里只有一页，不能把它加总成端点的数字。
  const { samples } = response.summary;

  return (
    <span className="flex shrink-0 items-center gap-1.5 text-xs font-normal text-muted-foreground">
      <span className="tabular-nums">
        {copy.ttEndpointSummary(
          formatNumber(response.total),
          scope === "final_execution"
            ? copy.finalRequestsShort
            : copy.attemptsShort,
          formatNumber(samples.observation_count),
        )}
      </span>
      {response.offset === 0 && response.total > response.items.length ? (
        <OperatorClippedBadge
          label={copy.seriesTruncatedLabel}
          reason={copy.ttDrillDownMore(response.items.length, response.total)}
        />
      ) : null}
    </span>
  );
}

function TerminalTargetTable({
  endpointLabel,
  response,
  scope,
  pendingOffset,
  onPage,
}: {
  endpointLabel: string;
  response: TerminalTargetStatisticsResponse;
  scope: TerminalTargetScope;
  pendingOffset: number | null;
  onPage: (offset: number) => void;
}) {
  const { messages, formatNumber } = useLocale();
  const copy = messages.observe;
  const pager = messages.operationalTable;
  const { offset, limit, total, items } = response;
  const loadingLabel = pendingOffset === null ? undefined : pager.loadingPage(Math.floor(pendingOffset / limit) + 1);
  const notice = coverageNotice(response.coverage, messages.honesty);
  if (items.length === 0 && offset > 0) {
    return (
      <div className="flex items-center gap-2 text-xs">
        {notice && <OperatorClippedBadge {...notice} />}
        <span role="status">{loadingLabel ?? copy.ttPageUnavailable}</span>
        <Button size="sm" variant="outline" disabled={pendingOffset !== null} onClick={() => onPage(0)}>
          {copy.ttFirstPage}
        </Button>
      </div>
    );
  }
  if (items.length === 0) {
    // 一行文案就够：一句「没有统计」不值得 238px 的居中空态，
    // 它会让空端点和有 1885 次请求的端点占一样的视觉权重。
    return (
      <p className="text-xs text-muted-foreground" data-testid="tt-empty">
        {notice ? notice.reason : copy.ttDrillDownEmpty}
      </p>
    );
  }
  return (
    <div className="flex flex-col gap-1" data-testid="tt-table">
      {notice && <OperatorClippedBadge className="self-start" {...notice} />}
      {/* sticky 表头只对最近的滚动祖先生效：横竖两轴都交给表格自己的容器。 */}
      <Table
        aria-label={copy.ttTableLabelFor(endpointLabel)}
        scrollAreaClassName="max-h-[60vh]"
      >
        <TableHeader>
          <TableRow>
            <TableHead>{messages.routingHealth.targetColumn}</TableHead>
            <TableHead className="text-right">
              {scope === "final_execution"
                ? copy.finalRequestsShort
                : copy.attemptsShort}
            </TableHead>
            <TableHead className="text-right">
              {copy.httpSuccessShort}
            </TableHead>
            <TableHead className="text-right">
              {copy.httpFailedShort}
            </TableHead>
            <TableHead className="text-right">
              {copy.finalFailedColumn}
            </TableHead>
            <TableHead className="text-right">
              {copy.clientDisconnected}
            </TableHead>
            <TableHead className="text-right">
              {copy.latencyP95Column}
            </TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {pendingOffset !== null && pendingOffset !== offset ? (
            <OperationalTableSkeletonRows columns={7} label={loadingLabel} />
          ) : items.map((item) => (
            <TerminalTargetRow key={item.connection_id} item={item} />
          ))}
        </TableBody>
      </Table>
      {total > items.length ? (
        <OperationalTablePagination
          pending={pendingOffset !== null}
          loadingLabel={loadingLabel}
          currentPageIndex={Math.floor(offset / limit)}
          startIndex={offset}
          endIndex={offset + items.length}
          totalRows={total}
          formatNumber={formatNumber}
          hasPreviousPage={offset > 0}
          hasNextPage={offset + items.length < total}
          onPreviousPage={() => onPage(Math.max(0, offset - limit))}
          onNextPage={() => onPage(offset + limit)}
          previousLabel={pager.previousPage}
          nextLabel={pager.nextPage}
          resultsLabel={pager.resultsRange}
          totalLabel={pager.totalRows}
          zeroLabel={pager.zeroResults}
        />
      ) : null}
    </div>
  );
}

function TerminalTargetRow({ item }: { item: TerminalTargetStatistic }) {
  const { formatNumber, messages } = useLocale();
  const copy = messages.observe;
  return (
    <TableRow data-testid={`tt-row-${item.connection_id}`}>
      <TableCell>
        <div className="flex min-w-0 flex-wrap items-center gap-1.5">
          <span className="min-w-0 truncate font-medium">
            {requestServiceLabel(item.connection_label, copy.unnamedModelService)}
          </span>
          {item.ban_event_count > 0 ? (
            <OperatorValueBadge
              label={copy.banEvents(item.ban_event_count)}
              intent="degraded"
              className="text-[10px]"
            />
          ) : null}
          {item.admission_rejection_count > 0 ? (
            <OperatorValueBadge
              label={copy.admissionRejections(item.admission_rejection_count)}
              intent="degraded"
              className="text-[10px]"
            />
          ) : null}
          {/* 展开的面板里此前一个焦点停靠点都没有，下钻链在这里断掉：
              每一行给一个到该目标路由健康的链接，键盘也能继续往下走。 */}
          <Link
            to="/observe/routing-health"
            search={{
              event_terminal_target_id: String(item.connection_id),
              runtime_terminal_target_id: String(item.connection_id),
            }}
            className="inline-flex min-h-7 shrink-0 items-center rounded-md px-1.5 text-xs font-medium text-primary underline-offset-4 hover:underline"
          >
            {copy.ttOpenRoutingHealth}
          </Link>
        </div>
      </TableCell>
      {/* 零值渲染 0：整块消失的徽章把 genuinely zero 画成了 absent。 */}
      <TableCell className="text-right font-mono tabular-nums">
        {formatNumber(item.request_count)}
      </TableCell>
      <TableCell className="text-right font-mono tabular-nums">
        {formatNumber(item.http_success_count)}
      </TableCell>
      <TableCell className="text-right font-mono tabular-nums">
        {formatNumber(item.http_failed_count)}
      </TableCell>
      <TableCell className="text-right font-mono tabular-nums">
        {formatNumber(item.final_failed_count)}
      </TableCell>
      <TableCell className="text-right font-mono tabular-nums">
        {formatNumber(item.client_disconnected_count)}
      </TableCell>
      <TableCell className="text-right font-mono tabular-nums">
        <span className="inline-flex items-center justify-end gap-1">
          {item.p95_latency_ms !== null && item.p95_latency_ms !== undefined ? (
            `${formatNumber(item.p95_latency_ms)} ms`
          ) : (
            <OperatorMissingValue
              reason={
                item.samples.latency_sample_count === 0
                  ? copy.ttNoLatencySample
                  : copy.readMissingField
              }
            />
          )}
          {item.samples.latency_missing_count > 0 ? (
            <OperatorClippedBadge
              label={copy.partialSamples}
              reason={copy.terminalTargetLatencyPartial(
                item.samples.latency_sample_count,
                item.samples.latency_missing_count,
              )}
            />
          ) : null}
        </span>
      </TableCell>
    </TableRow>
  );
}

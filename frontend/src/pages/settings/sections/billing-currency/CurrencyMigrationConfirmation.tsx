import { useState } from "react";
import { ChevronRight } from "lucide-react";
import { AlertDialogCancel, AlertDialogFooter } from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { useReportingCurrencyContext } from "@/context/ReportingCurrencyContext";
import { RateCell } from "@/features/pricing/PricingTemplateRatePanel";
import { useLocale } from "@/i18n/useLocale";
import { ApiError } from "@/lib/api";
import type { CurrencyMigrationPreview, CurrencyMigrationPreviewItem } from "@/lib/types";
import { OperatorCallout, OperatorTableShell } from "@/shared/design-system";
import { LoadMoreControl } from "@/shared/table/paginationControls";
import { commitCurrencyMigration, loadCurrencyMigrationPreviewPage } from "../../costing/currencyMigrationProtocol";
import { migrationPriceFields, priceRoleLabel } from "./currencyMigrationCards";

function TemplateImpact({
  template,
  preview,
}: {
  template: CurrencyMigrationPreviewItem;
  preview: CurrencyMigrationPreview;
}) {
  const { messages, formatNumber } = useLocale();
  const copy = messages.settingsCurrencyMigration;
  const [expanded, setExpanded] = useState(false);
  return (
    <>
      <TableRow>
        <TableCell className="whitespace-normal">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            className="h-auto max-w-full justify-start whitespace-normal text-left [overflow-wrap:anywhere]"
            aria-expanded={expanded}
            onClick={() => setExpanded(!expanded)}
          >
            <ChevronRight className={expanded ? "rotate-90" : undefined} aria-hidden="true" />
            {template.name}
          </Button>
        </TableCell>
        <TableCell className="text-right font-mono tabular-nums">{formatNumber(template.reference_count)}</TableCell>
      </TableRow>
      {expanded && (
        <TableRow>
          <TableCell colSpan={2}>
            <Table aria-label={template.name}>
              <TableHeader>
                <TableRow>
                  <TableHead>{messages.pricingTemplatesUi.rateUnitPerMillion}</TableHead>
                  <TableHead className="text-right">{copy.currentPrice(preview.current_currency_code ?? copy.pendingCurrency)}</TableHead>
                  <TableHead className="text-right">{copy.targetPrice(preview.target_currency_code)}</TableHead>
                </TableRow>
              </TableHeader>
              {template.new_cards.map((card) => {
                const current = template.current_cards.find((item) => item.card_role === card.card_role);
                return (
                  <TableBody key={card.card_role}>
                    <TableRow>
                      <TableHead scope="rowgroup" colSpan={3}>{priceRoleLabel(card.card_role, copy)}</TableHead>
                    </TableRow>
                    {migrationPriceFields(copy).map(([field, label]) => {
                      const specialty = field !== "input_price" && field !== "output_price";
                      return (
                        <TableRow key={field}>
                          <TableHead scope="row">{label}</TableHead>
                          <TableCell className="text-right"><RateCell value={current?.[field]} specialty={specialty} /></TableCell>
                          <TableCell className="text-right"><RateCell value={card[field]} specialty={specialty} /></TableCell>
                        </TableRow>
                      );
                    })}
                  </TableBody>
                );
              })}
            </Table>
          </TableCell>
        </TableRow>
      )}
    </>
  );
}

type ReviewState =
  | "ready" | "paging" | "pageFailed" | "stale"
  | "committing" | "commitFailed" | "refreshing" | "refreshFailed";

export function CurrencyMigrationConfirmation({
  preview,
  onBusyChange,
  onRepreview,
  onCommitted,
}: {
  preview: CurrencyMigrationPreview;
  onBusyChange: (busy: boolean) => void;
  onRepreview: () => void;
  onCommitted: () => Promise<void>;
}) {
  const { messages, formatNumber } = useLocale();
  const copy = messages.settingsCurrencyMigration;
  const { prime } = useReportingCurrencyContext();
  const [pages, setPages] = useState([preview.template_page]);
  const [state, setState] = useState<ReviewState>("ready");
  const templates = pages.flatMap((page) => page.items);
  const cursor = pages[pages.length - 1].next_cursor;
  const stale = state === "stale";
  const busy = state === "paging" || state === "committing";

  async function loadMore() {
    if (!cursor || busy) return;
    setState("paging");
    try {
      const page = await loadCurrencyMigrationPreviewPage(preview, cursor);
      if (page) setPages([...pages, page]);
      setState(page ? "ready" : "stale");
    } catch (cause) {
      setState(cause instanceof ApiError && cause.status === 409 ? "stale" : "pageFailed");
    }
  }

  async function refreshSettings() {
    onBusyChange(true);
    setState("refreshing");
    try {
      await onCommitted();
    } catch {
      setState("refreshFailed");
    } finally {
      onBusyChange(false);
    }
  }

  async function commit() {
    if (busy || stale || !preview.committable || preview.next_epoch === null) return;
    onBusyChange(true);
    setState("committing");
    try {
      await commitCurrencyMigration(preview);
    } catch (cause) {
      setState(cause instanceof ApiError && cause.status === 409 ? "stale" : "commitFailed");
      onBusyChange(false);
      return;
    }
    // The successful commit binds this sealed code and symbol. A failed
    // refresh must not leave the previous currency trusted on other pages.
    prime({ code: preview.target_currency_code, symbol: preview.target_currency_symbol });
    await refreshSettings();
  }

  if (state === "refreshing" || state === "refreshFailed") {
    const refreshing = state === "refreshing";
    return (
      <>
        <OperatorCallout
          intent={refreshing ? "success" : "danger"}
          description={refreshing ? copy.commitSucceeded(preview.target_currency_code) : copy.commitRefreshFailed(preview.target_currency_code)}
        />
        <AlertDialogFooter>
          <AlertDialogCancel disabled={refreshing}>{messages.common.close}</AlertDialogCancel>
          <Button type="button" disabled={refreshing} onClick={refreshSettings}>
            {refreshing && <Spinner aria-hidden="true" />}
            {refreshing ? copy.refreshing : copy.retryRefresh}
          </Button>
        </AlertDialogFooter>
      </>
    );
  }

  return (
    <>
      {stale ? (
        <OperatorCallout intent="danger" description={copy.previewStale} />
      ) : (
        <div className="flex min-w-0 flex-col gap-3">
          {state === "commitFailed" && <OperatorCallout intent="danger" description={copy.commitFailed} />}
          <OperatorCallout
            intent="info"
            description={copy.previewSummary(
              preview.current_currency_code ?? copy.pendingCurrency,
              preview.target_currency_code,
              formatNumber(preview.template_count),
            )}
          />
          {templates.length > 0 && (
            <OperatorTableShell>
              <Table className="table-fixed" scrollAreaClassName="max-h-[min(42dvh,22rem)]">
                <TableHeader>
                  <TableRow>
                    <TableHead>{copy.tableTemplate}</TableHead>
                    <TableHead className="w-24 text-right">{copy.tableReferences}</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {templates.map((template) => <TemplateImpact key={template.template_id} template={template} preview={preview} />)}
                </TableBody>
              </Table>
            </OperatorTableShell>
          )}
          {state !== "committing" && (
            <LoadMoreControl
              hasMore={Boolean(cursor)}
              pending={state === "paging"}
              error={state === "pageFailed" ? copy.pageFailed : null}
              labels={{
                loadMore: copy.loadMore(formatNumber(templates.length)),
                loading: messages.operationalTable.loadingMore,
                retry: messages.operationalTable.retryLoadMore,
              }}
              onLoadMore={loadMore}
            />
          )}
        </div>
      )}
      <AlertDialogFooter>
        <AlertDialogCancel disabled={state === "committing"}>{copy.cancel}</AlertDialogCancel>
        {stale ? (
          <Button type="button" onClick={onRepreview}>{copy.repreview}</Button>
        ) : (
          <Button
            type="button"
            variant="destructive"
            disabled={busy || !preview.committable || preview.next_epoch === null}
            onClick={commit}
          >
            {state === "committing" && <Spinner aria-hidden="true" />}
            {state === "committing" ? copy.committing : copy.commitButton}
          </Button>
        )}
      </AlertDialogFooter>
    </>
  );
}

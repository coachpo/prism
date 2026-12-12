import { Link } from "@tanstack/react-router";
import { ArrowRight } from "lucide-react";
import { useLocale } from "@/i18n/useLocale";
import type { UsageErrorsResponse } from "@/lib/api/observability";
import { cn } from "@/lib/utils";
import { buildRequestsSearch } from "./observeErrorRequestSearch";

/** Only the server can identify a remainder across the entire signed cohort. */
export function ObserveErrorRemainder({
  label,
  outcomeLabel,
  remainder,
  requestsContext,
}: {
  label: string;
  outcomeLabel?: string;
  remainder: UsageErrorsResponse["other"]["http_statuses"];
  requestsContext: UsageErrorsResponse["requests_context"] | null;
}) {
  const { messages, formatNumber } = useLocale();
  const { count, percentage, request_filters: filters } = remainder;
  if (count === 0) return null;

  const className = cn(
    "flex min-h-7 items-center justify-between gap-2 rounded-md px-2 py-1 text-sm",
    outcomeLabel && "ml-4 text-xs",
  );
  const value = (
    <span className="shrink-0 font-mono tabular-nums text-muted-foreground">
      {formatNumber(count)} · {percentage === null ? "—" : `${percentage.toFixed(1)}%`}
    </span>
  );
  if (!requestsContext?.query_context || !filters || Object.keys(filters).length === 0) {
    return <div className={className}><span>{label}</span>{value}</div>;
  }
  return (
    <Link
      className={cn(className, "text-primary underline-offset-4 hover:bg-inset hover:underline")}
      to="/observe/requests"
      search={buildRequestsSearch(filters, requestsContext)}
    >
      <span className="inline-flex items-center gap-1">
        {outcomeLabel && <span className="sr-only">{outcomeLabel}</span>}
        {label}
        <ArrowRight className="size-3.5" aria-hidden="true" />
        <span className="sr-only">{messages.requestLogs.viewRequestInLogs}</span>
      </span>
      {value}
    </Link>
  );
}

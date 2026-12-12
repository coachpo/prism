import type { Messages } from "@/i18n/messages";
import type { QueryCoverage } from "@/lib/types";

// A retention floor alone says nothing about why this particular window is incomplete.
export function coverageNotice(
  coverage: (Pick<QueryCoverage, "complete" | "gaps"> & Partial<Pick<QueryCoverage, "state">>) | null | undefined,
  copy: Messages["honesty"],
) {
  if (!coverage || (coverage.complete && coverage.state !== "legacy_unknown")) return null;

  const deleted = coverage.gaps.filter(gap => gap.reason === "retention_deleted").length;
  if (deleted === 0) {
    return { label: copy.coverageUnconfirmed, reason: copy.coverageUnconfirmedReason };
  }
  return deleted === coverage.gaps.length
    ? { label: copy.outsideRetention, reason: copy.outsideRetentionReason }
    : { label: copy.mixedCoverage, reason: copy.mixedCoverageReason };
}

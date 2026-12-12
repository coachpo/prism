import { api } from "@/lib/api";
import { clearSharedReferenceData } from "@/lib/referenceData";
import { normalizeCostingForm } from "./costingForm";
import type {
  CostingSettingsUpdate,
  CurrencyMigrationDraftChunkItem,
  CurrencyMigrationDraftHeader,
  CurrencyMigrationCommitRequest,
  CurrencyMigrationPreview,
  CurrencyMigrationPreviewPage,
} from "@/lib/types";
import {
  currencyMigrationCardsForRevision,
  currencyMigrationInventoryRowToDraftItem,
} from "../sections/billing-currency/currencyMigrationCards";

export type PreparedMigration = {
  rows: CurrencyMigrationDraftChunkItem[];
  names: Record<number, string>;
  settings: Pick<CostingSettingsUpdate, "expected_updated_at" | "reporting_currency_epoch">;
  inventoryId: string | null;
  inventoryHash: string | null;
  inventoryGeneration: number | null;
  operationKind: "currency_cutover" | "repair_same_currency";
};

async function loadAllPricingTemplatePages(): Promise<PreparedMigration["rows"]> {
  const rows: CurrencyMigrationDraftChunkItem[] = [];
  let cursor: string | undefined;
  const seen = new Set<string>();
  while (true) {
    const page = await api.pricingTemplates.listPage({ limit: 100, cursor });
    for (const item of page.items) {
      rows.push({
        template_id: Number(item.id),
        expected_version: item.current_revision.version,
        expected_updated_at: item.updated_at,
        template_kind: item.current_revision.template_kind,
        cards: currencyMigrationCardsForRevision(item.current_revision),
      });
    }
    if (!page.next_cursor) break;
    if (seen.has(page.next_cursor))
      throw new Error(
        "Pricing template page cursor repeated; reload Settings before retrying.",
      );
    seen.add(page.next_cursor);
    cursor = page.next_cursor;
  }
  return rows;
}

async function loadAllInventoryTemplatePages(inventoryId: string): Promise<{
  rows: CurrencyMigrationDraftChunkItem[];
  names: Record<number, string>;
}> {
  const rows: CurrencyMigrationDraftChunkItem[] = [];
  const names: Record<number, string> = {};
  let cursor: string | undefined;
  const seen = new Set<string>();
  while (true) {
    const page = await api.settings.costing.currencyMigrationInventoryTemplates(
      inventoryId,
      { limit: 100, cursor },
    );
    for (const item of page.items) {
      rows.push(currencyMigrationInventoryRowToDraftItem(item));
      names[item.template_id] = item.name;
    }
    if (!page.next_cursor) {
      break;
    }
    if (seen.has(page.next_cursor)) {
      throw new Error(
        "Pricing migration inventory cursor repeated; reload Settings before retrying.",
      );
    }
    seen.add(page.next_cursor);
    cursor = page.next_cursor;
  }
  return { rows, names };
}

// A re-preview starts a new review. Loading these witnesses at confirmation
// instead would apply a different operation than the one the operator saw.
export async function reloadMigrationSettings(): Promise<CostingSettingsUpdate> {
  const settings = await api.settings.costing.get();
  return { ...normalizeCostingForm(settings), expected_updated_at: settings.updated_at };
}

export async function prepareCurrencyMigration(
  currentCosting: CostingSettingsUpdate,
  targetCurrencyCode: string,
): Promise<PreparedMigration> {
  const inventory = currentCosting.pricing_migration_inventory;
  const currentCode = currentCosting.report_currency_code.trim().toUpperCase();
  const hasEpoch = Boolean(
    String(currentCosting.reporting_currency_epoch ?? "").trim(),
  );
  const useInventory = Boolean(
    inventory &&
      (!hasEpoch ||
        (inventory.template_issue_count > 0 &&
          targetCurrencyCode.trim().toUpperCase() === currentCode)),
  );
  let rows: CurrencyMigrationDraftChunkItem[];
  let names: Record<number, string> = {};
  let inventoryId: string | null = null;
  let inventoryHash: string | null = null;
  let inventoryGeneration: number | null = null;
  if (useInventory && inventory) {
    const loaded = await loadAllInventoryTemplatePages(inventory.inventory_id);
    rows = loaded.rows;
    names = loaded.names;
    inventoryId = inventory.inventory_id;
    inventoryHash = inventory.inventory_hash;
    inventoryGeneration = inventory.generation;
  } else {
    rows = await loadAllPricingTemplatePages();
  }
  const operationKind: PreparedMigration["operationKind"] =
    useInventory &&
    hasEpoch &&
    currentCode &&
    targetCurrencyCode.trim().toUpperCase() === currentCode
      ? "repair_same_currency"
      : "currency_cutover";
  return {
    rows,
    names,
    settings: {
      expected_updated_at: currentCosting.expected_updated_at,
      reporting_currency_epoch: currentCosting.reporting_currency_epoch,
    },
    inventoryId,
    inventoryHash,
    inventoryGeneration,
    operationKind,
  };
}

// The migration API requires UUIDv4, including on HTTP LAN origins where
// Web Crypto exposes getRandomValues but not randomUUID.
function newCurrencyMigrationId(): string {
  if (typeof crypto.randomUUID === "function") return crypto.randomUUID();
  const bytes = crypto.getRandomValues(new Uint8Array(16));
  bytes[6] = (bytes[6] & 0x0f) | 0x40;
  bytes[8] = (bytes[8] & 0x3f) | 0x80;
  const hex = Array.from(bytes, (byte) => byte.toString(16).padStart(2, "0")).join("");
  return [hex.slice(0, 8), hex.slice(8, 12), hex.slice(12, 16), hex.slice(16, 20), hex.slice(20)].join("-");
}

export interface UnusedFxArchive {
  commit: CurrencyMigrationCommitRequest;
  count: number;
}

// Archive only the reviewed inventory. A later settings read must not
// silently substitute new concurrency witnesses at confirmation time.
export async function previewUnusedFxArchive(costing: CostingSettingsUpdate): Promise<UnusedFxArchive> {
  const inventory = costing.pricing_migration_inventory;
  const epoch = Number(costing.reporting_currency_epoch);
  if (!inventory?.archive_only_available || !Number.isSafeInteger(epoch) || epoch < 1 || !costing.expected_updated_at) {
    throw new Error("Missing archive evidence");
  }
  const request = {
    operation_kind: "archive_unused_fx" as const,
    migration_operation_id: newCurrencyMigrationId(),
    draft_id: "",
    draft_hash: "",
    expected_inventory_id: inventory.inventory_id,
    expected_inventory_hash: inventory.inventory_hash,
    expected_inventory_generation: inventory.generation,
    expected_reporting_currency_epoch: epoch,
    expected_settings_updated_at: costing.expected_updated_at,
  };
  const preview = await api.settings.costing.currencyMigrationPreview(request);
  let page = preview.fx_evidence_page;
  if (!preview.committable || !page || !preview.preview_hash) throw new Error("Archive unavailable");

  const seen = new Set<string>();
  let count = 0;
  while (true) {
    if (page.inventory_id !== inventory.inventory_id || page.generation !== inventory.generation ||
        page.inventory_hash !== inventory.inventory_hash || page.total_count !== inventory.legacy_fx_row_count ||
        page.items.some((item) => item.attribution !== "unused" || item.dependency_count !== 0)) {
      throw new Error("FX evidence changed");
    }
    count += page.items.length;
    const cursor = page.next_cursor;
    if (!cursor) break;
    if (seen.has(cursor)) throw new Error("Repeated FX evidence cursor");
    seen.add(cursor);
    page = await api.settings.costing.currencyMigrationInventoryFXEvidence(inventory.inventory_id, { limit: 100, cursor });
  }
  if (count !== inventory.legacy_fx_row_count) throw new Error("Incomplete FX evidence");
  return { commit: { ...request, preview_hash: preview.preview_hash }, count };
}

export async function submitCurrencyMigrationPreview(
  migration: PreparedMigration,
  targetCurrencyCode: string,
  targetCurrencySymbol: string,
  previewFailedMessage: string,
): Promise<{
  draft: CurrencyMigrationDraftHeader;
  preview: CurrencyMigrationPreview;
}> {
  const expectedUpdatedAt = migration.settings.expected_updated_at?.trim();
  const expectedEpochText = String(
    migration.settings.reporting_currency_epoch ?? "",
  ).trim();
  const expectedEpoch = expectedEpochText ? Number(expectedEpochText) : null;
  if (
    !expectedUpdatedAt ||
    (expectedEpoch !== null &&
      (!Number.isSafeInteger(expectedEpoch) || expectedEpoch < 1))
  ) {
    throw new Error(previewFailedMessage);
  }
  const draftId = newCurrencyMigrationId();
  const migrationOperationId = newCurrencyMigrationId();
  const created = await api.settings.costing.currencyMigrationDraftCreate({
    draft_id: draftId,
    migration_operation_id: migrationOperationId,
    operation_kind: migration.operationKind,
    target_currency_code: targetCurrencyCode.trim().toUpperCase(),
    target_currency_symbol: targetCurrencySymbol.trim(),
    expected_inventory_id: migration.inventoryId,
    expected_inventory_hash: migration.inventoryHash,
    expected_inventory_generation: migration.inventoryGeneration,
    expected_reporting_currency_epoch: expectedEpoch,
    expected_settings_updated_at: expectedUpdatedAt,
  });
  for (
    let offset = 0, ordinal = 1;
    offset < migration.rows.length;
    offset += 100, ordinal += 1
  ) {
    await api.settings.costing.currencyMigrationDraftChunk(
      draftId,
      ordinal,
      migration.rows.slice(offset, offset + 100),
    );
  }
  const draft = await api.settings.costing.currencyMigrationDraftSeal(draftId);
  const preview = await api.settings.costing.currencyMigrationPreview({
    operation_kind: migration.operationKind,
    migration_operation_id: created.migration_operation_id,
    draft_id: draft.draft_id,
    draft_hash: draft.draft_hash ?? "",
  });
  return { draft, preview };
}

export async function loadCurrencyMigrationPreviewPage(
  preview: CurrencyMigrationPreview,
  cursor: string,
): Promise<CurrencyMigrationPreviewPage | null> {
  const result = await api.settings.costing.currencyMigrationPreviewItems(
    preview.draft_id,
    preview.preview_hash,
    { cursor },
  );
  return result.preview_hash === preview.preview_hash ? result.page : null;
}

export async function commitCurrencyMigration(
  preview: CurrencyMigrationPreview,
): Promise<void> {
  await api.settings.costing.currencyMigrationCommit({
    operation_kind: preview.operation_kind,
    migration_operation_id: preview.migration_operation_id,
    draft_id: preview.draft_id,
    draft_hash: preview.draft_hash,
    preview_hash: preview.preview_hash,
  });

  // Both cutover and same-currency repair publish template revisions. Model
  // targets embed their currency and version, while connection options do not.
  // Retire both snapshots even if the subsequent costing read fails.
  clearSharedReferenceData("pricingTemplates");
  clearSharedReferenceData("models");
}

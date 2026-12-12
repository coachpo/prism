import { useCallback, useState } from "react";
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { ApiError } from "@/lib/api";
import { isValidCurrencyCode } from "@/lib/costing";
import type {
  CostingSettingsUpdate,
  CurrencyMigrationCard,
  CurrencyMigrationPreview,
} from "@/lib/types";
import { useLocale } from "@/i18n/useLocale";
import { OperatorCallout } from "@/shared/design-system";
import { toast } from "sonner";
import { CurrencyMigrationConfirmation } from "./CurrencyMigrationConfirmation";
import {
  currencyMigrationCardSetHasMissingRequiredPrice,
  migrationPriceFields,
  priceRoleLabel,
} from "./currencyMigrationCards";
import {
  prepareCurrencyMigration,
  reloadMigrationSettings,
  submitCurrencyMigrationPreview,
  type PreparedMigration,
} from "../../costing/currencyMigrationProtocol";

interface CurrencyMigrationDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  currentCosting: CostingSettingsUpdate;
  onMigrated: () => Promise<void>;
}

const MIGRATION_FORM_ID = "currency-migration-form";

type RepairDraft = PreparedMigration & { repairIds: ReadonlySet<number> };

export function CurrencyMigrationDialog({
  open,
  onOpenChange,
  currentCosting,
  onMigrated,
}: CurrencyMigrationDialogProps) {
  const copy = useLocale().messages.settingsCurrencyMigration;
  const [code, setCode] = useState("");
  const [symbol, setSymbol] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [preview, setPreview] = useState<CurrencyMigrationPreview | null>(null);
  const [prepared, setPrepared] = useState<RepairDraft | null>(null);

  const codeError = code.trim()
    ? isValidCurrencyCode(code.trim())
      ? null
      : copy.invalidCode
    : null;

  const submitMigration = useCallback(
    async (migration: PreparedMigration) => {
      const result = await submitCurrencyMigrationPreview(
        migration,
        code,
        symbol,
        copy.previewFailed,
      );
      setPreview(result.preview);
    },
    [code, copy.previewFailed, symbol],
  );

  const handlePreview = useCallback(async (restart = false) => {
    if (loading || codeError || !code.trim() || !symbol.trim()) {
      return;
    }
    setError(null);
    setLoading(true);
    try {
      const source = restart || error !== null ? await reloadMigrationSettings() : currentCosting;
      const migration = await prepareCurrencyMigration(source, code);
      // Keep initially incomplete templates editable through the entire
      // review. Even the first digit of a decimal makes a price non-empty.
      const missing = migration.rows.filter(currencyMigrationCardSetHasMissingRequiredPrice);
      if (missing.length > 0) {
        setPrepared({ ...migration, repairIds: new Set(missing.map((row) => row.template_id)) });
        return;
      }
      await submitMigration(migration);
    } catch (cause) {
      setError(cause instanceof ApiError && cause.status === 409 ? copy.previewStale : copy.previewFailed);
    } finally {
      setLoading(false);
    }
  }, [
    code,
    codeError,
    copy.previewFailed,
    copy.previewStale,
    currentCosting,
    error,
    loading,
    submitMigration,
    symbol,
  ]);

  const handleRepairContinue = useCallback(async () => {
    if (!prepared) {
      return;
    }
    if (prepared.rows.some(currencyMigrationCardSetHasMissingRequiredPrice)) {
      setError(copy.repairMissingRequired);
      return;
    }
    setError(null);
    setLoading(true);
    try {
      await submitMigration(prepared);
    } catch (cause) {
      const stale = cause instanceof ApiError && cause.status === 409;
      if (stale) setPrepared(null);
      setError(stale ? copy.previewStale : copy.previewFailed);
    } finally {
      setLoading(false);
    }
  }, [
    copy.previewFailed,
    copy.previewStale,
    copy.repairMissingRequired,
    prepared,
    submitMigration,
  ]);

  const updatePreparedPrice = useCallback(
    (
      templateId: number,
      cardRole: CurrencyMigrationCard["card_role"],
      field: keyof Omit<CurrencyMigrationCard, "card_role">,
      value: string,
    ) => {
      setPrepared((current) =>
        current
          ? {
              ...current,
              rows: current.rows.map((row) =>
                row.template_id === templateId
                  ? {
                      ...row,
                      cards: row.cards.map((card) =>
                        card.card_role === cardRole
                          ? { ...card, [field]: value }
                          : card,
                      ),
                    }
                  : row,
              ),
            }
          : current,
      );
    },
    [],
  );

  const handleOpenChange = useCallback(
    (next: boolean) => {
      if (!next) {
        setError(null);
        setPreview(null);
        setPrepared(null);
        setCode("");
        setSymbol("");
      }
      onOpenChange(next);
    },
    [onOpenChange],
  );

  return (
    <AlertDialog open={open} onOpenChange={(next) => {
      if (!loading) handleOpenChange(next);
    }}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{copy.title}</AlertDialogTitle>
          <AlertDialogDescription>
            {copy.description}
          </AlertDialogDescription>
        </AlertDialogHeader>
        {error ? <OperatorCallout intent="danger" role="alert" description={error} /> : null}

        {preview ? (
          <CurrencyMigrationConfirmation
            preview={preview}
            onBusyChange={setLoading}
            onRepreview={() => {
              setPreview(null);
              setPrepared(null);
              void handlePreview(true);
            }}
            onCommitted={async () => {
              await onMigrated();
              toast.success(copy.commitSucceeded(preview.target_currency_code));
              handleOpenChange(false);
            }}
          />
        ) : !prepared ? (
          // 真表单：两个代码框里敲回车就走预检，两个必填项也标出来。
          <form
            id={MIGRATION_FORM_ID}
            className="flex flex-col gap-3"
            onSubmit={(event) => {
              event.preventDefault();
              void handlePreview();
            }}
          >
            <FieldGroup className="gap-3">
              <div className="flex flex-wrap items-end gap-3">
                <Field className="w-28">
                  <FieldLabel htmlFor="migration-currency-code" required>
                    {copy.code}
                  </FieldLabel>
                  <Input
                    id="migration-currency-code"
                    disabled={loading}
                    name="target_currency_code"
                    autoComplete="off"
                    maxLength={3}
                    required
                    aria-required="true"
                    value={code}
                    aria-invalid={codeError ? true : undefined}
                    onChange={(event) =>
                      setCode(event.target.value.toUpperCase())
                    }
                    placeholder={currentCosting.report_currency_code || "USD"}
                  />
                </Field>
                <Field className="w-24">
                  <FieldLabel htmlFor="migration-currency-symbol" required>
                    {copy.symbol}
                  </FieldLabel>
                  <Input
                    id="migration-currency-symbol"
                    disabled={loading}
                    name="target_currency_symbol"
                    autoComplete="off"
                    maxLength={5}
                    required
                    aria-required="true"
                    value={symbol}
                    onChange={(event) => setSymbol(event.target.value)}
                    placeholder="€"
                  />
                </Field>
              </div>
              {codeError ? (
                <p className="text-sm font-medium text-destructive">
                  {codeError}
                </p>
              ) : null}
            </FieldGroup>
            <OperatorCallout
              intent="warning"
              description={copy.warning(
                currentCosting.report_currency_code || "—",
                currentCosting.report_currency_symbol || "-",
              )}
            />
          </form>
        ) : (
          <div className="flex max-h-[min(60vh,34rem)] flex-col gap-3 overflow-y-auto">
            <OperatorCallout
              intent="warning"
              description={
                <>
                  <p>{copy.repairDescription}</p>
                  <p>{copy.repairDescriptionDetails}</p>
                </>
              }
            />
            {prepared.rows.filter((row) => prepared.repairIds.has(row.template_id)).map((row) => (
              <div
                key={row.template_id}
                className="rounded-md border border-border p-3"
              >
                <p className="mb-2 text-sm font-medium">
                  {prepared.names[row.template_id] ||
                    copy.unknownTemplate}
                </p>
                <div className="flex flex-col gap-3">
                  {row.cards.map((card) => (
                    <div
                      key={card.card_role}
                      className="grid grid-cols-1 gap-2 sm:grid-cols-2"
                    >
                      <p className="text-xs font-medium text-muted-foreground sm:col-span-2">
                        {priceRoleLabel(card.card_role, copy)}
                      </p>
                      {migrationPriceFields(copy).map(([field, label]) => (
                        <Field key={`${card.card_role}-${field}`}>
                          <FieldLabel
                            htmlFor={`repair-${row.template_id}-${card.card_role}-${field}`}
                          >
                            {label}
                          </FieldLabel>
                          <Input
                            id={`repair-${row.template_id}-${card.card_role}-${field}`}
                            disabled={loading}
                            inputMode="decimal"
                            value={card[field] ?? ""}
                            onChange={(event) =>
                              updatePreparedPrice(
                                row.template_id,
                                card.card_role,
                                field,
                                event.target.value,
                              )
                            }
                          />
                        </Field>
                      ))}
                    </div>
                  ))}
                </div>
              </div>
            ))}
          </div>
        )}

        {!preview && (
          <AlertDialogFooter>
            <AlertDialogCancel disabled={loading}>{copy.cancel}</AlertDialogCancel>
            {prepared ? (
              <Button type="button" onClick={handleRepairContinue} disabled={loading}>
                {loading ? copy.previewing : copy.repairContinue}
              </Button>
            ) : (
              <Button
                type="submit"
                form={MIGRATION_FORM_ID}
                disabled={loading || Boolean(codeError) || !code.trim() || !symbol.trim()}
              >
                {loading ? copy.previewing : copy.previewButton}
              </Button>
            )}
          </AlertDialogFooter>
        )}
      </AlertDialogContent>
    </AlertDialog>
  );
}

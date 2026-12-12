// Package modelexport is the HTTP-neutral domain for exporting Prism-managed
// model configuration into Pi 0.84.3 models.json or OpenCode 1.18.27 provider
// configuration. Each target owns an independent clock-free fact digest.
// Catalog metadata cannot override Prism identity, transport, credentials or pricing.
// Omit unrepresentable or conflicting prices with warnings, preserving explicit zero.
// Render Pi from frozen Pi bindings and OpenCode from persisted models.dev facts.
package modelexport

import "github.com/coachpo/prism/backend/internal/domain/pidev"

const PiTargetVersion = pidev.PiTargetVersion

// MergeWarningCodes combines, deduplicates, and sorts warning collections for
// stable source and render wire order.
func MergeWarningCodes(groups ...[]string) []string {
	merged := []string{}
	for _, group := range groups {
		merged = append(merged, group...)
	}
	return sortWarningCodes(merged)
}

// Stable warning codes carried on source and render responses.
const (
	WarningPriceNoTemplate                = "price_no_template"
	WarningPriceCurrencyNotUSD            = "price_currency_not_usd"
	WarningPriceUnitNotPerMillion         = "price_unit_not_per_1m"
	WarningPricingComponentMissing        = "pricing_component_missing"
	WarningPriceIncompleteComponents      = WarningPricingComponentMissing
	WarningPriceReasoningMismatch         = "price_reasoning_mismatch"
	WarningPriceTargetConflict            = "price_target_conflict"
	WarningPricePeakValleyUnrepresentable = "price_peak_valley_unrepresentable"
	WarningPriceTierUnrepresentable       = "price_tier_unrepresentable"
	WarningMetadataIncomplete             = "metadata_incomplete"
	WarningPiSourceFieldsDropped          = "pi_source_fields_dropped"
	WarningUnsupportedInputModality       = "unsupported_input_modality"
	WarningMixedBaseURLs                  = "mixed_base_urls"
)

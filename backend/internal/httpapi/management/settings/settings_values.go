package settings

// Fold missing strings to empty only for comparisons that define them as equal.
// Preserve SQL NULL and optional JSON absence in persistence and response paths.
// Keep missing historical currency absent when projecting archive evidence.
// Leave required-field validation and recovery codes to the owning workflow.
// A scalar conversion establishes neither an active epoch nor price readiness.

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func nullableNonEmptyString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func intPtr(value int) *int { return &value }

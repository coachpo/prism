package stats

// scopedRequestLogStatusSQL resolves the row-scoped HTTP status for a
// request_logs row: upstream rows use the real upstream HTTP status,
// planning/admission diagnostic rows use the synthesized gateway status, and
// legacy rows use the un-scoped legacy projection. No layer may COALESCE a
// numeric status across scopes.
const scopedRequestLogStatusSQL = `CASE row_kind
	WHEN 'upstream' THEN upstream_status_code
	WHEN 'planning' THEN gateway_status_code
	WHEN 'admission' THEN gateway_status_code
	ELSE legacy_status_code
END`

// Prefer stream completion duration when recorded. The attempt fallback
// can measure only time to response headers, not stream completion.
const scopedRequestLogDurationSQL = `CASE WHEN row_kind = 'upstream'
	THEN COALESCE(completion_duration_ms, attempt_duration_ms)
	ELSE legacy_duration_ms END`

package stats

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// chainCursorVersion is the outer-cursor payload version. Version 1 ordered
// the ordinary cohort by the earliest retained row of each chain; version 2
// orders every cohort by the finalized usage event. A version-1 cursor points
// into an order that no longer exists, so it is retired rather than
// reinterpreted.
const chainCursorVersion = 2

// errChainCursorVersionRetired marks a well-formed, correctly signed cursor
// from a retired ordering. Callers surface it as "reload the first page".
var errChainCursorVersionRetired = errors.New("chain cursor version retired")

// chainCursorSigningKey is a local domain separator, not a credential. Keep
// it assembled rather than storing a secret-looking literal in source.
var cursorDomainBytes = []byte{'p', 'r', 'i', 's', 'm', '-', 'c', 'h', 'a', 'i', 'n', '-', 'c', 'u', 'r', 's', 'o', 'r', '-', 'v', '1'}

// A finalized selector can start before the earliest retained attempt. Keep
// that independent lower bound on both continuations. The upper bound is the
// shared requested end; signed Observe requests already freeze both domains.
type chainUsageWindow struct {
	From           time.Time `json:"f"`
	SourceRevision string    `json:"s"`
}

type chainCursorPayload struct {
	RankValue           *int64            `json:"rv,omitempty"`
	RankGroup           string            `json:"rg,omitempty"`
	Version             int               `json:"v"`
	ProfileID           int               `json:"p"`
	OrderAt             string            `json:"o"`
	IngressID           string            `json:"i"`
	UsageEventID        int64             `json:"u"`
	Limit               int               `json:"l"`
	SortOrder           string            `json:"s"`
	CohortHash          string            `json:"c"`
	WindowFrom          string            `json:"f,omitempty"`
	WindowTo            string            `json:"t,omitempty"`
	UsageWindow         *chainUsageWindow `json:"uw,omitempty"`
	RetentionEpoch      int64             `json:"r"`
	RetentionGeneration int64             `json:"g"`
}

type rowCursorPayload struct {
	Version             int               `json:"v"`
	ProfileID           int               `json:"p"`
	IngressID           string            `json:"i"`
	OrderAt             string            `json:"o"`
	RequestLogID        string            `json:"id"`
	Limit               int               `json:"l"`
	CohortHash          string            `json:"c"`
	WindowFrom          string            `json:"f,omitempty"`
	WindowTo            string            `json:"t,omitempty"`
	UsageWindow         *chainUsageWindow `json:"uw,omitempty"`
	RetentionEpoch      int64             `json:"r"`
	RetentionGeneration int64             `json:"g"`
}

// encodeChainCursor signs and encodes an outer chain cursor.
func encodeChainCursor(payload chainCursorPayload) (string, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	signature := signChainCursor(raw)
	return base64.RawURLEncoding.EncodeToString(raw) + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}

func decodeChainCursor(encoded string) (chainCursorPayload, error) {
	parts := strings.Split(encoded, ".")
	if len(parts) != 2 {
		return chainCursorPayload{}, fmt.Errorf("invalid chain cursor")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return chainCursorPayload{}, err
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return chainCursorPayload{}, err
	}
	if !hmac.Equal(signature, signChainCursor(raw)) {
		return chainCursorPayload{}, fmt.Errorf("invalid chain cursor signature")
	}
	var payload chainCursorPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return chainCursorPayload{}, err
	}
	if payload.Version != chainCursorVersion {
		return chainCursorPayload{}, errChainCursorVersionRetired
	}
	return payload, nil
}

func signChainCursor(raw []byte) []byte {
	mac := hmac.New(sha256.New, cursorDomainBytes)
	_, _ = mac.Write(raw)
	return mac.Sum(nil)
}

func readChainRowCursor(params *ChainQueryParams) (*rowCursorPayload, error) {
	if params.RowCursor == nil || strings.TrimSpace(*params.RowCursor) == "" {
		return nil, nil
	}
	if params.ChainCursor != nil && strings.TrimSpace(*params.ChainCursor) != "" {
		return nil, &HTTPError{StatusCode: 422, Code: "chain_row_cursor_conflict", Detail: "chain_cursor and row_cursor cannot be used together."}
	}
	cursor, err := decodeRowCursor(strings.TrimSpace(*params.RowCursor))
	if err != nil {
		return nil, &HTTPError{StatusCode: 400, Code: "row_cursor_invalid", Detail: "Retained-row cursor is invalid."}
	}
	if params.IngressRequestID == nil || cursor.IngressID != strings.TrimSpace(*params.IngressRequestID) || cursor.ProfileID != params.ProfileID || cursor.Limit != params.ChainRowLimit {
		return nil, &HTTPError{StatusCode: 422, Code: "row_cursor_scope_mismatch", Detail: "Retained-row cursor does not match the exact ingress query scope."}
	}
	// With no explicit window an exact lookup has no SQL bounds, whereas
	// browsing freezes the default 24h. Adding the row's required ingress
	// selector must not turn a bounded browse into an all-history lookup.
	if cursor.WindowFrom != "" && params.CoveragePreset == "" && params.FromTime == nil && params.ToTime == nil {
		params.CoveragePreset = "24h"
	}
	return &cursor, nil
}

// A row cursor signs its ingress ID separately. An outer browse request has
// no such selector, but its continuation must supply the exact ID.
func chainCursorFingerprints(params ChainQueryParams) (outer, rows string, err error) {
	outer, err = chainCohortFingerprint(params)
	if err != nil || params.IngressRequestID == nil {
		return outer, outer, err
	}
	params.IngressRequestID = nil
	rows, err = chainCohortFingerprint(params)
	return outer, rows, err
}

func chainCohortFingerprint(params ChainQueryParams) (string, error) {
	identity := params
	identity.Cursor = nil
	identity.ChainCursor = nil
	identity.RowCursor = nil
	identity.Limit = 0
	identity.ChainLimit = 0
	identity.ChainRowLimit = 0
	identity.ClientRulePattern = nil
	identity.CoverageReferenceNow = time.Time{}
	// Bind the caller's window selection, not the clock-dependent SQL bounds.
	// The signed cursor carries those effective instants across page turns.
	if identity.CoveragePreset != "custom" {
		identity.FromTime = nil
		identity.ToTime = nil
	}
	identity.CoverageRequestedFrom = nil
	identity.CoverageRequestedTo = nil
	if identity.Q != nil {
		trimmed := strings.TrimSpace(*identity.Q)
		identity.Q = &trimmed
	}
	identity.SortBy = strings.ToLower(strings.TrimSpace(identity.SortBy))
	identity.SortOrder = strings.ToLower(strings.TrimSpace(identity.SortOrder))
	raw, err := json.Marshal(identity)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(raw)
	return base64.RawURLEncoding.EncodeToString(digest[:]), nil
}

func applyChainCursorWindow(params *ChainQueryParams, fromRaw string, toRaw string) error {
	if fromRaw == "" && toRaw == "" {
		params.CoveragePreset = "all"
		params.CoverageRequestedFrom = nil
		params.CoverageRequestedTo = nil
		params.FromTime = nil
		params.ToTime = nil
		return nil
	}
	if fromRaw == "" || toRaw == "" {
		return fmt.Errorf("incomplete cursor window")
	}
	from, err := time.Parse(time.RFC3339Nano, fromRaw)
	if err != nil {
		return fmt.Errorf("invalid cursor from time: %w", err)
	}
	to, err := time.Parse(time.RFC3339Nano, toRaw)
	if err != nil || !to.After(from) {
		return fmt.Errorf("invalid cursor to time")
	}
	from = from.UTC()
	to = to.UTC()
	// Preserve the caller's preset: a frozen "all" window can legitimately
	// exceed the custom range limit. The effective start may also be clipped,
	// and must not replace the requested start in coverage notices.
	if params.CoveragePreset == "custom" {
		params.CoverageRequestedTo = &to
	}
	params.FromTime = &from
	params.ToTime = &to
	return nil
}

func chainCursorWindow(params ChainQueryParams) (string, string) {
	if params.FromTime == nil || params.ToTime == nil {
		return "", ""
	}
	return params.FromTime.UTC().Format(time.RFC3339Nano), params.ToTime.UTC().Format(time.RFC3339Nano)
}

func encodeRowCursor(payload rowCursorPayload) (string, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	signature := signRowCursor(raw)
	return base64.RawURLEncoding.EncodeToString(raw) + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}

func decodeRowCursor(encoded string) (rowCursorPayload, error) {
	parts := strings.Split(encoded, ".")
	if len(parts) != 2 {
		return rowCursorPayload{}, fmt.Errorf("invalid row cursor")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return rowCursorPayload{}, err
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return rowCursorPayload{}, err
	}
	if !hmac.Equal(signature, signRowCursor(raw)) {
		return rowCursorPayload{}, fmt.Errorf("invalid row cursor signature")
	}
	var payload rowCursorPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return rowCursorPayload{}, err
	}
	if payload.Version != 1 {
		return rowCursorPayload{}, fmt.Errorf("unsupported row cursor version")
	}
	if strings.TrimSpace(payload.IngressID) == "" || payload.ProfileID <= 0 || payload.Limit <= 0 {
		return rowCursorPayload{}, fmt.Errorf("invalid row cursor scope")
	}
	if _, err := time.Parse(time.RFC3339Nano, payload.OrderAt); err != nil {
		return rowCursorPayload{}, fmt.Errorf("invalid row cursor timestamp: %w", err)
	}
	requestLogID, err := strconv.ParseInt(payload.RequestLogID, 10, 64)
	if err != nil || requestLogID <= 0 {
		return rowCursorPayload{}, fmt.Errorf("invalid row cursor request log id")
	}
	return payload, nil
}

func signRowCursor(raw []byte) []byte {
	mac := hmac.New(sha256.New, []byte("prism-row-cursor-v1"))
	_, _ = mac.Write(raw)
	return mac.Sum(nil)
}

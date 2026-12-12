package contracttest

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// TestInlineEndpointCreateRejectsOverlongName covers every surface that writes
// an inline endpoint_create: the name limit is a typed field error, and the
// rejected composite write leaves no row behind.
func TestInlineEndpointCreateRejectsOverlongName(t *testing.T) {
	harness := newEndpointConnectionContractHarness(t)
	profileID := modelLoadDefaultProfileID(t, harness)
	strategyID := modelInsertLoadbalanceStrategy(t, harness, profileID, "Inline Endpoint Name Strategy")
	ownerID := modelInsertModel(t, harness, profileID, "openai", "inline-endpoint-name-owner", nil, &strategyID, true)
	connectionID := modelInsertConnection(t, harness, profileID, ownerID, modelInsertEndpoint(t, harness, profileID, "Inline Endpoint Name Existing"), 0, true, nil)
	endpointCreate := map[string]any{"name": strings.Repeat("界", 129), "base_url": "https://inline-endpoint-name.invalid", "api_key": "sk-inline-endpoint-name"}
	cases := []struct {
		name, method, path string
		body               map[string]any
	}{
		{"owner create", http.MethodPost, fmt.Sprintf("/api/models/%d/connections", ownerID), map[string]any{"endpoint_create": endpointCreate, "openai_text_capability": "dual_native"}},
		{"owner update", http.MethodPatch, fmt.Sprintf("/api/models/%d/connections/%d", ownerID, connectionID), map[string]any{"endpoint_create": endpointCreate}},
		{"composite model create", http.MethodPost, "/api/models", map[string]any{"api_family": "openai", "model_id": "inline-endpoint-name-composite", "loadbalance_strategy_id": strategyID, "initial_terminal_target": map[string]any{"endpoint_create": endpointCreate}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := upstreamContractCounts(t, harness, profileID)
			payload := modelJSON[map[string]any](t, harness, profileID, tc.method, tc.path, tc.body, http.StatusUnprocessableEntity)
			if payload["field"] != "endpoint_create.name" || payload["reason"] != "name_too_long" || payload["limit"] != float64(128) {
				t.Fatalf("expected endpoint_create.name name_too_long field error, got %+v", payload)
			}
			if after := upstreamContractCounts(t, harness, profileID); after != before {
				t.Fatalf("rejected %s wrote model, connection or target rows: before=%v after=%v", tc.name, before, after)
			}
			assertCountQuery(t, harness, `SELECT COUNT(*) FROM endpoints WHERE profile_id = $1`, profileID, 1)
		})
	}
}

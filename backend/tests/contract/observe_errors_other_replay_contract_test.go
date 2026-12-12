package contracttest

import (
	"context"
	"encoding/csv"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	managementstats "github.com/coachpo/prism/backend/internal/httpapi/management/stats"
	"github.com/coachpo/prism/backend/internal/platform/config"
)

func TestObserveFinalizedErrorsOtherRemaindersReplayExactly(t *testing.T) {
	harness := newS15ContractHarness(t)
	profileID := modelLoadDefaultProfileID(t, harness)
	rows := []map[string]any{
		{"seq": 2100, "model_id": "errors-openai", "api_family": "openai", "operation_name": "openai.chat_completions", "status_code": 500, "pricing_status": "ineligible"},
		{"seq": 2101, "model_id": "errors-openai", "api_family": "openai", "operation_name": "openai.chat_completions", "status_code": 500, "pricing_status": "ineligible"},
		{"seq": 2102, "model_id": "errors-openai", "api_family": "openai", "operation_name": "openai.chat_completions", "status_code": 500, "pricing_status": "ineligible"},
		{"seq": 2200, "model_id": "errors-anthropic", "api_family": "anthropic", "operation_name": "anthropic.messages", "status_code": 501, "pricing_status": "ineligible"},
		{"seq": 2201, "model_id": "errors-anthropic", "api_family": "anthropic", "operation_name": "anthropic.messages", "status_code": 501, "pricing_status": "ineligible"},
		{"seq": 2300, "model_id": "errors-gemini", "api_family": "gemini", "operation_name": "gemini.generate_content", "status_code": 502, "pricing_status": "ineligible"},
	}
	seedObserveUsageRows(t, harness, profileID, rows)
	ensureContractTestLogPartitions(t, harness, contractTestLogPartitionFor("request_logs", fixedS15Now))
	createdAt := fixedS15Now.Add(-2 * time.Minute)
	for _, row := range rows {
		seq := row["seq"].(int)
		status := row["status_code"].(int)
		family := row["api_family"].(string)
		operation := row["operation_name"].(string)
		modelID := row["model_id"].(string)
		ingressID := fmt.Sprintf("ingress-%d-%d", len(rows), seq)
		if _, err := harness.conn.Exec(context.Background(), `
			INSERT INTO request_logs (profile_id, model_id, api_family, operation_name, ingress_request_id,
				attempt_number, attempt_result, upstream_status_code, response_time_ms, is_stream, success_flag,
				request_path, row_kind, url_scrub_provenance, pricing_status, pricing_evidence_trust, created_at)
			VALUES ($1, $2, $3, $4, $5, 1, 'http_error', $6, 100, false, false,
				'/v1/test', 'upstream', 'runtime_scrubbed', 'ineligible', 'trusted', $7)`,
			profileID, modelID, family, operation, ingressID, status, createdAt,
		); err != nil {
			t.Fatalf("seed request row: %v", err)
		}
	}
	if _, err := harness.conn.Exec(context.Background(), `
		UPDATE usage_request_events
		SET resolved_target_model_id = model_id || '-target', final_attempt_number = 1
		WHERE profile_id = $1 AND ingress_request_id LIKE 'ingress-6-%'`, profileID); err != nil {
		t.Fatalf("seed final execution identity: %v", err)
	}
	// Retained attempts alone do not establish final execution.
	seedChainIngress(t, harness, profileID, "no-winner-named", createdAt, 500, 1, false, "not_streaming")
	seedChainIngress(t, harness, profileID, "no-winner-other", createdAt, 502, 1, false, "not_streaming")

	for _, scope := range []string{"ingress", "final_execution"} {
		t.Run(scope, func(t *testing.T) {
			contextPayload := modelJSON[map[string]any](t, harness, profileID, http.MethodGet,
				"/api/stats/query-context?preset=24h&scope="+scope, nil, http.StatusOK)
			token := contextPayload["query_context"].(string)

			statusPayload := modelJSON[map[string]any](t, harness, profileID, http.MethodGet,
				"/api/stats/usage-errors?query_context="+url.QueryEscape(token)+"&group_by=none&limit=2", nil, http.StatusOK)
			statusOther := asMap(t, asMap(t, statusPayload["other"])["http_statuses"])
			named, other := []string{"openai", "openai", "openai"}, []string{"gemini"}
			if scope == "ingress" {
				named, other = append(named, "openai"), append(other, "openai")
			}
			if jsonInt(t, statusOther["count"]) != len(other) {
				t.Fatalf("status Other = %+v", statusOther)
			}
			assertChainCohort(t, harness, profileID, url.Values{
				"view": {"ingress_chains"}, "query_context": {token}, "final_status_code": {"502"},
			}, len(other), len(other), http.StatusOK)
			assertErrorsReplay(t, harness, profileID, token, statusOther, other)
			assertErrorsReplay(t, harness, profileID, token, asMap(t, statusPayload["http_statuses"].([]any)[0]), named)

			groupPayload := modelJSON[map[string]any](t, harness, profileID, http.MethodGet,
				"/api/stats/usage-errors?query_context="+url.QueryEscape(token)+"&group_by=api_family&limit=2", nil, http.StatusOK)
			groups := groupPayload["groups"].([]any)
			if len(groups) != 2 || asMap(t, groups[0])["entity_type"] != "api_family" {
				t.Fatalf("api_family groups = %+v", groups)
			}
			groupOther := asMap(t, asMap(t, groupPayload["other"])["groups"])
			if jsonInt(t, groupOther["count"]) != 1 {
				t.Fatalf("group Other = %+v", groupOther)
			}
			assertErrorsReplay(t, harness, profileID, token, groupOther, []string{"gemini"})
		})
	}
}

func errorReplayValues(token string, filters map[string]any) url.Values {
	values := url.Values{"view": {"attempts"}, "query_context": {token}}
	for key, raw := range filters {
		for _, value := range raw.([]any) {
			values.Add(key, value.(string))
		}
	}
	return values
}

func assertErrorsReplay(t *testing.T, harness *contractHarness, profileID int, token string, item map[string]any, wantFamilies []string) {
	t.Helper()
	values := errorReplayValues(token, asMap(t, item["request_filters"]))
	families := make([]string, 0, len(wantFamilies))
	for _, raw := range signedAttempts(t, harness, profileID, values, len(wantFamilies), http.StatusOK) {
		families = append(families, asMap(t, raw)["api_family"].(string))
	}
	sort.Strings(families)
	sort.Strings(wantFamilies)
	if fmt.Sprint(families) != fmt.Sprint(wantFamilies) {
		t.Fatalf("replay families = %v, want %v", families, wantFamilies)
	}
}

func seedLegacyKeyEvidence(t *testing.T, h *contractHarness, profile int) {
	t.Helper()
	at := fixedS15Now.Add(-time.Hour)
	seedChainIngress(t, h, profile, "usage-named", at, 500, 2, true, "not_streaming")
	seedChainIngress(t, h, profile, "usage-other", at, 502, 1, false, "not_streaming")
	seedChainIngress(t, h, profile, "row-only", at, 500, 1, false, "not_streaming")
	if _, err := h.conn.Exec(t.Context(), `UPDATE usage_request_events SET proxy_api_key_id_snapshot = 17,
		proxy_api_key_name_snapshot = 'old-key', proxy_api_key_attribution_state = 'identified'
		WHERE profile_id = $1 AND ingress_request_id IN ('usage-named', 'usage-other')`, profile); err != nil {
		t.Fatal(err)
	}
	if _, err := h.conn.Exec(t.Context(), `UPDATE request_logs SET proxy_api_key_id_snapshot = 17,
		proxy_api_key_name_snapshot = 'old-key', proxy_api_key_attribution_state = 'identified'
		WHERE profile_id = $1 AND ingress_request_id = 'row-only'`, profile); err != nil {
		t.Fatal(err)
	}
	refreshS15ActualCoverage(t, h, "request_logs", "usage_request_events")
}

func TestObserveIngressErrorsProxyKeyReplay(t *testing.T) {
	h := newS15ContractHarness(t)
	profile := modelLoadDefaultProfileID(t, h)
	seedLegacyKeyEvidence(t, h, profile)
	token := s15GET[map[string]any](t, h, profile, "/api/stats/query-context?preset=24h&scope=ingress", http.StatusOK)["query_context"].(string)
	errors := s15GET[map[string]any](t, h, profile, "/api/stats/usage-errors?proxy_api_key_id=17&limit=1&query_context="+url.QueryEscape(token), http.StatusOK)
	ctx := asMap(t, errors["requests_context"])
	replay := ctx["query_context"].(string)
	named := asMap(t, errors["http_statuses"].([]any)[0])
	other := asMap(t, asMap(t, errors["other"])["http_statuses"])
	for _, tc := range []struct {
		group    map[string]any
		ingress  string
		attempts int
	}{{named, "usage-named", 2}, {other, "usage-other", 1}} {
		t.Run(tc.ingress, func(t *testing.T) {
			query := errorReplayValues(replay, asMap(t, tc.group["request_filters"]))
			if query.Get("proxy_api_key_id") != "17" || jsonInt(t, tc.group["count"]) != 1 {
				t.Fatal("expected one ingress with the selected proxy key")
			}
			for _, raw := range signedAttempts(t, h, profile, query, tc.attempts, http.StatusOK) {
				row := asMap(t, raw)
				if row["ingress_request_id"] != tc.ingress || row["proxy_api_key_id"] != nil {
					t.Errorf("unexpected retained row: ingress=%v key=%v", row["ingress_request_id"], row["proxy_api_key_id"])
				}
			}
		})
	}
	base := errorReplayValues(replay, asMap(t, ctx["base_request_filters"]))
	signedAttempts(t, h, profile, base, 3, http.StatusOK)
	base.Set("proxy_api_key_id", "18")
	signedAttempts(t, h, profile, base, 0, http.StatusOK)
	for _, scope := range []string{"ordinary", "route_attempt"} {
		query := url.Values{"view": {"attempts"}, "time_range": {"24h"}, "proxy_api_key_id": {"17"}}
		if scope == "route_attempt" {
			attempt := s15GET[map[string]any](t, h, profile, "/api/stats/query-context?preset=24h&scope=route_attempt", http.StatusOK)
			query.Set("query_context", attempt["query_context"].(string))
		}
		for _, raw := range signedAttempts(t, h, profile, query, 1, http.StatusOK) {
			if asMap(t, raw)["ingress_request_id"] != "row-only" {
				t.Fatalf("%s must select the retained row's own key", scope)
			}
		}
	}
}

func TestObserveSignedAttemptWindows(t *testing.T) {
	for _, tc := range []struct {
		name       string
		age        time.Duration
		count      int
		exportCode int
	}{
		{"empty", 0, 0, http.StatusOK},
		{"distinct owner bounds", 2 * time.Hour, 1, http.StatusOK},
		{"all beyond custom limit", 31 * 24 * time.Hour, 1, http.StatusOK},
		{"all beyond export limit", 32 * 24 * time.Hour, 1, http.StatusUnprocessableEntity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newS15ContractHarness(t)
			profile := modelLoadDefaultProfileID(t, h)
			if tc.age > 0 {
				// The first retained attempt starts one second after the usage event.
				at := fixedS15Now.Add(-tc.age - time.Second)
				ensureContractTestLogPartitions(t, h, contractTestLogPartitionFor("request_logs", at), contractTestLogPartitionFor("usage_request_events", at))
				seedChainIngress(t, h, profile, "signed-window", at, 503, 1, false, "not_streaming")
			}
			refreshS15ActualCoverage(t, h, "request_logs", "usage_request_events")
			token := s15GET[map[string]any](t, h, profile, "/api/stats/query-context?preset=all", http.StatusOK)["query_context"].(string)
			query := url.Values{"view": {"attempts"}, "query_context": {token}, "final_result": {"failed"}, "time_range": {"1h"}}
			signedAttempts(t, h, profile, query, tc.count, tc.exportCode)
			query.Set("view", "ingress_chains")
			assertChainCohort(t, h, profile, query, tc.count, tc.count, tc.exportCode)
		})
	}
}

func TestObserveGatewayDeadlineReplaysAsStreamFailure(t *testing.T) {
	h := newS15ContractHarness(t)
	profile := modelLoadDefaultProfileID(t, h)
	seedChainIngress(t, h, profile, "deadline", fixedS15Now.Add(-time.Minute), 200, 1, false, "gateway_timeout")
	if _, err := h.conn.Exec(t.Context(), `WITH final AS (
		UPDATE usage_request_events SET stream_error_kind = 'gateway_stream_deadline_exceeded'
		WHERE profile_id = $1 AND ingress_request_id = 'deadline' RETURNING profile_id, ingress_request_id, stream_outcome, stream_error_kind
	)
	UPDATE request_logs r SET is_stream = true, stream_outcome = final.stream_outcome, stream_error_kind = final.stream_error_kind,
		attempt_result = 'stream_error', error_source = 'prism', failure_stage = 'stream', error_code = 'stream_gateway_stream_deadline_exceeded'
	FROM final WHERE r.ingress_request_id = final.ingress_request_id AND r.profile_id = final.profile_id`, profile); err != nil {
		t.Fatal(err)
	}
	refreshS15ActualCoverage(t, h, "request_logs", "usage_request_events")
	token := s15GET[map[string]any](t, h, profile, "/api/stats/query-context?preset=24h", http.StatusOK)["query_context"].(string)
	errors := s15GET[map[string]any](t, h, profile, "/api/stats/usage-errors?query_context="+url.QueryEscape(token), http.StatusOK)
	summary := asMap(t, errors["summary"])
	if jsonInt(t, summary["failed_count"]) != 1 || jsonInt(t, summary["stream_error_count"]) != 1 || jsonInt(t, summary["client_disconnected_count"]) != 0 {
		t.Fatalf("unexpected gateway deadline summary: %+v", summary)
	}
	outcomes := errors["stream_outcomes"].([]any)
	if len(outcomes) != 1 || asMap(t, outcomes[0])["stream_outcome"] != "gateway_timeout" {
		t.Fatalf("missing gateway timeout: %+v", outcomes)
	}
	kinds := asMap(t, outcomes[0])["error_kinds"].([]any)
	if len(kinds) != 1 || asMap(t, kinds[0])["stream_error_kind"] != "gateway_stream_deadline_exceeded" {
		t.Fatalf("missing gateway deadline: %+v", kinds)
	}
	assertErrorsReplay(t, h, profile, token, asMap(t, kinds[0]), []string{"openai"})
}

func assertChainCohort(t *testing.T, h *contractHarness, profile int, query url.Values, count, rows, exportCode int) {
	t.Helper()
	page := s15GET[map[string]any](t, h, profile, "/api/stats/requests?"+query.Encode(), http.StatusOK)
	items := page["items"].([]any)
	if len(items) != count || jsonInt(t, page["retained_ingress_total"]) != count || jsonInt(t, page["retained_request_log_row_total"]) != rows {
		t.Errorf("chain page/total/rows = %d/%v/%v, want %d chains and %d rows", len(items), page["retained_ingress_total"], page["retained_request_log_row_total"], count, rows)
	}
	export := h.requestJSONRaw(t, h.client, http.MethodGet, "/api/stats/requests/export?"+query.Encode(), "", modelHeader(profile))
	defer export.Body.Close()
	assertStatus(t, export, exportCode)
	if exportCode != http.StatusOK {
		var problem map[string]any
		decodeJSONResponse(t, export, &problem)
		assertErrorCode(t, problem, "export_range_exceeded")
		return
	}
	records, err := csv.NewReader(export.Body).ReadAll()
	if err != nil || len(records) != rows+1 {
		t.Fatalf("chain CSV records = %d, want %d plus header, err = %v", len(records), rows, err)
	}
	ids := make(map[string]int, len(items))
	for _, item := range items {
		chain := asMap(t, item)
		ids[chain["ingress_request_id"].(string)] = jsonInt(t, chain["retained_request_log_row_count"])
	}
	for _, record := range records[1:] {
		ids[record[2]]--
	}
	for id, difference := range ids {
		if difference != 0 {
			t.Errorf("chain CSV and page differ for ingress %s by %d rows", id, difference)
		}
	}
}

func TestObserveSignedRequestsWithOneAvailableConnection(t *testing.T) {
	h := newS15ContractHarness(t)
	profile := modelLoadDefaultProfileID(t, h)
	seedChainIngress(t, h, profile, "single-reader", fixedS15Now.Add(-time.Hour), 503, 1, false, "not_streaming")
	refreshS15ActualCoverage(t, h, "request_logs", "usage_request_events")
	service := singleConnectionStatsService(t, h)
	token := s15StatsServiceGET(t, service, profile, "/stats/query-context?preset=24h")["query_context"].(string)
	router := chi.NewRouter()
	service.MountManagementRoutes(router)
	read := func(t *testing.T, path string) *httptest.ResponseRecorder {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		defer cancel()
		q := url.Values{"view": {"attempts"}, "query_context": {token}, "final_result": {"failed"}}
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, path+"?"+q.Encode(), nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if ctx.Err() != nil {
			t.Fatalf("signed read blocked with one available connection: status=%d err=%v", rec.Code, ctx.Err())
		}
		return rec
	}
	paths := []string{"/stats/requests", "/stats/requests/export"}
	for _, path := range paths {
		t.Run("available"+path, func(t *testing.T) {
			rec := read(t, path)
			if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "single-reader") {
				t.Fatalf("missing signed ingress on %s: %d", path, rec.Code)
			}
		})
	}
	// A usage owner change alone revokes the token even though the retained
	// request rows, their coverage and the signature remain unchanged.
	if _, err := h.conn.Exec(t.Context(), `UPDATE log_retention_policy_resources
		SET fence_generation = fence_generation + 1 WHERE dataset = 'usage_request_events'`); err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		t.Run("revoked"+path, func(t *testing.T) {
			rec := read(t, path)
			if rec.Code != http.StatusGone || !strings.Contains(rec.Body.String(), "dataset_snapshot_revoked") ||
				strings.Contains(rec.Body.String(), "single-reader") || rec.Header().Get("Content-Disposition") != "" {
				t.Fatalf("expected revoked snapshot without rows or CSV attachment on %s: %d", path, rec.Code)
			}
		})
	}
}

func singleConnectionStatsService(t *testing.T, h *contractHarness) *managementstats.Service {
	t.Helper()
	cfg, err := pgxpool.ParseConfig(h.dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.MaxConns = 1
	pool, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	service, err := managementstats.NewService(config.Settings{}, managementstats.Options{
		Pool: pool, Now: func() time.Time { return fixedS15Now },
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(service.Close)
	return service
}

func signedAttempts(t *testing.T, h *contractHarness, profile int, query url.Values, count, exportCode int) []any {
	t.Helper()
	export := h.requestJSONRaw(t, h.client, http.MethodGet, "/api/stats/requests/export?"+query.Encode(), "", modelHeader(profile))
	defer export.Body.Close()
	assertStatus(t, export, exportCode)
	list := s15GET[map[string]any](t, h, profile, "/api/stats/requests?"+query.Encode(), http.StatusOK)
	items := list["items"].([]any)
	if jsonInt(t, list["total"]) != count || len(items) != count {
		t.Errorf("replay total = %v, items = %d, want %d", list["total"], len(items), count)
	}
	if exportCode == http.StatusOK {
		records, err := csv.NewReader(export.Body).ReadAll()
		if err != nil || len(records) != count+1 {
			t.Errorf("CSV records = %d, want %d plus header, err = %v", len(records), count, err)
		} else if len(items) == count {
			for i, row := range records[1:] {
				if row[1] != asMap(t, items[i])["request_log_id"] {
					t.Errorf("CSV and list differ at row %d", i)
				}
			}
		}
	} else {
		var problem map[string]any
		decodeJSONResponse(t, export, &problem)
		assertErrorCode(t, problem, "export_range_exceeded")
	}
	return items
}

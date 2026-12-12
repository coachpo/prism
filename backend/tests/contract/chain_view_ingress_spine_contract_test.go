package contracttest

import (
	"context"
	"net/http"
	"net/url"
	"testing"
	"time"
)

func TestChainViewOrdinaryStreamOutcomeMatchesEarlierAttempt(t *testing.T) {
	harness := newS15ContractHarness(t)
	profileID := modelLoadDefaultProfileID(t, harness)
	at := fixedS15Now.Add(-5 * time.Minute)
	ensureContractTestLogPartitions(t, harness,
		contractTestLogPartitionFor("request_logs", at),
		contractTestLogPartitionFor("usage_request_events", at),
	)
	const ingressID = "stream-recovered"
	seedChainIngress(t, harness, profileID, ingressID, at, 200, 2, true, "completed")
	if _, err := harness.conn.Exec(context.Background(), `UPDATE request_logs
		SET is_stream = TRUE, stream_outcome = CASE WHEN attempt_number = 1 THEN 'provider_incomplete' ELSE 'completed' END,
			stream_error_kind = CASE WHEN attempt_number = 1 THEN 'upstream_reset' END
		WHERE profile_id = $1 AND ingress_request_id = $2`, profileID, ingressID); err != nil {
		t.Fatalf("set retained stream outcomes: %v", err)
	}

	payload := s15GET[map[string]any](t, harness, profileID,
		"/api/stats/requests?view=ingress_chains&stream_outcome=provider_incomplete", http.StatusOK)
	if got := jsonInt(t, payload["retained_ingress_total"]); got != 1 {
		t.Fatalf("expected the earlier attempt to select one retained chain, got %d", got)
	}
	items := payload["items"].([]any)
	if len(items) != 1 || asMap(t, items[0])["ingress_request_id"] != ingressID {
		t.Fatalf("expected the recovered chain selected by its earlier attempt, got %+v", items)
	}
	item := asMap(t, items[0])
	if got := jsonInt(t, item["retained_request_log_row_count"]); got != 2 {
		t.Fatalf("expected both retained attempts in the selected chain, got %d", got)
	}
	if got := asMap(t, item["finalized_summary"])["final_result"]; got != "completed" {
		t.Fatalf("expected the independent finalized result to remain completed, got %v", got)
	}

	refreshS15ActualCoverage(t, harness, "request_logs", "usage_request_events")
	token := s15GET[map[string]any](t, harness, profileID, "/api/stats/query-context?preset=24h", http.StatusOK)["query_context"].(string)
	for _, path := range []string{"/api/stats/requests", "/api/stats/requests/export"} {
		problem := s15GET[map[string]any](t, harness, profileID,
			path+"?view=ingress_chains&query_context="+url.QueryEscape(token)+"&final_stream_outcome=invalid", http.StatusUnprocessableEntity)
		assertErrorCode(t, problem, "unknown_query_key")
	}
	for _, tc := range []struct {
		filters string
		want    int
	}{
		{"stream_outcome=provider_incomplete&ingress_final_result=completed", 1},
		{"stream_outcome=provider_incomplete&final_stream_outcome=completed", 1},
		{"stream_outcome=upstream_read_error&final_stream_outcome=completed", 0},
		{"final_stream_outcome=provider_incomplete", 0},
		{"final_stream_error_kind=upstream_reset", 0},
		{"stream_error_kind=upstream_reset&final_stream_error_kind=__null__", 1},
	} {
		t.Run(tc.filters, func(t *testing.T) {
			query, err := url.ParseQuery(tc.filters)
			if err != nil {
				t.Fatal(err)
			}
			query.Set("view", "ingress_chains")
			if query.Has("ingress_final_result") {
				query.Set("time_range", "24h")
			} else {
				query.Set("query_context", token)
			}
			assertChainCohort(t, harness, profileID, query, tc.want, 2*tc.want, http.StatusOK)
		})
	}
}

func TestChainViewFinalizedCursorKeepsBothOwnerWindows(t *testing.T) {
	h := newS15ContractHarness(t)
	profile := modelLoadDefaultProfileID(t, h)
	at := fixedS15Now.Add(-10 * time.Minute)
	seedChainIngress(t, h, profile, "oldest", at, 200, 1, false, "not_streaming")
	seedChainIngress(t, h, profile, "newest", at.Add(time.Minute), 200, 2, true, "not_streaming")
	refreshS15ActualCoverage(t, h, "request_logs", "usage_request_events")
	token := s15GET[map[string]any](t, h, profile, "/api/stats/query-context?preset=all", http.StatusOK)["query_context"].(string)
	base := "/api/stats/requests?view=ingress_chains&chain_limit=1&chain_row_limit=1&"
	pages := make(map[string]map[string]any)
	const ordinary = "time_range=24h&ingress_final_result=completed"
	for _, selection := range []string{ordinary, "time_range=24h", "time_range=24h&status_family=2xx",
		"query_context=" + url.QueryEscape(token), "final_result=completed&query_context=" + url.QueryEscape(token)} {
		pages[selection] = s15GET[map[string]any](t, h, profile, base+selection, http.StatusOK)
	}
	seedChainIngress(t, h, profile, "backfill", at.Add(-time.Hour), 200, 1, false, "not_streaming")
	refreshS15ActualCoverage(t, h, "request_logs", "usage_request_events")
	for selection, first := range pages {
		outer, _ := first["next_chain_cursor"].(string)
		if outer == "" || jsonInt(t, first["retained_ingress_total"]) != 2 {
			t.Errorf("initial cohort lost the earliest usage event: total=%v, has cursor=%t", first["retained_ingress_total"], outer != "")
			continue
		}
		inner := asMap(t, first["items"].([]any)[0])["next_row_cursor"].(string)
		for suffix, want := range map[string]string{
			"&chain_cursor=" + url.QueryEscape(outer):                         "oldest",
			"&ingress_request_id=newest&row_cursor=" + url.QueryEscape(inner): "newest",
		} {
			page := s15GET[map[string]any](t, h, profile, base+selection+suffix, http.StatusOK)
			items := page["items"].([]any)
			if len(items) != 1 || asMap(t, items[0])["ingress_request_id"] != want {
				t.Fatalf("expected the %s ingress on continuation", want)
			}
			for key, start := range map[string]time.Time{"raw_finalized_coverage": at, "source_coverage": at.Add(time.Second)} {
				if got := asMap(t, page[key])["effective_from_time"]; got != start.Format(time.RFC3339) {
					t.Errorf("%s window moved: %v, want %s", key, got, start)
				}
			}
		}
	}
	if _, err := h.conn.Exec(t.Context(), `UPDATE log_retention_policy_resources
		SET fence_generation = fence_generation + 1 WHERE dataset = 'usage_request_events'`); err != nil {
		t.Fatal(err)
	}
	for selection, first := range pages {
		cursor, _ := first["next_chain_cursor"].(string)
		if cursor == "" {
			continue // The missing continuation was reported above.
		}
		path := base + selection + "&chain_cursor=" + url.QueryEscape(cursor)
		problem := s15GET[map[string]any](t, h, profile, path, http.StatusGone)
		if query, _ := url.ParseQuery(selection); !query.Has("query_context") {
			assertErrorCode(t, problem, "request_snapshot_stale")
		} else {
			assertErrorCode(t, problem, "dataset_snapshot_revoked")
		}
	}
	if _, err := h.conn.Exec(t.Context(), `UPDATE log_retention_policy_resources
		SET purge_state = 'recovery_required' WHERE dataset = 'usage_request_events'`); err != nil {
		t.Fatal(err)
	}
	for _, filter := range []string{"view=ingress_chains&" + ordinary, "view=ingress_chains&time_range=24h&sort_by=elapsed_ms",
		"view=attempts&" + ordinary, "view=attempts&time_range=24h&confirmed_failover=true"} {
		for _, path := range []string{"/api/stats/requests", "/api/stats/requests/export"} {
			t.Run(path+"?"+filter, func(t *testing.T) {
				problem := s15GET[map[string]any](t, h, profile, path+"?"+filter, http.StatusServiceUnavailable)
				assertErrorCode(t, problem, "usage_purge_in_progress")
			})
		}
	}
}

func TestChainViewRetainsAttemptsDuringUsageProtection(t *testing.T) {
	h := newS15ContractHarness(t)
	profile := modelLoadDefaultProfileID(t, h)
	at := fixedS15Now.Add(-10 * time.Minute)
	seedChainIngress(t, h, profile, "expired", at, 200, 2, true, "not_streaming")
	seedChainIngress(t, h, profile, "current", at.Add(2*time.Minute), 200, 1, false, "not_streaming")
	// Usage has a shorter retention policy, but the older event still
	// exists physically until the protected reclaim deadline.
	if _, err := h.conn.Exec(t.Context(), `UPDATE log_retention_policy_resources SET configured_logical_cutoff = $1,
		fence_generation = fence_generation + 1 WHERE dataset = 'usage_request_events'`, at.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	refreshS15ActualCoverage(t, h, "request_logs", "usage_request_events")
	token := s15GET[map[string]any](t, h, profile, "/api/stats/query-context?preset=all", http.StatusOK)["query_context"].(string)
	for _, selection := range []string{"time_range=24h", "query_context=" + url.QueryEscape(token)} {
		query, _ := url.ParseQuery(selection)
		query.Set("view", "ingress_chains")
		assertChainCohort(t, h, profile, query, 2, 3, http.StatusOK)
		for _, metric := range []string{"elapsed_ms", "total_cost_user_currency_micros"} {
			query.Set("sort_by", metric)
			ranked := s15GET[map[string]any](t, h, profile, "/api/stats/requests?"+query.Encode(), http.StatusOK)
			items := ranked["items"].([]any)
			if len(items) != 2 {
				t.Fatalf("ranking dropped retained requests: %d", len(items))
			}
			for _, raw := range items {
				item := asMap(t, raw)
				if item["ingress_request_id"] == "expired" && (item["finalized_summary"] != nil ||
					asMap(t, item["ranking"])["state"] != "missing_finalized") {
					t.Errorf("%s reused a logically expired usage event", metric)
				}
			}
			assertChainCohort(t, h, profile, query, 2, 3, http.StatusOK)
		}
		query.Del("sort_by")
		query.Set("ingress_final_result", "completed")
		assertChainCohort(t, h, profile, query, 1, 1, http.StatusOK)
		query.Set("view", "attempts")
		signedAttempts(t, h, profile, query, 1, http.StatusOK)
	}
	// A signed window wholly before the usage floor must not let CSV
	// re-select an expired completion that the list correctly withheld.
	beforeFloor := s15GET[map[string]any](t, h, profile, "/api/stats/query-context?preset=custom&from_time="+
		at.Format(time.RFC3339)+"&to_time="+at.Add(time.Minute).Format(time.RFC3339), http.StatusOK)
	assertChainCohort(t, h, profile, url.Values{"view": {"ingress_chains"}, "final_result": {"completed"},
		"query_context": {beforeFloor["query_context"].(string)}}, 0, 0, http.StatusOK)
	signedAttempts(t, h, profile, url.Values{"view": {"attempts"}, "final_result": {"completed"},
		"query_context": {beforeFloor["query_context"].(string)}}, 0, http.StatusOK)
	const base = "/api/stats/requests?view=ingress_chains&chain_row_limit=1&ingress_request_id=expired"
	for _, window := range []string{"", "&time_range=24h"} {
		cursor := ""
		for i := 0; i < 2; i++ {
			page := s15GET[map[string]any](t, h, profile, base+window+cursor, http.StatusOK)
			items := page["items"].([]any)
			if len(items) != 1 {
				t.Fatalf("retained-only chain missing: %d items", len(items))
			}
			item := asMap(t, items[0])
			if item["finalized_summary"] != nil || item["order_evidence_state"] != "retained_row_fallback" {
				t.Fatalf("expired usage was exposed on retained row page %d", i+1)
			}
			if i == 0 {
				cursor = "&row_cursor=" + url.QueryEscape(item["next_row_cursor"].(string))
			}
		}
	}
	// A later completion is still authoritative. It must not be reclassified
	// as an orphan merely because its timestamp is beyond a page's upper edge.
	if _, err := h.conn.Exec(t.Context(), `UPDATE usage_request_events SET created_at = $1
		WHERE profile_id = $2 AND ingress_request_id = 'current'`, at.Add(4*time.Minute), profile); err != nil {
		t.Fatal(err)
	}
	page := s15GET[map[string]any](t, h, profile, "/api/stats/requests?view=ingress_chains&time_range=custom&from_time="+
		at.Format(time.RFC3339)+"&to_time="+at.Add(3*time.Minute).Format(time.RFC3339), http.StatusOK)
	items := page["items"].([]any)
	if len(items) != 1 || asMap(t, items[0])["ingress_request_id"] != "expired" || jsonInt(t, page["retained_ingress_total"]) != 2 {
		t.Errorf("delayed completion changed the retained-only page: %d items", len(items))
	}
}

func TestChainViewWinnerPrecedesUsageFloor(t *testing.T) {
	h := newS15ContractHarness(t)
	profile := modelLoadDefaultProfileID(t, h)
	floor := fixedS15Now.Truncate(24 * time.Hour)
	seedChainIngress(t, h, profile, "kept", floor.Add(-2*time.Second), 400, 2, false, "not_streaming")
	if _, err := h.conn.Exec(t.Context(), `WITH winner AS (
		UPDATE usage_request_events SET created_at = $1, final_attempt_number = 1
		WHERE profile_id = $2 AND ingress_request_id = 'kept' RETURNING profile_id, ingress_request_id
	)
	UPDATE request_logs r SET is_winner = (r.attempt_number = 1),
		attempt_result = CASE WHEN r.attempt_number = 1 THEN 'http_error' ELSE 'transport_error' END,
		upstream_status_code = CASE WHEN r.attempt_number = 1 THEN 400 END
	FROM winner w WHERE r.profile_id = w.profile_id AND r.ingress_request_id = w.ingress_request_id`, floor, profile); err != nil {
		t.Fatal(err)
	}
	if _, err := h.conn.Exec(t.Context(), `UPDATE log_retention_policy_resources SET configured_logical_cutoff = $1
		WHERE dataset = 'usage_request_events'`, floor); err != nil {
		t.Fatal(err)
	}
	refreshS15ActualCoverage(t, h, "request_logs", "usage_request_events")
	const path = "/api/stats/requests?view=ingress_chains&ingress_request_id=kept&chain_row_limit=1"
	first := s15GET[map[string]any](t, h, profile, path, http.StatusOK)
	item := asMap(t, first["items"].([]any)[0])
	winner := asMap(t, item["retained_rows"].([]any)[0])["request_log_id"]
	next := s15GET[map[string]any](t, h, profile, path+"&row_cursor="+url.QueryEscape(item["next_row_cursor"].(string)), http.StatusOK)
	for _, page := range []map[string]any{first, next} {
		summary := asMap(t, asMap(t, page["items"].([]any)[0])["finalized_summary"])
		if got := summary["request_log_id"]; got != winner {
			t.Errorf("final request id=%v, want retained rejection %v", got, winner)
		}
	}
	// When the request owner also expires the winner, the surviving
	// transport failure must not inherit its identity or its rate.
	if _, err := h.conn.Exec(t.Context(), `UPDATE log_retention_policy_resources SET configured_logical_cutoff = $1
		WHERE dataset = 'request_logs'`, floor); err != nil {
		t.Fatal(err)
	}
	refreshS15ActualCoverage(t, h, "request_logs")
	after := s15GET[map[string]any](t, h, profile, path, http.StatusOK)
	chain := asMap(t, after["items"].([]any)[0])
	summary := asMap(t, chain["finalized_summary"])
	if jsonInt(t, chain["retained_request_log_row_count"]) != 1 || summary["request_log_id"] != nil || jsonInt(t, summary["final_attempt_number"]) != 1 {
		t.Errorf("expired winner was replaced by request %v", summary["request_log_id"])
	}
}

func TestChainViewDiagnosticCannotOwnFinalAttempt(t *testing.T) {
	h := newS15ContractHarness(t)
	profile := modelLoadDefaultProfileID(t, h)
	ids := seedChainRowCursorFixture(t, h, profile, "diagnostic", fixedS15Now.Add(-time.Minute))
	page := s15GET[map[string]any](t, h, profile, "/api/stats/requests?view=ingress_chains&ingress_request_id=diagnostic", http.StatusOK)
	summary := asMap(t, asMap(t, page["items"].([]any)[0])["finalized_summary"])
	if got := summary["request_log_id"]; got != ids[2] {
		t.Fatalf("final attempt 2 linked request id=%v, want %s", got, ids[2])
	}
}

func TestChainViewRequestFloorClipsProtectedRows(t *testing.T) {
	h := newS15ContractHarness(t)
	profile := modelLoadDefaultProfileID(t, h)
	floor := fixedS15Now.Truncate(24 * time.Hour)
	seedChainIngress(t, h, profile, "outside-slack", floor.Add(-36*time.Hour), 200, 1, false, "not_streaming")
	seedChainIngress(t, h, profile, "within-slack", floor.Add(-2*time.Hour), 200, 1, false, "not_streaming")
	// The first attempt has expired. The second is exactly at the floor,
	// and its authoritative usage event belongs to a longer-lived dataset.
	seedChainIngress(t, h, profile, "boundary", floor.Add(-2*time.Second), 200, 3, true, "not_streaming")
	if _, err := h.conn.Exec(t.Context(), `UPDATE log_retention_policy_resources SET configured_logical_cutoff = $1,
		fence_generation = fence_generation + 1 WHERE dataset = 'request_logs'`, floor); err != nil {
		t.Fatal(err)
	}
	refreshS15ActualCoverage(t, h, "request_logs", "usage_request_events")
	token := s15GET[map[string]any](t, h, profile, "/api/stats/query-context?preset=all", http.StatusOK)["query_context"].(string)
	for _, sort := range []string{"created_at", "elapsed_ms", "total_cost_user_currency_micros"} {
		for name, selector := range map[string]string{
			"ordinary": "time_range=7d",
			"row":      "time_range=7d&status_family=2xx",
			"final":    "time_range=7d&ingress_final_result=completed",
			"signed":   "final_result=completed&query_context=" + url.QueryEscape(token),
		} {
			t.Run(sort+"/"+name, func(t *testing.T) {
				query, _ := url.ParseQuery(selector)
				query.Set("view", "ingress_chains")
				query.Set("sort_by", sort)
				assertChainCohort(t, h, profile, query, 1, 2, http.StatusOK)
				page := s15GET[map[string]any](t, h, profile, "/api/stats/requests?"+query.Encode(), http.StatusOK)
				chain := asMap(t, page["items"].([]any)[0])
				if chain["ingress_request_id"] != "boundary" || chain["finalized_summary"] == nil {
					t.Fatal("request retention changed the surviving chain's usage evidence")
				}
			})
		}
	}
	for _, id := range []string{"within-slack", "outside-slack"} {
		t.Run(id, func(t *testing.T) {
			query := url.Values{"view": {"attempts"}, "ingress_request_id": {id}}
			signedAttempts(t, h, profile, query, 0, http.StatusOK)
			query.Set("view", "ingress_chains")
			assertChainCohort(t, h, profile, query, 0, 0, http.StatusOK)
			query.Set("status_family", "2xx")
			assertChainCohort(t, h, profile, query, 0, 0, http.StatusOK)
		})
	}
	// No finalization exists for these chains. Only a protected sibling
	// carries the old key and status, neither of which may select a chain.
	if _, err := h.conn.Exec(t.Context(), `INSERT INTO request_logs
		(profile_id, model_id, api_family, ingress_request_id, attempt_number, row_kind, url_scrub_provenance, upstream_status_code,
		 attempt_duration_ms, is_stream, success_flag, pricing_status, pricing_evidence_trust, request_path, created_at,
		 proxy_api_key_attribution_state, proxy_api_key_id_snapshot, proxy_api_key_name_snapshot)
		SELECT $1, 'model', 'openai', ingress, ordinal, 'upstream', 'runtime_scrubbed', CASE WHEN ordinal = 1 THEN 429 ELSE 200 END,
			100, FALSE, ordinal = 2, 'ineligible', 'trusted', '/v1/chat/completions', $2::timestamptz + (ordinal-2) * interval '1 second',
			CASE WHEN ordinal = 1 THEN 'identified' ELSE 'unknown' END, CASE WHEN ordinal = 1 THEN 99 END, CASE WHEN ordinal = 1 THEN 'old-key' END
		FROM (VALUES ('orphan', 1), ('orphan', 2), ('expired-only', 1)) AS seed(ingress, ordinal)`, profile, floor); err != nil {
		t.Fatal(err)
	}
	refreshS15ActualCoverage(t, h, "request_logs")
	for _, selection := range []string{"ingress_request_id=expired-only", "ingress_request_id=orphan&status_code=429",
		"ingress_request_id=orphan&proxy_api_key_id=99", "time_range=7d&status_code=429", "time_range=7d&proxy_api_key_id=99"} {
		query, _ := url.ParseQuery(selection)
		query.Set("view", "ingress_chains")
		assertChainCohort(t, h, profile, query, 0, 0, http.StatusOK)
	}
	assertChainCohort(t, h, profile, url.Values{"view": {"ingress_chains"}, "ingress_request_id": {"orphan"}}, 1, 1, http.StatusOK)
}

func TestChainViewProxyKeyUsesSameOwnerAcrossPageRankingAndExport(t *testing.T) {
	h := newS15ContractHarness(t)
	profile := modelLoadDefaultProfileID(t, h)
	seedChainIngress(t, h, profile, "legacy", fixedS15Now.Add(-time.Hour), 200, 1, false, "not_streaming")
	// Legacy request rows can lack attribution even when the finalized
	// event has an immutable key snapshot.
	if _, err := h.conn.Exec(t.Context(), `UPDATE usage_request_events SET proxy_api_key_id_snapshot = 17,
		proxy_api_key_name_snapshot = 'old-key', proxy_api_key_attribution_state = 'identified'
		WHERE profile_id = $1 AND ingress_request_id = 'legacy'`, profile); err != nil {
		t.Fatal(err)
	}
	refreshS15ActualCoverage(t, h, "request_logs", "usage_request_events")
	for _, sort := range []string{"created_at", "elapsed_ms"} {
		t.Run(sort, func(t *testing.T) {
			query := url.Values{"view": {"ingress_chains"}, "time_range": {"24h"}, "sort_by": {sort}, "proxy_api_key_id": {"17"}}
			assertChainCohort(t, h, profile, query, 0, 0, http.StatusOK)
			query.Set("ingress_final_result", "completed")
			assertChainCohort(t, h, profile, query, 1, 1, http.StatusOK)
			query.Set("proxy_api_key_id", "18")
			assertChainCohort(t, h, profile, query, 0, 0, http.StatusOK)
		})
	}
}

func TestChainViewMixedEvidenceTimestampTiesPaginateWithoutGaps(t *testing.T) {
	harness := newS15ContractHarness(t)
	profileID := modelLoadDefaultProfileID(t, harness)
	at := fixedS15Now.Add(-5 * time.Minute)
	ensureContractTestLogPartitions(t, harness,
		contractTestLogPartitionFor("request_logs", at),
		contractTestLogPartitionFor("usage_request_events", at),
	)
	ids := []string{"tie-a", "tie-b", "tie-c", "tie-d", "tie-e"}
	for _, id := range ids {
		seedChainIngress(t, harness, profileID, id, at, 200, 1, false, "not_streaming")
	}
	// Both evidence sources share a timestamp, leaving ingress ID as the
	// only ordering key between finalized and retained-only chains.
	if _, err := harness.conn.Exec(context.Background(), `UPDATE request_logs SET created_at = $1
		WHERE profile_id = $2 AND ingress_request_id = ANY($3)`, at, profileID, ids); err != nil {
		t.Fatalf("align retained chain timestamps: %v", err)
	}
	if _, err := harness.conn.Exec(context.Background(), `DELETE FROM usage_request_events
		WHERE profile_id = $1 AND ingress_request_id IN ('tie-b', 'tie-d')`, profileID); err != nil {
		t.Fatalf("seed retained-only chains: %v", err)
	}
	for _, order := range []string{"asc", "desc"} {
		t.Run(order, func(t *testing.T) {
			query := url.Values{"view": {"ingress_chains"}, "chain_limit": {"1"}, "sort_order": {order}}
			for page := range ids {
				want := ids[page]
				if order == "desc" {
					want = ids[len(ids)-1-page]
				}
				payload := s15GET[map[string]any](t, harness, profileID, "/api/stats/requests?"+query.Encode(), http.StatusOK)
				if got := jsonInt(t, payload["retained_ingress_total"]); got != len(ids) {
					t.Fatalf("page %d: expected %d retained chains, got %d", page+1, len(ids), got)
				}
				items := payload["items"].([]any)
				if len(items) != 1 || asMap(t, items[0])["ingress_request_id"] != want {
					t.Fatalf("page %d: expected exactly %s, got %+v", page+1, want, items)
				}
				cursor, _ := payload["next_chain_cursor"].(string)
				if page == len(ids)-1 {
					if cursor != "" {
						t.Fatalf("expected the final mixed-evidence page to end pagination")
					}
				} else {
					if cursor == "" {
						t.Fatalf("page %d: missing continuation for remaining chains", page+1)
					}
					query.Set("chain_cursor", cursor)
				}
			}
		})
	}
}

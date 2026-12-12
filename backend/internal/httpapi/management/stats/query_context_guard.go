package stats

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	statsdomain "github.com/coachpo/prism/backend/internal/domain/stats"
	"github.com/coachpo/prism/backend/internal/pgxutil"
)

func verifyQueryContext(raw string, key []byte, now time.Time) (statsdomain.QueryContextToken, error) {
	token, err := statsdomain.VerifyQueryContext(raw, key, now)
	if err != nil {
		return token, err
	}
	if strings.TrimSpace(token.RetentionEpoch) == "" || len(token.Domains) == 0 {
		return token, &statsdomain.HTTPError{StatusCode: http.StatusUnprocessableEntity, Code: "invalid_query_context", Detail: "invalid query_context"}
	}
	scope, err := statsdomain.NormalizeScope(token.Scope)
	if err != nil {
		return token, &statsdomain.HTTPError{StatusCode: 422, Code: "invalid_query_context", Detail: "invalid query_context scope"}
	}
	token.Scope = scope
	return token, nil
}

// Validate every sealed owner in the caller's snapshot. A request holding
// the last management connection must never wait for another connection.
func validateQueryContextSources(ctx context.Context, tx pgx.Tx, token statsdomain.QueryContextToken, now time.Time) error {
	for _, domain := range []string{"request_logs", "usage_request_events", "loadbalance_events"} {
		source, err := statsdomain.LoadRetentionSourceProjection(ctx, tx, domain, now)
		if err != nil {
			return err
		}
		snapshot, ok := token.Domains[domain]
		if !ok || snapshot.Domain != domain || snapshot.RetentionEpoch != source.RetentionEpoch || snapshot.SourceRevision != source.SourceRevision || snapshot.FenceGeneration != source.FenceGeneration {
			return &statsdomain.HTTPError{StatusCode: http.StatusGone, Code: "dataset_snapshot_revoked", Detail: "query_context snapshot has been revoked"}
		}
		if source.PurgeState == "running" || source.PurgeState == "recovery_required" {
			return &statsdomain.HTTPError{StatusCode: http.StatusServiceUnavailable, Code: domainPurgeInProgressCode(domain), Detail: "observability data is temporarily unavailable while retention cleanup is publishing"}
		}
	}
	return nil
}

func (s *Service) resolveQueryContextFromRequest(r *http.Request) (statsdomain.QueryContextToken, statsdomain.QueryBounds, error) {
	raw := strings.TrimSpace(r.URL.Query().Get("query_context"))
	if raw == "" {
		return statsdomain.QueryContextToken{}, statsdomain.QueryBounds{}, &statsdomain.HTTPError{StatusCode: 422, Detail: "query_context is required"}
	}
	now := s.nowUTC()
	token, err := verifyQueryContext(raw, s.observabilitySigningKey(), now)
	if err != nil {
		return token, statsdomain.QueryBounds{}, err
	}
	bounds, err := pgxutil.InRepeatableReadTxValue(r.Context(), s.pool, "stats query-context protection", func(tx pgx.Tx) (statsdomain.QueryBounds, error) {
		if err := validateQueryContextSources(r.Context(), tx, token, now); err != nil {
			return statsdomain.QueryBounds{}, err
		}
		domain := "usage_request_events"
		if token.Scope == statsdomain.ScopeRouteAttempt {
			domain = "request_logs"
		}
		bounds, err := statsdomain.QueryBoundsForDomain(token, domain)
		if err != nil {
			return statsdomain.QueryBounds{}, &statsdomain.HTTPError{StatusCode: 422, Code: "invalid_query_context", Detail: "invalid query_context"}
		}
		return bounds, nil
	})
	return token, bounds, err
}

// Unsigned triage stays available without an Observe token. Signed selectors
// and context-only links share the same guard for the list and CSV export.
func (s *Service) requestLogContext(r *http.Request, tx pgx.Tx, profileID int, now time.Time) (*statsdomain.QueryContextToken, error) {
	token, err := requestLogQueryToken(r, profileID, s.observabilitySigningKey(), now)
	if err != nil || token == nil {
		return nil, err
	}
	return token, validateQueryContextSources(r.Context(), tx, *token, now)
}

func requestLogQueryToken(r *http.Request, profileID int, key []byte, now time.Time) (*statsdomain.QueryContextToken, error) {
	rawContext := strings.TrimSpace(r.URL.Query().Get("query_context"))
	if rawContext == "" {
		if requestLogHasSignedCohortSelector(r) {
			return nil, &statsdomain.HTTPError{StatusCode: http.StatusUnprocessableEntity, Code: "query_context_required", Detail: "query_context is required with final filters"}
		}
		return nil, nil
	}
	token, err := verifyQueryContext(rawContext, key, now)
	if err != nil {
		return nil, err
	}
	if token.ProfileID != profileID {
		return nil, &statsdomain.HTTPError{StatusCode: http.StatusUnprocessableEntity, Code: "query_context_scope_mismatch", Detail: "query_context scope mismatch"}
	}
	return &token, nil
}

func parseRequestLogReplay(r *http.Request, token *statsdomain.QueryContextToken) (*statsdomain.RequestLogReplay, error) {
	if token == nil {
		return nil, nil
	}
	requests, requestErr := statsdomain.QueryBoundsForDomain(*token, "request_logs")
	usage, usageErr := statsdomain.QueryBoundsForDomain(*token, "usage_request_events")
	if requestErr != nil || usageErr != nil {
		return nil, &statsdomain.HTTPError{StatusCode: http.StatusUnprocessableEntity, Detail: "invalid query_context"}
	}
	if (r.URL.Query().Get("final_pricing_status") != "" || len(r.URL.Query()["final_unpriced_reason"]) > 0) &&
		(r.URL.Query().Get("pricing_status") != "" || len(r.URL.Query()["unpriced_reason"]) > 0) {
		return nil, &statsdomain.HTTPError{StatusCode: http.StatusUnprocessableEntity, Code: "conflicting_pricing_cohort", Detail: "final pricing selectors cannot be combined with ordinary pricing filters"}
	}
	owner := token.Domains["request_logs"]
	return &statsdomain.RequestLogReplay{
		Scope:                 token.Scope,
		Requests:              requests,
		Usage:                 usage,
		RequestSourceRevision: owner.SourceRevision,
		RequestFreshness:      owner.Freshness,
	}, nil
}

// observabilitySigningKey returns the domain-separated HMAC subkey used to
// sign query contexts and cursors.
func (s *Service) observabilitySigningKey() []byte {
	return statsdomain.DeriveQuerySigningKey(s.secretEncryptionKey)
}

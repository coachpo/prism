package managementjobs

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	auditdomain "github.com/coachpo/prism/backend/internal/domain/audit"
	"github.com/coachpo/prism/backend/internal/pgxutil"
)

const (
	defaultJobEvidencePageLimit = 20
	maxJobEvidencePageLimit     = 100
)

type globalJobListResult struct {
	Items       []retentionJobRow
	HasMore     bool
	NextCursor  *string
	GeneratedAt string
}

// ListGlobalRetentionJobs lists global log-retention jobs with keyset
// pagination and origin/state filters (SPEC §7.1).
func (s *Store) ListGlobalRetentionJobs(ctx context.Context, origin string, state []string, limit int, cursor *string) (globalJobListResult, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	origin = strings.TrimSpace(origin)
	state = canonicalJobStates(state)
	query := `SELECT ` + retentionSelectColumns() + `
		FROM management_jobs
		WHERE type = 'log_retention' AND profile_id = 0`
	args := []any{}
	if origin != "" {
		args = append(args, origin)
		query += fmt.Sprintf(` AND origin = $%d`, len(args))
	}
	if len(state) > 0 {
		query += ` AND state = ANY($` + fmt.Sprintf("%d", len(args)+1) + `::text[])`
		args = append(args, state)
	}
	if cursor != nil && strings.TrimSpace(*cursor) != "" {
		value, ok := s.decodeJobsCursor(*cursor)
		if !ok {
			return globalJobListResult{}, errInvalidJobsCursor
		}
		if value.Origin != origin || !sameJobStates(value.States, state) || value.Limit != limit || value.Sort != jobsCursorSort {
			return globalJobListResult{}, errInvalidJobsCursor
		}
		upperAt, err := time.Parse(time.RFC3339Nano, value.UpperAt)
		if err != nil {
			return globalJobListResult{}, errInvalidJobsCursor
		}
		upperArgs := []any{upperAt, value.UpperID}
		query += fmt.Sprintf(` AND (requested_at, id) <= ($%d, $%d)`, len(args)+1, len(args)+2)
		args = append(args, upperArgs...)
		positionAt, err := time.Parse(time.RFC3339Nano, value.PositionAt)
		if err != nil {
			return globalJobListResult{}, errInvalidJobsCursor
		}
		args = append(args, positionAt, value.PositionID)
		query += fmt.Sprintf(` AND (requested_at, id) < ($%d, $%d)`, len(args)-1, len(args))
	}
	query += ` ORDER BY requested_at DESC, id DESC LIMIT $` + fmt.Sprintf("%d", len(args)+1)
	args = append(args, limit+1)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return globalJobListResult{}, fmt.Errorf("list global retention jobs: %w", err)
	}
	defer rows.Close()
	items := []retentionJobRow{}
	for rows.Next() {
		item, err := scanRetentionRow(rows)
		if err != nil {
			return globalJobListResult{}, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return globalJobListResult{}, err
	}
	result := globalJobListResult{GeneratedAt: s.now().UTC().Format(time.RFC3339)}
	if len(items) > limit {
		items = items[:limit]
		last := items[limit-1]
		upper := items[0]
		payload := jobsCursorPayload{
			Version:    2,
			Origin:     origin,
			States:     append([]string(nil), state...),
			Limit:      limit,
			Sort:       jobsCursorSort,
			UpperAt:    upper.RequestedAt.UTC().Format(time.RFC3339Nano),
			UpperID:    upper.ID,
			PositionAt: last.RequestedAt.UTC().Format(time.RFC3339Nano),
			PositionID: last.ID,
		}
		encoded := s.encodeJobsCursor(payload)
		result.NextCursor = &encoded
		result.HasMore = true
	}
	result.Items = items
	return result, nil
}

func (s *Store) GetGlobalRetentionJob(ctx context.Context, id string) (retentionJobRow, error) {
	return s.loadGlobalRetentionRow(ctx, s.pool, id)
}

func (s *Store) CancelRetentionJob(ctx context.Context, id string, operationID string) (retentionJobRow, bool, error) {
	var row retentionJobRow
	replayed := false
	err := pgxutil.InTx(ctx, s.pool, "retention_cancel", func(tx pgx.Tx) error {
		if err := auditdomain.AcquireAffectedWriterAdmission(ctx, tx); err != nil {
			return fmt.Errorf("retention cancel owner admission: %w", err)
		}
		// Different job rows do not serialize retries of one operation ID.
		// Lock its identity before checking the replay and touching either job.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "prism:retention-job-cancel:"+operationID); err != nil {
			return err
		}
		requestHash := canonicalRequestHash("retention_job_cancel", id, operationID)
		var recordedHash string
		var recordedResult []byte
		operationErr := tx.QueryRow(ctx, `SELECT request_hash, result_json FROM settings_mutation_operations
			WHERE resource_kind = 'retention_job_cancel' AND operation_id = $1`, operationID).
			Scan(&recordedHash, &recordedResult)
		if operationErr == nil {
			if recordedHash != requestHash || len(recordedResult) == 0 {
				return errRetentionCancelOperationConflict
			}
			replayed = true
			var loadErr error
			row, loadErr = s.loadGlobalRetentionRow(ctx, tx, id)
			return loadErr
		}
		if operationErr != pgx.ErrNoRows {
			return operationErr
		}
		existing, err := scanRetentionRow(tx.QueryRow(ctx, retentionSelect+` WHERE id = $1 AND type = 'log_retention' AND profile_id = 0 FOR UPDATE`, id))
		if err != nil {
			return err
		}
		if existing.ContractVersion != 2 {
			return errLegacyJobNotCancellable
		}
		if existing.State == "succeeded" || existing.State == "failed" || existing.State == "superseded" {
			return errJobTerminal
		}
		// Manual purge jobs are cancellable only while queued and before the
		// purge fence; once running they must complete or recover (SPEC §7.3).
		isManual := existing.Origin != nil && *existing.Origin == "manual"
		if isManual && existing.State == "running" {
			return errPurgeNotCancellable
		}
		if existing.State == "cancel_requested" || existing.State == "cancelled" {
			row = existing
			return recordRetentionCancelOperation(ctx, tx, operationID, requestHash, RetentionJobSummary(existing))
		}
		// Queued manual/automatic cancels commit directly; running automatic
		// enters cancel_requested at the next safe checkpoint.
		newState := "cancelled"
		if existing.State == "running" {
			newState = "cancel_requested"
		}
		if _, err := tx.Exec(ctx, `UPDATE management_jobs SET
			state = $2, stage = CASE WHEN $2 = 'cancelled' THEN 'finished' ELSE stage END,
			terminal_disposition = CASE WHEN $2 = 'cancelled' THEN 'cancelled' ELSE NULL END, cancel_requested = TRUE,
			finished_at = CASE WHEN $2 = 'cancelled' THEN now() ELSE finished_at END,
			updated_at = now() WHERE id = $1 AND type = 'log_retention' AND profile_id = 0`, id, newState); err != nil {
			return err
		}
		row, err = s.loadGlobalRetentionRow(ctx, tx, id)
		if err != nil {
			return err
		}
		return recordRetentionCancelOperation(ctx, tx, operationID, requestHash, RetentionJobSummary(row))
	})
	if err != nil {
		return retentionJobRow{}, false, err
	}
	return row, replayed, nil
}

func recordRetentionCancelOperation(ctx context.Context, tx pgx.Tx, operationID, requestHash string, summary RetentionJobSummaryDTO) error {
	resultJSON, err := json.Marshal(summary)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO settings_mutation_operations (
		resource_kind, operation_id, request_hash, state, result_json, created_at, updated_at
	) VALUES ('retention_job_cancel', $1, $2, 'completed', $3, now(), now())`, operationID, requestHash, resultJSON)
	return err
}

// ---- settings-facing DTO queries (audit service consumes these) ----

// ListGlobalRetentionJobsDTO lists global log-retention jobs with keyset
// pagination and origin/state filters (SPEC §7.1).
func (s *Store) ListGlobalRetentionJobsDTO(ctx context.Context, origin string, states []string, limit int, cursor *string) (JobListDTO, error) {
	result, err := s.ListGlobalRetentionJobs(ctx, origin, states, limit, cursor)
	if err != nil {
		return JobListDTO{}, err
	}
	dto := JobListDTO{HasMore: result.HasMore, NextCursor: result.NextCursor, GeneratedAt: result.GeneratedAt}
	dto.Items = make([]RetentionJobSummaryDTO, 0, len(result.Items))
	for _, item := range result.Items {
		dto.Items = append(dto.Items, RetentionJobSummary(item))
	}
	return dto, nil
}

// GetGlobalRetentionJobDetailDTO returns the exact detail with embedded
// bounded checkpoint/partition pages (SPEC §7.2).
func (s *Store) GetGlobalRetentionJobDetailDTO(ctx context.Context, id string) (JobDetailDTO, error) {
	return pgxutil.InRepeatableReadTxValue(ctx, s.pool, "retention_job_detail", func(tx pgx.Tx) (JobDetailDTO, error) {
		row, err := s.loadGlobalRetentionRow(ctx, tx, id)
		if err != nil {
			return JobDetailDTO{}, err
		}
		checkpoints, err := s.checkpointPage(ctx, tx, row, defaultJobEvidencePageLimit, "")
		if err != nil {
			return JobDetailDTO{}, err
		}
		partitions, err := s.partitionPage(ctx, row, defaultJobEvidencePageLimit, "")
		if err != nil {
			return JobDetailDTO{}, err
		}
		detail := JobDetailDTO{
			Job:         RetentionJobSummary(row),
			Checkpoints: checkpoints,
			Partitions:  partitions,
		}
		detail.TerminalResult = terminalResultFor(row)
		return detail, nil
	})
}

// GetGlobalRetentionJobCheckpointsDTO returns the bounded checkpoint page.
func (s *Store) GetGlobalRetentionJobCheckpointsDTO(ctx context.Context, id string, limit int, cursor string) (JobCheckpointPageDTO, error) {
	return pgxutil.InRepeatableReadTxValue(ctx, s.pool, "retention_checkpoints", func(tx pgx.Tx) (JobCheckpointPageDTO, error) {
		row, err := s.loadGlobalRetentionRow(ctx, tx, id)
		if err != nil {
			return JobCheckpointPageDTO{}, err
		}
		return s.checkpointPage(ctx, tx, row, limit, cursor)
	})
}

// GetGlobalRetentionJobPartitionsDTO returns the bounded partition evidence page.
func (s *Store) GetGlobalRetentionJobPartitionsDTO(ctx context.Context, id string, limit int, cursor string) (JobPartitionPageDTO, error) {
	row, err := s.loadGlobalRetentionRow(ctx, s.pool, id)
	if err != nil {
		return JobPartitionPageDTO{}, err
	}
	return s.partitionPage(ctx, row, limit, cursor)
}

// CancelGlobalRetentionJobDTO cancels a global log-retention job with
// operation identity and durable replay.
func (s *Store) CancelGlobalRetentionJobDTO(ctx context.Context, id string, operationID string) (RetentionJobSummaryDTO, bool, error) {
	row, replayed, err := s.CancelRetentionJob(ctx, id, operationID)
	if err != nil {
		return RetentionJobSummaryDTO{}, false, err
	}
	return RetentionJobSummary(row), replayed, nil
}

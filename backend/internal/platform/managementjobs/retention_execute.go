package managementjobs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	auditdomain "github.com/coachpo/prism/backend/internal/domain/audit"
	"github.com/coachpo/prism/backend/internal/pgxutil"
)

// claimRetentionJob claims the next due log-retention job with worker
// evidence. One job at a time; lease/fencing follows the v1 pattern.
func (s *Store) claimRetentionJob(ctx context.Context) (retentionJobRow, bool, error) {
	var job retentionJobRow
	found := false
	err := pgxutil.InTx(ctx, s.pool, "retention_claim_v2", func(tx pgx.Tx) error {
		// An expired automatic cancellation ends the remaining work, even
		// when a previous worker checkpointed a partial physical step. Keep
		// its progress and audit fence; cancellation cannot publish coverage.
		// A fenced delete-all missing its upper bound requires repair, not
		// another clock sample. Other recoveries rejoin at the last failure
		// so an older job cannot monopolize the worker across datasets.
		query := `WITH expired_cancellations AS (
			UPDATE management_jobs SET state = 'cancelled', terminal_disposition = 'cancelled',
				stage = 'finished', finished_at = now(), locked_by = NULL, locked_until = NULL, updated_at = now()
			WHERE type = 'log_retention' AND contract_version = 2 AND origin = 'automatic'
			  AND state IN ('running','cancel_requested') AND cancel_requested
			  AND (locked_until IS NULL OR locked_until < now())
		), claimable AS (
			SELECT id FROM management_jobs
			WHERE type = 'log_retention' AND contract_version = 2
			  AND (
				state = 'queued'
				OR (state = 'running' AND (locked_until IS NULL OR locked_until < now()) AND (
					(origin = 'manual' AND purge_state IN ('not_started','running','recovery_required'))
					OR origin = 'automatic'
				))
			  )
			  AND NOT cancel_requested AND next_attempt_at <=
			    CASE WHEN stage = 'waiting_for_protection' THEN $3 ELSE now() END
			  AND NOT (origin = 'manual' AND purge_state = 'recovery_required'
			    AND purge_to_time IS NULL AND scope_json @> '{"delete_all":true}'::jsonb)
			  AND (origin <> 'automatic' OR stage <> 'waiting_for_resource' OR NOT EXISTS (
				SELECT 1 FROM log_retention_policy_resources AS resource
				WHERE resource.dataset = management_jobs.resource_key
				  AND resource.purge_state IN ('running','recovery_required')
			  ))
			ORDER BY CASE WHEN purge_state = 'recovery_required' THEN last_heartbeat_at ELSE requested_at END,
				id LIMIT 1 FOR UPDATE SKIP LOCKED
		) UPDATE management_jobs j SET state = 'running', started_at = COALESCE(started_at, now()),
			locked_by = $1, locked_until = now() + $2::interval, last_heartbeat_at = now(), updated_at = now()
		FROM claimable WHERE j.id = claimable.id RETURNING ` + retentionSelectColumnsQualified()
		row := tx.QueryRow(ctx, query, s.workerID, intervalLiteral(defaultLeaseDuration), s.now().UTC())
		scanned, err := scanRetentionRow(row)
		if err == pgx.ErrNoRows {
			return nil
		}
		if err != nil {
			return err
		}
		job = scanned
		found = true
		return nil
	})
	return job, found, err
}

// processRetentionJob executes a claimed job:
//   - automatic scheduled: protection gate -> physical reclaim -> publish
//   - manual purge: purge fence -> running -> final publish (revocation epoch)
func (s *Store) processRetentionJob(ctx context.Context, job retentionJobRow) error {
	if job.Origin == nil {
		return s.failRetentionJob(ctx, job, "origin_missing", "retention job has no origin")
	}
	if *job.Origin == "automatic" {
		return s.processAutomaticRetentionJob(ctx, job)
	}
	return s.processManualRetentionPurge(ctx, job)
}

// Preflight validation, the manual owner fence and the delete-all upper
// bound must survive or roll back together. A resumed worker must never
// substitute its later clock for the instant originally approved.
func (s *Store) acquireManualRetentionFence(ctx context.Context, job *retentionJobRow) error {
	return pgxutil.InTx(ctx, s.pool, "retention_manual_fence", func(tx pgx.Tx) error {
		if err := auditdomain.AcquireAffectedWriterAdmission(ctx, tx); err != nil {
			return err
		}
		var fenceGeneration int64
		var purgeState string
		if err := tx.QueryRow(ctx, `SELECT fence_generation, purge_state
			FROM log_retention_policy_resources WHERE dataset = $1 FOR UPDATE`, job.Scope.Table).
			Scan(&fenceGeneration, &purgeState); err != nil {
			if err == pgx.ErrNoRows {
				return fmt.Errorf("retention_purge_fence_changed")
			}
			return fmt.Errorf("load retention fence: %w", err)
		}
		switch purgeState {
		case "idle", "published":
			if job.FenceGeneration != nil {
				return fmt.Errorf("retention_purge_fence_changed")
			}
			// Validate the sealed intent while the resource is still outside
			// purge.  The validation must precede the state transition so a
			// stale preflight cannot make reads unavailable.
			if err := s.validateManualPreflightBeforeFence(ctx, tx, *job); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, `UPDATE log_retention_policy_resources SET
				purge_state = 'running', fence_generation = fence_generation + 1, updated_at = now()
				WHERE dataset = $1 AND fence_generation = $2 AND purge_state IN ('idle','published')
				RETURNING fence_generation`, job.Scope.Table, fenceGeneration).Scan(&fenceGeneration); err != nil {
				return fmt.Errorf("acquire retention resource fence: %w", err)
			}
		case "running", "recovery_required":
			// Only the recovery retry of the job that owns the existing fence
			// may reuse it.  A fresh job must never attach to another purge.
			if job.FenceGeneration == nil || *job.FenceGeneration != fenceGeneration || (job.Scope.DeleteAll && job.PurgeToTime == nil) {
				return fmt.Errorf("retention_purge_fence_changed")
			}
		default:
			return fmt.Errorf("retention_purge_fence_changed")
		}
		if job.Scope.DeleteAll && job.PurgeToTime == nil {
			frozen := s.now().UTC()
			job.PurgeToTime = &frozen
			if _, err := tx.Exec(ctx, insertJobEvent, job.ID, "purge_to_time_frozen", "delete-all purge_to_time frozen at execution fence", 0); err != nil {
				return err
			}
		}
		tag, err := tx.Exec(ctx, `UPDATE management_jobs SET
			fence_generation = $2, purge_to_time = $3, purge_state = 'running',
			stage = 'purge_running', visibility_state = 'purge_unavailable', last_heartbeat_at = now(), updated_at = now()
			WHERE id = $1 AND state = 'running' AND locked_by = $4 AND NOT cancel_requested
			  AND (fence_generation IS NULL OR fence_generation = $2)`, job.ID, fenceGeneration, job.PurgeToTime, s.workerID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("retention_purge_fence_changed")
		}
		job.FenceGeneration = &fenceGeneration
		_, err = tx.Exec(ctx, insertJobEvent, job.ID, "purge_started", "manual coordinated purge started", 0)
		return err
	})
}

func (s *Store) processManualRetentionPurge(ctx context.Context, job retentionJobRow) error {
	if job.Scope.Table == "" {
		return s.failRetentionJob(ctx, job, "retention_scope_invalid", "manual purge job has no table scope")
	}
	if err := s.acquireManualRetentionFence(ctx, &job); err != nil {
		if errors.Is(err, errManualPreflightStale) {
			return s.failManualPreflightBeforeExecution(ctx, job)
		}
		return s.failRetentionJob(ctx, job, "purge_fence_unavailable", "retention resource fence failed")
	}
	if job.Scope.DeleteAll {
		job.Scope.Cutoff = job.PurgeToTime
	}
	if job.Scope.Cutoff == nil || job.Scope.Cutoff.After(s.now().UTC()) {
		return s.failRetentionJob(ctx, job, "retention_cutoff_invalid", "manual purge cutoff is missing or in the future")
	}
	return s.reclaimAndPublish(ctx, job)
}

func (s *Store) publishManualRetention(ctx context.Context, tx pgx.Tx, job retentionJobRow) error {
	purgeToTime := job.Scope.Cutoff
	var epoch int64
	var floor time.Time
	if job.FenceGeneration == nil {
		return fmt.Errorf("publish revocation fence generation unavailable")
	}
	if err := tx.QueryRow(ctx, `UPDATE log_retention_policy_resources SET
		retention_revocation_epoch = retention_revocation_epoch + 1,
			purge_state = 'published', published_retention_floor = CASE
				WHEN published_retention_floor IS NULL OR published_retention_floor < $2 THEN $2
				ELSE published_retention_floor END,
			fence_generation = fence_generation + 1, updated_at = now()
		WHERE dataset = $1 AND purge_state IN ('running','recovery_required') AND fence_generation = $3
		RETURNING retention_revocation_epoch, published_retention_floor`, job.Scope.Table, purgeToTime, job.FenceGeneration).Scan(&epoch, &floor); err != nil {
		return fmt.Errorf("publish revocation epoch: %w", err)
	}
	if err := s.publishRetentionCoverage(ctx, tx, job.Scope.Table); err != nil {
		return err
	}
	resultJSON := mustJSON(map[string]any{
		"published_epoch":    fmt.Sprintf("%d", epoch),
		"published_floor":    floor.UTC().Format(time.RFC3339Nano),
		"last_checkpoint_at": s.now().UTC().Format(time.RFC3339),
	})
	tag, err := tx.Exec(ctx, `UPDATE management_jobs SET
		state = 'succeeded', terminal_disposition = 'completed', stage = 'finished', error_code = NULL, error_message = NULL,
		purge_state = 'published', visibility_state = 'revoked',
		progress_json = COALESCE(progress_json, '{}'::jsonb) || $2::jsonb,
		finished_at = now(), locked_by = NULL, locked_until = NULL, last_heartbeat_at = now(), updated_at = now()
		WHERE id = $1 AND state = 'running'`, job.ID, resultJSON)
	if err != nil {
		return fmt.Errorf("complete manual purge: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("manual purge job is no longer running")
	}
	_, err = tx.Exec(ctx, insertJobEvent, job.ID, "purge_published", "manual purge published revocation epoch and coverage", 0)
	return err
}

// A failed worker may requeue unstarted work, but only the holder of a
// manual purge fence can transfer that fence to a recovery attempt.
func (s *Store) failRetentionJob(ctx context.Context, job retentionJobRow, code string, message string) error {
	cancelled := false
	err := pgxutil.InTx(ctx, s.pool, "retention_record_failure", func(tx pgx.Tx) error {
		if err := auditdomain.AcquireAffectedWriterAdmission(ctx, tx); err != nil {
			return err
		}
		if job.ContractVersion == 2 && job.Origin != nil && *job.Origin == "manual" {
			recovering, err := s.recordManualRecovery(ctx, tx, job, code, message)
			if err != nil || recovering {
				return err
			}
		}

		// Record a cancellation that won before reclaim rather than making
		// its job runnable again. A late worker cannot overwrite its successor.
		err := tx.QueryRow(ctx, `UPDATE management_jobs SET
			attempt_count = CASE WHEN cancel_requested THEN attempt_count ELSE LEAST(attempt_count + 1, max_attempts) END,
			state = CASE WHEN cancel_requested THEN 'cancelled' WHEN attempt_count + 1 >= max_attempts THEN 'failed' ELSE 'queued' END,
			stage = CASE WHEN cancel_requested OR attempt_count + 1 >= max_attempts THEN 'finished' ELSE 'queued' END,
			terminal_disposition = CASE WHEN cancel_requested THEN 'cancelled' WHEN attempt_count + 1 >= max_attempts THEN 'failed' END,
			error_code = CASE WHEN NOT cancel_requested THEN $2 END,
			error_message = CASE WHEN NOT cancel_requested THEN $3 END,
			next_attempt_at = CASE WHEN cancel_requested OR attempt_count + 1 >= max_attempts THEN next_attempt_at ELSE now() + interval '5 seconds' END,
			finished_at = CASE WHEN cancel_requested OR attempt_count + 1 >= max_attempts THEN now() END,
			locked_by = NULL, locked_until = NULL, updated_at = now()
			WHERE id = $1 AND state IN ('running','cancel_requested') AND locked_by = $4
			RETURNING cancel_requested`, job.ID, code, message, s.workerID).Scan(&cancelled)
		if err != nil {
			return err
		}
		if cancelled {
			_, err = tx.Exec(ctx, insertJobEvent, job.ID, "cancelled", "automatic retention cancellation at checkpoint", 0)
		} else {
			_, err = tx.Exec(ctx, insertJobEvent, job.ID, "failed", message, 0)
		}
		return err
	})
	if err != nil {
		return fmt.Errorf("%s: %w", message, err)
	}
	if cancelled {
		return nil
	}
	return errors.New(message)
}

func (s *Store) recordManualRecovery(ctx context.Context, tx pgx.Tx, job retentionJobRow, code, message string) (bool, error) {
	var fence int64
	var state string
	if err := tx.QueryRow(ctx, `SELECT fence_generation, purge_state FROM log_retention_policy_resources
		WHERE dataset = $1 FOR UPDATE`, job.Scope.Table).Scan(&fence, &state); err != nil {
		return false, err
	}
	if state != "running" && state != "recovery_required" {
		return false, nil
	}
	nextFence := fence
	if state == "running" {
		nextFence++
	}
	tag, err := tx.Exec(ctx, `UPDATE management_jobs SET fence_generation = $2, purge_state = 'recovery_required',
		error_code = $3, error_message = $4, stage = 'publishing_epoch_coverage',
		locked_by = NULL, locked_until = NULL, last_heartbeat_at = now(), updated_at = now()
		WHERE id = $1 AND state = 'running' AND locked_by = $5 AND fence_generation = $6`,
		job.ID, nextFence, code, message, s.workerID, fence)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() != 1 {
		return false, fmt.Errorf("manual retention recovery lost its fence")
	}
	if _, err := tx.Exec(ctx, `UPDATE log_retention_policy_resources SET
		purge_state = 'recovery_required', fence_generation = $2, updated_at = now()
		WHERE dataset = $1`, job.Scope.Table, nextFence); err != nil {
		return false, err
	}
	if job.Scope.Table == "audit_logs" {
		if err := auditdomain.MarkAuditRetentionBlocked(ctx, tx, s.now().UTC()); err != nil {
			return false, err
		}
	}
	_, err = tx.Exec(ctx, insertJobEvent, job.ID, "recovery_required", message, 0)
	return true, err
}

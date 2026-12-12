package managementjobs

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/coachpo/prism/backend/internal/pgxutil"
)

func (s *Store) processAutomaticRetentionJob(ctx context.Context, job retentionJobRow) error {
	if job.Scope.Table == "" || job.Scope.Cutoff == nil {
		return s.failRetentionJob(ctx, job, "retention_scope_invalid", "automatic retention job has no table or cutoff")
	}
	ready, err := s.bindAutomaticRetention(ctx, &job)
	if err != nil {
		return s.failRetentionJob(ctx, job, "retention_resource_unavailable", "automatic retention admission failed")
	}
	if !ready {
		return nil
	}
	return s.reclaimAndPublish(ctx, job)
}

// A daily advance under the same policy does not revoke a narrower, already
// protected cutoff. Never carry work through a policy edit, even if its new
// cutoff would happen to contain the old one.
func (job retentionJobRow) matchesScheduledPolicy(revision, generation int64, cutoff *time.Time) bool {
	if job.PolicyRevision == nil || *job.PolicyRevision != revision || job.PolicyGeneration == nil || cutoff == nil {
		return false
	}
	if *job.PolicyGeneration == generation {
		return job.Scope.Cutoff.Equal(*cutoff)
	}
	return job.Scope.Table != "audit_logs" && *job.PolicyGeneration < generation && job.Scope.Cutoff.Before(*cutoff)
}

func (s *Store) bindAutomaticRetention(ctx context.Context, job *retentionJobRow) (bool, error) {
	return pgxutil.InTxValue(ctx, s.pool, "retention_scheduled_admission", func(tx pgx.Tx) (bool, error) {
		var revision, generation, fence int64
		var cutoff *time.Time
		var purgeState string
		if err := tx.QueryRow(ctx, `SELECT settings_revision, policy_generation, fence_generation, configured_logical_cutoff, purge_state
			FROM log_retention_policy_resources WHERE dataset = $1 FOR UPDATE`, job.Scope.Table).
			Scan(&revision, &generation, &fence, &cutoff, &purgeState); err != nil {
			return false, err
		}
		// A cancellation may arrive after claim and before this admission.
		// Resolve it here, without waiting for the worker lease to expire.
		var cancelRequested bool
		err := tx.QueryRow(ctx, `SELECT cancel_requested FROM management_jobs
			WHERE id = $1 AND state IN ('running','cancel_requested') AND locked_by = $2 FOR UPDATE`,
			job.ID, s.workerID).Scan(&cancelRequested)
		if err == pgx.ErrNoRows {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if cancelRequested || !job.matchesScheduledPolicy(revision, generation, cutoff) {
			if _, err := tx.Exec(ctx, `UPDATE management_jobs SET
				state = 'cancelled', terminal_disposition = 'cancelled', stage = 'finished',
				finished_at = now(), locked_by = NULL, locked_until = NULL, updated_at = now()
				WHERE id = $1`, job.ID); err != nil {
				return false, err
			}
			_, err := tx.Exec(ctx, insertJobEvent, job.ID, "cancelled", "automatic retention cancelled before reclaim", 0)
			return false, err
		}
		reserved, err := manualRetentionReserved(ctx, tx, job.Scope.Table)
		if err != nil {
			return false, err
		}
		if reserved || purgeState == "running" || purgeState == "recovery_required" {
			_, err = tx.Exec(ctx, `UPDATE management_jobs SET state = 'queued', stage = 'waiting_for_resource',
				next_attempt_at = now() + interval '5 seconds', locked_by = NULL, locked_until = NULL, updated_at = now()
				WHERE id = $1 AND state = 'running' AND locked_by = $2 AND NOT cancel_requested`, job.ID, s.workerID)
			return false, err
		}
		if deadline := observeProtectionDeadline(job.RequestedAt); job.Scope.Table != "audit_logs" && s.now().UTC().Before(deadline) {
			_, err = tx.Exec(ctx, `UPDATE management_jobs SET state = 'queued', stage = 'waiting_for_protection',
				next_attempt_at = $3, locked_by = NULL, locked_until = NULL, updated_at = now()
				WHERE id = $1 AND state = 'running' AND locked_by = $2 AND NOT cancel_requested`, job.ID, s.workerID, deadline)
			return false, err
		}

		// Pin this execution to the current resource. The original job's
		// creation generation, requested_at and scope stay immutable in storage.
		tag, err := tx.Exec(ctx, `UPDATE management_jobs SET fence_generation = $3,
			stage = 'planning_physical_reclaim', last_heartbeat_at = now(), updated_at = now()
			WHERE id = $1 AND state = 'running' AND locked_by = $2 AND NOT cancel_requested`, job.ID, s.workerID, fence)
		if err != nil || tag.RowsAffected() == 0 {
			return false, err
		}
		job.PolicyGeneration, job.FenceGeneration = &generation, &fence
		return true, nil
	})
}

func (s *Store) publishScheduledRetention(ctx context.Context, tx pgx.Tx, job retentionJobRow) error {
	cutoff := *job.Scope.Cutoff
	var floor time.Time
	if err := tx.QueryRow(ctx, `UPDATE log_retention_policy_resources SET
		published_retention_floor = GREATEST(published_retention_floor, $2),
		fence_generation = fence_generation + CASE
			WHEN published_retention_floor IS NULL OR published_retention_floor < $2 THEN 1 ELSE 0 END,
		updated_at = now()
		WHERE dataset = $1 AND policy_generation = $3 AND fence_generation = $4 AND configured_logical_cutoff >= $2
		RETURNING published_retention_floor`,
		job.Scope.Table, cutoff, job.PolicyGeneration, job.FenceGeneration).Scan(&floor); err != nil {
		return fmt.Errorf("publish retention floor: %w", err)
	}
	if err := s.publishRetentionCoverage(ctx, tx, job.Scope.Table); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE management_jobs SET
		state = 'succeeded', terminal_disposition = 'completed', error_code = NULL, error_message = NULL,
		stage = 'finished', visibility_state = 'scheduled_cutoff_active',
		progress_json = COALESCE(progress_json, '{}'::jsonb) || $2::jsonb,
		finished_at = now(), locked_by = NULL, locked_until = NULL, last_heartbeat_at = now(), updated_at = now()
		WHERE id = $1`, job.ID, mustJSON(map[string]string{"published_floor": floor.UTC().Format(time.RFC3339Nano)})); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, insertJobEvent, job.ID, "succeeded", "log retention job succeeded", 0)
	return err
}

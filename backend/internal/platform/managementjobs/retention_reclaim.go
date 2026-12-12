package managementjobs

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	auditdomain "github.com/coachpo/prism/backend/internal/domain/audit"
	statsdomain "github.com/coachpo/prism/backend/internal/domain/stats"
	"github.com/coachpo/prism/backend/internal/pgxutil"
)

// The durable claim and, for manual work, the frozen purge fence precede
// this transaction. No reader may see a committed partition drop without its
// progress, coverage and terminal outcome. PostgreSQL VACUUM runs after commit.
func (s *Store) reclaimAndPublish(ctx context.Context, job retentionJobRow) error {
	if s.logRetention == nil {
		return s.failRetentionJob(ctx, job, "retention_store_missing", "log retention store is required")
	}
	var vacuum string
	code, message := "retention_resource_unavailable", "retention resource fence failed"
	err := pgxutil.InTx(ctx, s.pool, "retention_reclaim", func(tx pgx.Tx) error {
		if err := auditdomain.AcquireAffectedWriterAdmission(ctx, tx); err != nil {
			return err
		}
		if err := s.lockRetentionResourceForJob(ctx, tx, job); err != nil {
			return err
		}
		if job.Scope.Table == "audit_logs" {
			code, message = "audit_purge_prepare_failed", "prepare coordinated audit purge failed"
			if err := s.prepareAuditPurgeUnderFence(ctx, tx, job, *job.Scope.Cutoff); err != nil {
				return err
			}
		}

		code, message = "partition_drop_failed", "drop expired partitions failed"
		if err := s.reclaimExpiredPartitions(ctx, tx, job); err != nil {
			return err
		}
		code, message = "boundary_delete_failed", "boundary row delete failed"
		boundary, err := s.reclaimBoundary(ctx, tx, job)
		if err != nil {
			return err
		}
		vacuum = boundary
		if *job.Origin == "automatic" {
			code, message = "floor_publish_failed", "publish retention floor failed"
			return s.publishScheduledRetention(ctx, tx, job)
		}
		code, message = "revocation_publish_failed", "publish revocation epoch failed"
		return s.publishManualRetention(ctx, tx, job)
	})
	if err != nil {
		return s.failRetentionJob(ctx, job, code, message)
	}
	if vacuum != "" {
		if err := s.logRetention.VacuumAnalyzePartition(ctx, job.Scope.Table, vacuum); err != nil {
			_ = s.appendEvent(ctx, job.ID, "vacuum_retry", "vacuum boundary partition failed", 0)
		}
	}
	return nil
}

// Lock the dataset before the job, matching the policy and reservation writers.
// Holding both locks through publication closes cancellation and lease races.
func (s *Store) lockRetentionResourceForJob(ctx context.Context, tx pgx.Tx, job retentionJobRow) error {
	var generation, fence int64
	var cutoff *time.Time
	var purgeState string
	if err := tx.QueryRow(ctx, `SELECT policy_generation, fence_generation, configured_logical_cutoff, purge_state
		FROM log_retention_policy_resources WHERE dataset = $1 FOR UPDATE`, job.Scope.Table).
		Scan(&generation, &fence, &cutoff, &purgeState); err != nil {
		return fmt.Errorf("lock retention resource %s: %w", job.Scope.Table, err)
	}
	if job.FenceGeneration == nil || fence != *job.FenceGeneration {
		return fmt.Errorf("retention_purge_fence_changed")
	}
	manualFence := purgeState == "running" || purgeState == "recovery_required"
	if *job.Origin == "automatic" {
		if manualFence || job.PolicyGeneration == nil || generation != *job.PolicyGeneration ||
			cutoff == nil || cutoff.Before(*job.Scope.Cutoff) {
			return fmt.Errorf("retention_resource_generation_changed")
		}
	} else if !manualFence {
		return fmt.Errorf("retention_purge_fence_changed")
	}
	var active bool
	if err := tx.QueryRow(ctx, `SELECT state = 'running' AND NOT cancel_requested AND locked_by IS NOT DISTINCT FROM $2
		FROM management_jobs WHERE id = $1 FOR UPDATE`, job.ID, s.workerID).Scan(&active); err != nil {
		return err
	}
	if !active {
		return fmt.Errorf("retention job is no longer active")
	}
	return nil
}

func (s *Store) reclaimExpiredPartitions(ctx context.Context, tx pgx.Tx, job retentionJobRow) error {
	if _, err := tx.Exec(ctx, insertJobEvent, job.ID, "before_partition_drop", "checkpointed before dropping expired partitions", 0); err != nil {
		return err
	}
	dropped, err := s.logRetention.DropExpiredPartitionsTx(ctx, tx, job.Scope.Table, *job.Scope.Cutoff)
	if err != nil || len(dropped) == 0 {
		return err
	}
	names := make([]string, 0, len(dropped))
	for _, partition := range dropped {
		names = append(names, partition.PartitionName)
	}
	if _, err := tx.Exec(ctx, `UPDATE management_jobs SET
		dropped_partition_count = $2, dropped_partition_count_accuracy = 'exact',
		progress_json = COALESCE(progress_json, '{}'::jsonb) || $3::jsonb
		WHERE id = $1`, job.ID, len(names), mustJSON(map[string]any{"dropped_partitions": names})); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, insertJobEvent, job.ID, "partitions_dropped", "dropped expired partitions", 0)
	return err
}

func (s *Store) reclaimBoundary(ctx context.Context, tx pgx.Tx, job retentionJobRow) (string, error) {
	if _, err := tx.Exec(ctx, insertJobEvent, job.ID, "before_boundary_delete", "checkpointed before deleting boundary rows", 0); err != nil {
		return "", err
	}
	cutoff := *job.Scope.Cutoff
	boundary, ok, err := s.logRetention.BoundaryPartitionForCutoffTx(ctx, tx, job.Scope.Table, cutoff)
	if err != nil || !ok {
		return "", err
	}
	deleted, err := s.logRetention.DeleteBoundaryRowsTx(ctx, tx, job.Scope.Table, cutoff)
	if err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `UPDATE management_jobs SET boundary_rows_deleted = boundary_rows_deleted + $2,
		batches_completed = batches_completed + 1 WHERE id = $1`, job.ID, deleted); err != nil {
		return "", err
	}
	_, err = tx.Exec(ctx, insertJobEvent, job.ID, "boundary_rows_deleted", "deleted boundary rows", deleted)
	return boundary.PartitionName, err
}

func (s *Store) publishRetentionCoverage(ctx context.Context, tx pgx.Tx, dataset string) error {
	now := s.now().UTC()
	source, err := statsdomain.LoadRetentionSourceProjection(ctx, tx, dataset, now)
	if err != nil {
		return fmt.Errorf("load retention coverage source: %w", err)
	}
	if err := statsdomain.RefreshActualCoverageProjection(ctx, tx, source, now); err != nil {
		return fmt.Errorf("publish retention coverage: %w", err)
	}
	if dataset == "audit_logs" {
		return auditdomain.MarkAuditRetentionReady(ctx, tx, now)
	}
	return nil
}

package managementjobs

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	auditdomain "github.com/coachpo/prism/backend/internal/domain/audit"
)

type auditPurgePreparation struct {
	TombstonesCreated       int64
	StagingItemsTombstoned  int64
	ArtifactsDeleted        int64
	OutboxExtensionsOmitted int64
}

// prepareAuditPurgeUnderFence seals the audit owner boundary before any
// physical delete.  A v2 outbox item may still be needed for request/usage
// materialization, so only its audit extension is omitted; the artifact and
// staging payloads are scrubbed/deleted.  The tombstone trigger then protects
// the same ingress from a late materializer retry.
func (s *Store) prepareAuditPurgeUnderFence(ctx context.Context, tx pgx.Tx, job retentionJobRow, cutoff time.Time) error {
	prepared := auditPurgePreparation{}
	if err := auditdomain.MarkAuditRetentionDraining(ctx, tx, s.now().UTC()); err != nil {
		return err
	}
	var generation int64
	if err := tx.QueryRow(ctx, `SELECT policy_generation
		FROM log_retention_policy_resources WHERE dataset = 'audit_logs' FOR UPDATE`).Scan(&generation); err != nil {
		return fmt.Errorf("lock audit retention generation: %w", err)
	}
	tombstones, err := tx.Exec(ctx, `INSERT INTO audit_retention_tombstones (
		profile_id, ingress_request_id, cutoff, retention_generation, reason, created_at
	)
	SELECT candidates.profile_id, candidates.ingress_request_id, $1, $2, $3, now()
	FROM (
		SELECT DISTINCT profile_id, ingress_request_id
		FROM audit_logs
			WHERE ingress_request_id IS NOT NULL AND created_at < $1
		UNION
		SELECT DISTINCT profile_id, ingress_request_id
		FROM runtime_telemetry_artifacts
		WHERE ingress_request_id IS NOT NULL
			  AND COALESCE(audit_component_created_at, created_at) < $1
		UNION
		SELECT DISTINCT profile_id, ingress_request_id
		FROM audit_artifact_staging
			WHERE ingress_request_id IS NOT NULL AND created_at < $1
		UNION
		SELECT DISTINCT profile_id, ingress_request_id
		FROM runtime_telemetry_outbox
			WHERE ingress_request_id IS NOT NULL AND created_at < $1
	) AS candidates
	ON CONFLICT (profile_id, ingress_request_id, cutoff, retention_generation) DO NOTHING`,
		cutoff.UTC(), generation, auditPurgeReason(job))
	if err != nil {
		return fmt.Errorf("record audit retention tombstones: %w", err)
	}
	prepared.TombstonesCreated = tombstones.RowsAffected()

	staging, err := tx.Exec(ctx, `UPDATE audit_artifact_staging AS staging SET
		state = 'tombstoned', payload = '{}'::jsonb,
		last_safe_error_code = 'audit_retention_tombstoned', updated_at = now()
		WHERE staging.created_at < $1
		  AND EXISTS (
			SELECT 1 FROM audit_retention_tombstones AS tombstone
			WHERE tombstone.profile_id = staging.profile_id
			  AND tombstone.ingress_request_id = staging.ingress_request_id
			  AND staging.created_at < tombstone.cutoff
		  )
		  AND staging.state <> 'tombstoned'`, cutoff.UTC())
	if err != nil {
		return fmt.Errorf("tombstone audit staging: %w", err)
	}
	prepared.StagingItemsTombstoned = staging.RowsAffected()

	artifacts, err := tx.Exec(ctx, `DELETE FROM runtime_telemetry_artifacts AS artifact
			WHERE COALESCE(artifact.audit_component_created_at, artifact.created_at) < $1
		  AND EXISTS (
			SELECT 1 FROM audit_retention_tombstones AS tombstone
			WHERE tombstone.profile_id = artifact.profile_id
			  AND tombstone.ingress_request_id = artifact.ingress_request_id
			  AND COALESCE(artifact.audit_component_created_at, artifact.created_at) < tombstone.cutoff
		  )`, cutoff.UTC())
	if err != nil {
		return fmt.Errorf("delete audit artifacts: %w", err)
	}
	prepared.ArtifactsDeleted = artifacts.RowsAffected()

	outbox, err := tx.Exec(ctx, `UPDATE runtime_telemetry_outbox AS outbox SET
		audit_extension_payload = NULL, extension_state = 'omitted'
			WHERE outbox.schema_version = 2 AND outbox.created_at < $1
		  AND EXISTS (
			SELECT 1 FROM audit_retention_tombstones AS tombstone
			WHERE tombstone.profile_id = outbox.profile_id
			  AND tombstone.ingress_request_id = outbox.ingress_request_id
			  AND outbox.created_at < tombstone.cutoff
		  )
		  AND outbox.extension_state <> 'omitted'`, cutoff.UTC())
	if err != nil {
		return fmt.Errorf("omit audit outbox extensions: %w", err)
	}
	prepared.OutboxExtensionsOmitted = outbox.RowsAffected()
	count := prepared.StagingItemsTombstoned + prepared.ArtifactsDeleted + prepared.OutboxExtensionsOmitted
	if _, err := tx.Exec(ctx, `UPDATE management_jobs SET
		stage = 'cleaning_rollup_and_staging', staged_items_tombstoned = $2,
		progress_json = COALESCE(progress_json, '{}'::jsonb) || $3::jsonb,
		last_heartbeat_at = now(), updated_at = now() WHERE id = $1`, job.ID, count,
		mustJSON(map[string]any{
			"audit_tombstones_created":        prepared.TombstonesCreated,
			"audit_staging_tombstoned":        prepared.StagingItemsTombstoned,
			"audit_artifacts_deleted":         prepared.ArtifactsDeleted,
			"audit_outbox_extensions_omitted": prepared.OutboxExtensionsOmitted,
		})); err != nil {
		return fmt.Errorf("checkpoint coordinated audit purge: %w", err)
	}
	_, err = tx.Exec(ctx, insertJobEvent, job.ID, "audit_purge_prepared", "audit rows and materializer evidence fenced", count)
	return err
}

func auditPurgeReason(job retentionJobRow) string {
	if job.Origin != nil && *job.Origin == "manual" {
		return "manual_retention_purge"
	}
	return "scheduled_retention_purge"
}

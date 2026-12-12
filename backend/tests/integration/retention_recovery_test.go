package integrationtest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/coachpo/prism/backend/internal/pgxutil"
	"github.com/coachpo/prism/backend/internal/platform/managementjobs"
)

func TestScheduledAuditReclaimRollsBackWithPublication(t *testing.T) {
	ctx := t.Context()
	store, pool, profileID := phase7JobStore(t, ctx, "audit_publish_rollback")
	defer pool.Close()
	expired := task9UTCDay(phase7Now).AddDate(0, 0, -3)
	phase7InsertAuditLog(t, ctx, pool, profileID, 111, expired)
	if _, err := pool.Exec(ctx, "UPDATE log_retention_settings SET audit_logs_retention_days = 2"); err != nil {
		t.Fatal(err)
	}
	if err := store.PlanScheduledRetention(ctx); err != nil {
		t.Fatal(err)
	}
	// Fail only the terminal transaction, after all its statements ran.
	injected := false
	fault := pgxutil.WithBeforeCommitHook(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if injected {
			return nil
		}
		if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM management_jobs WHERE state = 'succeeded')").Scan(&injected); err != nil {
			return err
		}
		if injected {
			return errors.New("publication interrupted")
		}
		return nil
	})
	if err := store.ProcessDue(fault); err == nil || !injected {
		t.Fatalf("expected publication failure, got %v", err)
	}
	var reader, materializer string
	if err := pool.QueryRow(ctx, "SELECT reader_fence_state, materializer_state FROM audit_retention_fence_projections WHERE id = 1").Scan(&reader, &materializer); err != nil {
		t.Fatal(err)
	}
	if reader != "clear" || materializer != "ready" {
		t.Errorf("failed publication stranded audit reads: %s/%s", reader, materializer)
	}
	task9AssertChildRows(t, ctx, pool, "audit_logs", expired, 1)
	if _, err := pool.Exec(ctx, "UPDATE management_jobs SET next_attempt_at = now() WHERE state = 'queued'"); err != nil {
		t.Fatal(err)
	}
	if err := store.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	task9AssertPartitionDropped(t, ctx, pool, "audit_logs", task9PartitionName("audit_logs", expired))
	page, err := store.ListGlobalRetentionJobsDTO(ctx, "automatic", []string{"succeeded"}, 1, nil)
	if err != nil || len(page.Items) != 1 || len(page.Items[0].Progress.DroppedPartitionNamesPreview) != 1 {
		t.Fatalf("retry must retain the dropped partition evidence: %+v, %v", page, err)
	}
	detail, err := store.GetGlobalRetentionJobDetailDTO(ctx, page.Items[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	cutoff := task9UTCDay(phase7Now).AddDate(0, 0, -2).Format(time.RFC3339)
	if detail.TerminalResult == nil || detail.TerminalResult.PublishedFloor == nil || *detail.TerminalResult.PublishedFloor != cutoff {
		t.Errorf("missing published floor %s in terminal result: %+v", cutoff, detail.TerminalResult)
	}
	var published, dropped int
	for _, entry := range detail.Checkpoints.Items {
		if entry.Kind == "coverage_published" {
			published++
		}
		if entry.Kind == "partition_dropped" && entry.DroppedPartitionDelta == "1" {
			dropped++
		}
		if entry.BoundaryRowsDelta != "0" {
			t.Errorf("audit preparation or partition drop counted as boundary rows: %+v", entry)
		}
	}
	if published != 1 || dropped != 1 {
		t.Fatalf("expected one publication and one dropped partition, got %d and %d", published, dropped)
	}
}

func TestScheduledRetentionCancelledLeaseExpiresBeforeReclaim(t *testing.T) {
	for _, stage := range []string{"planning_physical_reclaim", "dropping_partitions", "deleting_boundary_rows"} {
		t.Run(stage, func(t *testing.T) {
			checkScheduledCancellationAfterLeaseLoss(t, stage)
		})
	}
}

func checkScheduledCancellationAfterLeaseLoss(t *testing.T, stage string) {
	t.Helper()
	ctx := t.Context()
	store, pool, baseDay, now := scheduledRequestLogs(t, "cancelled_"+stage)
	if err := store.PlanScheduledRetention(ctx); err != nil {
		t.Fatal(err)
	}
	var id string
	if err := pool.QueryRow(ctx, `UPDATE management_jobs SET state = 'running', stage = $1,
		started_at = now(), locked_by = 'stopped', locked_until = now() - interval '1 minute'
		WHERE origin = 'automatic' AND resource_key = 'request_logs' RETURNING id`, stage).Scan(&id); err != nil {
		t.Fatal(err)
	}
	result, _, err := store.CancelGlobalRetentionJobDTO(ctx, id, "cancel-stopped-worker")
	if err != nil || result.State != "cancel_requested" {
		t.Fatalf("expected cancellation request, got %s: %v", result.State, err)
	}
	*now = now.Add(48 * time.Hour)
	if err := store.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	detail, err := store.GetGlobalRetentionJobDetailDTO(ctx, id)
	if err != nil || detail.Job.State != "cancelled" || detail.TerminalResult == nil || detail.TerminalResult.Kind != "cancelled" {
		t.Fatalf("stale worker blocked cancellation: %s, %v", detail.Job.State, err)
	}
	if scope := detail.TerminalResult.CancellationScope; scope == nil || *scope != "automatic_remaining_steps_only" {
		t.Fatal("cancellation implied the stopped worker had not started")
	}
	if _, err := store.CreateManualRetentionJob(ctx, "request_logs", &baseDay, false, "after-cancellation"); err != nil {
		t.Fatalf("cancelled automatic job still reserves the dataset: %v", err)
	}
	task9AssertChildRows(t, ctx, pool, "request_logs", baseDay, 1)
}

func TestScheduledAuditRetentionExpiredCancellationPreservesFence(t *testing.T) {
	ctx := t.Context()
	store, pool, _ := phase7JobStore(t, ctx, "cancel_draining_audit")
	defer pool.Close()
	if _, err := pool.Exec(ctx, "UPDATE log_retention_settings SET audit_logs_retention_days = 2"); err != nil {
		t.Fatal(err)
	}
	if err := store.PlanScheduledRetention(ctx); err != nil {
		t.Fatal(err)
	}
	// Older workers could leave a committed audit fence and partial progress.
	if _, err := pool.Exec(ctx, `UPDATE audit_retention_fence_projections
		SET reader_fence_state = 'waiting_for_readers', materializer_state = 'draining';
		UPDATE management_jobs SET state = 'cancel_requested', cancel_requested = true, started_at = now(),
		stage = 'cleaning_rollup_and_staging', locked_until = now() - interval '1 minute', staged_items_tombstoned = 3
		WHERE origin = 'automatic' AND resource_key = 'audit_logs'`); err != nil {
		t.Fatal(err)
	}
	if err := store.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	page, err := store.ListGlobalRetentionJobsDTO(ctx, "automatic", []string{"cancelled"}, 10, nil)
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("audit job cancellation stranded: %+v, %v", page, err)
	}
	if count := page.Items[0].Progress.StagedItemsTombstoned; count == nil || *count != "3" {
		t.Fatal("cancellation lost irreversible progress")
	}
	var reader, materializer string
	if err := pool.QueryRow(ctx, "SELECT reader_fence_state, materializer_state FROM audit_retention_fence_projections WHERE id = 1").Scan(&reader, &materializer); err != nil {
		t.Fatal(err)
	}
	if reader != "waiting_for_readers" || materializer != "draining" {
		t.Errorf("cancellation reopened audit evidence: %s/%s", reader, materializer)
	}
}

func TestScheduledRetentionCancellationAtClaim(t *testing.T) {
	ctx := t.Context()
	store, pool, baseDay, now := scheduledRequestLogs(t, "cancel_at_claim")
	if err := store.PlanScheduledRetention(ctx); err != nil {
		t.Fatal(err)
	}
	*now = now.Add(48 * time.Hour)
	// Deliver an already persisted cancellation to a worker holding its
	// original claim. No second poll or expired lease should be necessary.
	injected := false
	atClaim := pgxutil.WithBeforeCommitHook(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if injected {
			return nil
		}
		tag, err := tx.Exec(ctx, `UPDATE management_jobs SET state = 'cancel_requested', cancel_requested = true
			WHERE state = 'running' AND resource_key = 'request_logs' AND locked_by IS NOT NULL`)
		injected = tag.RowsAffected() == 1
		return err
	})
	if err := store.ProcessDue(atClaim); err != nil || !injected {
		t.Fatalf("cancel on claim: injected=%t err=%v", injected, err)
	}
	page, err := store.ListGlobalRetentionJobsDTO(ctx, "automatic", []string{"cancelled"}, 10, nil)
	if err != nil || len(page.Items) != 1 || page.Items[0].Progress.Stage != "finished" {
		t.Fatalf("cancellation did not finish in the claiming worker: %+v, %v", page, err)
	}
	task9AssertChildRows(t, ctx, pool, "request_logs", baseDay, 1)
}

func TestManualRetentionReclaimsExpiredPreFenceLease(t *testing.T) {
	ctx := t.Context()
	store, pool, _ := phase7JobStore(t, ctx, "manual_lease_pre_fence")
	defer pool.Close()
	job := phase7CreateLogRetentionJob(t, ctx, store, "pre-fence-crash")
	if _, err := pool.Exec(ctx, `UPDATE management_jobs SET state = 'running', locked_by = 'stopped',
		locked_until = now() - interval '1 minute', started_at = now() WHERE id = $1`, job.ID); err != nil {
		t.Fatal(err)
	}
	if err := store.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	detail, err := store.GetGlobalRetentionJobDetailDTO(ctx, job.ID)
	if err != nil || detail.Job.State != "succeeded" {
		t.Fatalf("manual job stranded after pre-fence lease loss: %s, %v", detail.Job.State, err)
	}
}

func TestManualRetentionResultUsesPublishedFloorNotNarrowerCutoff(t *testing.T) {
	ctx := t.Context()
	store, _, baseDay, _ := scheduledRequestLogs(t, "manual_published_floor")
	floor := baseDay.AddDate(0, 0, 1).Add(654321 * time.Microsecond)
	for _, selection := range []struct {
		id     string
		cutoff time.Time
	}{{"first", floor}, {"narrower", baseDay}} {
		job, err := store.CreateManualRetentionJob(ctx, "request_logs", &selection.cutoff, false, selection.id)
		if err != nil {
			t.Fatal(err)
		}
		if err := store.ProcessDue(ctx); err != nil {
			t.Fatal(err)
		}
		detail, err := store.GetGlobalRetentionJobDetailDTO(ctx, job.ID)
		if detail.Job.Cutoff == nil || *detail.Job.Cutoff != selection.cutoff.Format(time.RFC3339Nano) {
			t.Errorf("job cutoff lost precision: want %v", selection.cutoff)
		}
		if err != nil || detail.TerminalResult == nil || detail.TerminalResult.PublishedFloor == nil ||
			*detail.TerminalResult.PublishedFloor != floor.Format(time.RFC3339Nano) {
			t.Fatalf("published floor after %s must remain %v: %+v, %v", selection.id, floor, detail.TerminalResult, err)
		}
	}
}

func TestManualRetentionMissingFrozenBoundDoesNotStarveOtherDatasets(t *testing.T) {
	ctx := t.Context()
	store, pool, baseDay, now := scheduledRequestLogs(t, "manual_missing_bound")
	broken, err := store.CreateManualRetentionJob(ctx, "request_logs", nil, true, "lost-upper-bound")
	if err != nil {
		t.Fatal(err)
	}
	// Simulate a previous worker that committed the fence before freezing
	// delete-all. Its missing cutoff can never be inferred by a retry.
	if _, err := pool.Exec(ctx, `WITH fenced AS (
		UPDATE log_retention_policy_resources SET purge_state = 'running', fence_generation = fence_generation + 1
		WHERE dataset = 'request_logs' RETURNING fence_generation
	) UPDATE management_jobs SET state = 'running', started_at = now(), purge_state = 'running',
		fence_generation = fenced.fence_generation, locked_until = now() - interval '1 minute'
		FROM fenced WHERE id = $1`, broken.ID); err != nil {
		t.Fatal(err)
	}
	if err := store.ProcessDue(ctx); err == nil {
		t.Fatal("cannot resume delete-all without a frozen upper bound")
	}
	*now = now.Add(time.Hour)
	next, err := store.CreateManualRetentionJob(ctx, "usage_request_events", nil, true, "independent")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ProcessDue(ctx); err != nil {
		t.Fatalf("missing cutoff blocked independent work: %v", err)
	}
	other, err := store.GetGlobalRetentionJobDetailDTO(ctx, next.ID)
	if err != nil || other.Job.State != "succeeded" {
		t.Fatalf("independent dataset: state=%s, err=%v", other.Job.State, err)
	}
	if err := store.ProcessDue(ctx); err != nil {
		t.Fatalf("worker retried without new evidence: %v", err)
	}
	detail, err := store.GetGlobalRetentionJobDetailDTO(ctx, broken.ID)
	if err != nil || detail.Job.Progress.PurgeState != "recovery_required" || detail.Job.PurgeToTime != nil || detail.Job.CancelAllowed {
		t.Fatalf("lost fence or invented cutoff: %+v, %v", detail.Job, err)
	}
	task9AssertChildRows(t, ctx, pool, "request_logs", baseDay, 1)
}

func TestManualRetentionRecoveryYieldsToOtherDueWork(t *testing.T) {
	ctx := t.Context()
	store, pool, _ := phase7JobStore(t, ctx, "manual_publish_fairness")
	defer pool.Close()
	first := phase7CreateLogRetentionJob(t, ctx, store, "failed")
	second, err := store.CreateManualRetentionJob(ctx, "usage_request_events", nil, true, "unrelated")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE management_jobs SET requested_at =
		CASE WHEN id = $1 THEN now() - interval '1 day' ELSE now() - interval '1 minute' END
		WHERE id IN ($1, $2)`, first.ID, second.ID); err != nil {
		t.Fatal(err)
	}
	injected := false
	fault := pgxutil.WithBeforeCommitHook(ctx, func(ctx context.Context, tx pgx.Tx) error {
		var published bool
		if err := tx.QueryRow(ctx, "SELECT state = 'succeeded' FROM management_jobs WHERE id = $1", first.ID).Scan(&published); err != nil {
			return err
		}
		if published {
			injected = true
			return errors.New("publication interrupted")
		}
		return nil
	})
	if err := store.ProcessDue(fault); err == nil || !injected {
		t.Fatalf("expected publication failure: %v", err)
	}
	if err := store.ProcessDue(fault); err != nil {
		t.Fatalf("failed publication starved unrelated work: %v", err)
	}
	detail, err := store.GetGlobalRetentionJobDetailDTO(ctx, second.ID)
	if err != nil || detail.Job.State != "succeeded" {
		t.Fatalf("independent dataset: state=%s, err=%v", detail.Job.State, err)
	}
	if err := store.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	detail, err = store.GetGlobalRetentionJobDetailDTO(ctx, first.ID)
	if err != nil || detail.Job.State != "succeeded" {
		t.Fatalf("recoverable job not retried: state=%s, err=%v", detail.Job.State, err)
	}
}

func TestManualDeleteAllFreezesAtFenceCommit(t *testing.T) {
	ctx := t.Context()
	store, pool, baseDay, now := scheduledRequestLogs(t, "manual_delete_all_clock")
	frozen := baseDay.Add(12*time.Hour + 123456*time.Microsecond)
	*now = frozen
	job, err := store.CreateManualRetentionJob(ctx, "request_logs", nil, true, "freeze-on-acquire")
	if err != nil {
		t.Fatal(err)
	}
	advance := pgxutil.WithBeforeCommitHook(ctx, func(ctx context.Context, tx pgx.Tx) error {
		var phase string
		if err := tx.QueryRow(ctx, "SELECT purge_state FROM log_retention_policy_resources WHERE dataset = 'request_logs'").Scan(&phase); err != nil {
			return err
		}
		if phase == "running" {
			*now = frozen.Add(48 * time.Hour)
		}
		if phase == "published" {
			return errors.New("publication interrupted")
		}
		return nil
	})
	if err := store.ProcessDue(advance); err == nil {
		t.Fatal("expected interrupted publication")
	}
	detail, err := store.GetGlobalRetentionJobDetailDTO(ctx, job.ID)
	if err != nil || detail.Job.PurgeToTime == nil || *detail.Job.PurgeToTime != frozen.Format(time.RFC3339Nano) {
		t.Fatalf("delete-all advanced past the owner fence: want %v, err=%v", frozen, err)
	}
	if detail.Job.Progress.PurgeState != "recovery_required" || detail.Job.CancelAllowed {
		t.Errorf("missing manual recovery state: %s", detail.Job.Progress.PurgeState)
	}
	for _, entry := range detail.Checkpoints.Items {
		if entry.Kind == "coverage_published" {
			t.Errorf("recovery pending but checkpoint reports publication: %s", entry.Sequence)
		}
	}
	task9AssertChildRows(t, ctx, pool, "request_logs", baseDay, 1)
	if err := store.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	detail, err = store.GetGlobalRetentionJobDetailDTO(ctx, job.ID)
	if err != nil || detail.Job.State != "succeeded" || detail.Job.Progress.BoundaryRowsDeleted != "1" || detail.Job.Error != nil {
		t.Fatalf("unexpected recovery result: %+v, %v", detail.Job, err)
	}
	if detail.Job.Progress.BoundaryBatchesCompleted != "1" {
		t.Errorf("expected one committed boundary batch, got %s", detail.Job.Progress.BoundaryBatchesCompleted)
	}
	task9AssertChildRows(t, ctx, pool, "request_logs", baseDay, 0)
	task9AssertChildRows(t, ctx, pool, "request_logs", baseDay.AddDate(0, 0, 1), 2)
}

func TestRetentionCancelOperationCannotClaimAnotherJobConcurrently(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	store, pool, _ := phase7JobStore(t, ctx, "cancel_identity")
	defer pool.Close()
	first := phase7CreateLogRetentionJob(t, ctx, store, "cancel-first")
	second, err := store.CreateManualRetentionJob(ctx, "usage_request_events", nil, true, "cancel-second")
	if err != nil {
		t.Fatal(err)
	}
	conflict := make(chan error, 1)
	overlap := pgxutil.WithBeforeCommitHook(ctx, func(_ context.Context, tx pgx.Tx) error {
		// Hold the winning operation uncommitted until the second transaction
		// is waiting on it. No sleep or ordering assumption about goroutines.
		go func() {
			_, _, err := store.CancelGlobalRetentionJobDTO(ctx, second.ID, "same-intent")
			conflict <- err
		}()
		for {
			var blocked bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_locks
				WHERE NOT granted AND pg_backend_pid() = ANY(pg_blocking_pids(pid)))`).Scan(&blocked); err != nil || blocked {
				return err
			}
		}
	})
	if _, _, err := store.CancelGlobalRetentionJobDTO(overlap, first.ID, "same-intent"); err != nil {
		t.Fatal(err)
	}
	if err := <-conflict; !managementjobs.IsRetentionCancelOperationConflict(err) {
		t.Errorf("expected operation_id_conflict, got %v", err)
	}
	detail, err := store.GetGlobalRetentionJobDetailDTO(ctx, second.ID)
	if err != nil || detail.Job.State != "queued" {
		t.Fatalf("conflicting cancellation affected the other job: %s, %v", detail.Job.State, err)
	}
}

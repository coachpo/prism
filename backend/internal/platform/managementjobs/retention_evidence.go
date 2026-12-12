package managementjobs

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s *Store) checkpointPage(ctx context.Context, tx pgx.Tx, row retentionJobRow, limit int, cursor string) (JobCheckpointPageDTO, error) {
	jobID := row.ID
	if limit <= 0 || limit > maxJobEvidencePageLimit {
		limit = defaultJobEvidencePageLimit
	}
	page := JobCheckpointPageDTO{Items: []JobCheckpointDTO{}, GeneratedAt: s.now().UTC().Format(time.RFC3339)}
	positionID := int64(0)
	upperID := int64(0)
	if strings.TrimSpace(cursor) != "" {
		decoded, ok := s.decodeEvidenceCursor(cursor, "checkpoints", jobID, limit)
		if !ok {
			return page, errInvalidJobsCursor
		}
		positionID = decoded.PositionID
		upperID = decoded.UpperID
	}
	// The upper bound is resolved once, on the first page only: deriving it
	// from MAX(id) OVER () inside the paged query forces the planner to scan
	// the whole job even though LIMIT bounds the page.
	if upperID == 0 {
		var maxEventID sql.NullInt64
		if err := tx.QueryRow(ctx, `SELECT MAX(id) FROM management_job_events WHERE job_id = $1`, jobID).Scan(&maxEventID); err != nil {
			return page, fmt.Errorf("resolve job checkpoint upper bound: %w", err)
		}
		if !maxEventID.Valid {
			return page, nil
		}
		upperID = maxEventID.Int64
	}
	args := []any{jobID}
	where := "job_id = $1"
	if upperID > 0 {
		args = append(args, upperID)
		where += fmt.Sprintf(" AND id <= $%d", len(args))
	}
	if positionID > 0 {
		args = append(args, positionID)
		where += fmt.Sprintf(" AND id > $%d", len(args))
	}
	args = append(args, limit+1)
	rows, err := tx.Query(ctx, `SELECT id, event_type, rows_deleted, created_at
		FROM management_job_events WHERE `+where+` ORDER BY id ASC LIMIT $`+fmt.Sprintf("%d", len(args)), args...)
	if err != nil {
		return page, fmt.Errorf("list job checkpoints: %w", err)
	}
	defer rows.Close()
	type checkpointEvidence struct {
		id          int64
		eventType   string
		rowsDeleted int64
		createdAt   time.Time
	}
	items := make([]checkpointEvidence, 0, limit+1)
	for rows.Next() {
		var eventID int64
		var eventType string
		var rowsDeleted int64
		var createdAt time.Time
		if err := rows.Scan(&eventID, &eventType, &rowsDeleted, &createdAt); err != nil {
			return page, fmt.Errorf("scan job checkpoint: %w", err)
		}
		items = append(items, checkpointEvidence{id: eventID, eventType: eventType, rowsDeleted: rowsDeleted, createdAt: createdAt})
	}
	if err := rows.Err(); err != nil {
		return page, fmt.Errorf("iterate job checkpoints: %w", err)
	}
	if len(items) > limit {
		page.HasMore = true
		items = items[:limit]
	}
	for _, item := range items {
		entry := checkpointFor(row, item.eventType, item.rowsDeleted)
		entry.Sequence = fmt.Sprintf("%d", item.id)
		entry.RecordedAt = item.createdAt.UTC().Format(time.RFC3339)
		page.Items = append(page.Items, entry)
	}
	if page.HasMore && len(items) > 0 {
		encoded := s.encodeEvidenceCursor(evidenceCursorPayload{Version: 2, Kind: "checkpoints", JobID: jobID, Limit: limit, Sort: evidenceCursorSort, UpperID: upperID, PositionID: items[len(items)-1].id})
		page.NextCursor = &encoded
	}
	return page, nil
}

func (s *Store) partitionPage(ctx context.Context, row retentionJobRow, limit int, cursor string) (JobPartitionPageDTO, error) {
	if limit <= 0 || limit > maxJobEvidencePageLimit {
		limit = defaultJobEvidencePageLimit
	}
	page := JobPartitionPageDTO{Items: []JobPartitionEvidenceDTO{}, GeneratedAt: s.now().UTC().Format(time.RFC3339)}
	var progress struct {
		DroppedPartitions []string `json:"dropped_partitions"`
	}
	_ = json.Unmarshal(row.ProgressJSON, &progress)
	evidenceAt := "unknown"
	if row.LastHeartbeatAt != nil {
		evidenceAt = row.LastHeartbeatAt.UTC().Format(time.RFC3339)
	}
	positionID := int64(0)
	upperID := int64(len(progress.DroppedPartitions))
	if strings.TrimSpace(cursor) != "" {
		decoded, ok := s.decodeEvidenceCursor(cursor, "partitions", row.ID, limit)
		if !ok {
			return page, errInvalidJobsCursor
		}
		if decoded.UpperID > 0 && decoded.UpperID < upperID {
			upperID = decoded.UpperID
		}
		positionID = decoded.PositionID
	}
	end := int64(len(progress.DroppedPartitions))
	if upperID > 0 && end > upperID {
		end = upperID
	}
	if positionID < 0 {
		positionID = 0
	}
	for index := positionID; index < end && int64(len(page.Items)) < int64(limit); index++ {
		name := progress.DroppedPartitions[index]
		page.Items = append(page.Items, JobPartitionEvidenceDTO{
			Sequence:            fmt.Sprintf("%d", index+1),
			PartitionName:       name,
			Action:              "dropped",
			EvidenceAt:          evidenceAt,
			BoundaryRowsDeleted: "0",
			DroppedRowsAccuracy: "unavailable",
		})
	}
	if end > positionID+int64(len(page.Items)) {
		page.HasMore = true
	}
	if page.HasMore && len(page.Items) > 0 {
		last := positionID + int64(len(page.Items))
		encoded := s.encodeEvidenceCursor(evidenceCursorPayload{Version: 2, Kind: "partitions", JobID: row.ID, Limit: limit, Sort: evidenceCursorSort, UpperID: upperID, PositionID: last})
		page.NextCursor = &encoded
	}
	return page, nil
}

// A checkpoint records its own effect, not the terminal state of the
// job. In particular a retry, an audit tombstone and a pre-delete
// checkpoint are not publications or deleted boundary rows.
func checkpointFor(row retentionJobRow, event string, rows int64) JobCheckpointDTO {
	entry := JobCheckpointDTO{Stage: "queued", Kind: "unknown", BoundaryRowsDelta: "0", DroppedPartitionDelta: "0"}
	switch event {
	case "created":
		entry.Kind = "claimed"
	case "purge_to_time_frozen":
		entry.Stage, entry.Kind = "acquiring_purge_fence", "purge_state_changed"
	case "purge_started":
		entry.Stage, entry.Kind = "purge_running", "purge_state_changed"
	case "recovery_required":
		entry.Stage, entry.Kind = "publishing_epoch_coverage", "purge_state_changed"
	case "audit_purge_prepared":
		entry.Stage, entry.Kind = "cleaning_rollup_and_staging", "purge_state_changed"
	case "before_partition_drop":
		entry.Stage, entry.Kind = "dropping_partitions", event
	case "partitions_dropped":
		entry.Stage, entry.Kind = "dropping_partitions", "partition_dropped"
		// Current workers commit exactly one aggregate drop event with the
		// partition list. Legacy jobs do not carry exact partition counts.
		if row.ContractVersion == 2 && row.DroppedPartitionCount != nil {
			entry.DroppedPartitionDelta = fmt.Sprintf("%d", *row.DroppedPartitionCount)
		}
	case "before_boundary_delete":
		entry.Stage, entry.Kind = "deleting_boundary_rows", event
	case "boundary_rows_deleted":
		entry.Stage, entry.Kind = "deleting_boundary_rows", "boundary_batch_committed"
		entry.BoundaryRowsDelta = fmt.Sprintf("%d", rows)
	case "purge_published", "succeeded":
		entry.Stage, entry.Kind = "finished", "coverage_published"
	case "failed":
		entry.Kind = event
		if row.State == "failed" {
			entry.Stage = "finished"
		}
	case "superseded", "cancelled", "preflight_stale_before_execution", "vacuum_retry":
		entry.Stage, entry.Kind = "finished", event
	case "finished":
		entry.Stage, entry.Kind = "finished", event
		if row.ContractVersion == 1 {
			entry.BoundaryRowsDelta = fmt.Sprintf("%d", rows)
		}
	}
	return entry
}

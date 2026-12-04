package repo_sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

const (
	defaultStatusEventMaxEvents = 10_000
	defaultStatusEventMaxAge    = 24 * time.Hour
)

// configureStatusEventRetention applies the process configuration to the
// database-backed retention policy used by the status-event triggers.
func configureStatusEventRetention(db *sql.DB) error {
	maxEvents := defaultStatusEventMaxEvents
	if raw := strings.TrimSpace(os.Getenv("NEXUS_EVENT_REPLAY_MAX_EVENTS")); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 {
			return fmt.Errorf("sqlite: configure status event replay: NEXUS_EVENT_REPLAY_MAX_EVENTS must be a positive integer")
		}
		maxEvents = value
	}

	maxAge := defaultStatusEventMaxAge
	if raw := strings.TrimSpace(os.Getenv("NEXUS_EVENT_REPLAY_MAX_AGE")); raw != "" {
		value, err := time.ParseDuration(raw)
		if err != nil || value < time.Millisecond {
			return fmt.Errorf("sqlite: configure status event replay: NEXUS_EVENT_REPLAY_MAX_AGE must be at least 1ms")
		}
		maxAge = value
	}
	tx, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		return fmt.Errorf("sqlite: begin status event retention configuration: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(context.Background(),
		`UPDATE task_status_event_config SET max_events = ?, retention_millis = ? WHERE id = 1`,
		maxEvents, maxAge.Milliseconds()); err != nil {
		return fmt.Errorf("sqlite: configure status event replay retention: %w", err)
	}
	if _, err := tx.ExecContext(context.Background(), `DELETE FROM task_status_events WHERE created_at < ?`,
		time.Now().Add(-maxAge).UnixMilli()); err != nil {
		return fmt.Errorf("sqlite: prune expired task status events: %w", err)
	}
	if _, err := tx.ExecContext(context.Background(),
		`DELETE FROM task_status_events WHERE id NOT IN (
			SELECT id FROM task_status_events ORDER BY id DESC LIMIT ?
		)`, maxEvents); err != nil {
		return fmt.Errorf("sqlite: bound task status event count: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("sqlite: commit status event retention configuration: %w", err)
	}
	return nil
}

// ReplayTaskEvents returns retained task status events after since, in ID order.
// The gap flag is set whenever a newer event has been pruned, including
// non-prefix expiration caused by a clock adjustment.
func (r *Repository) ReplayTaskEvents(ctx context.Context, since int64) (ports.TaskEventReplay, error) {
	var replay ports.TaskEventReplay
	if since < 0 {
		return replay, fmt.Errorf("sqlite: replay task events: cursor must not be negative")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return replay, fmt.Errorf("sqlite: begin replay task events: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var retentionMillis int64
	if err := tx.QueryRowContext(ctx,
		`SELECT retention_millis FROM task_status_event_config WHERE id = 1`).Scan(&retentionMillis); err != nil {
		return replay, fmt.Errorf("sqlite: read status event retention: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM task_status_events WHERE created_at < ?`,
		time.Now().Add(-time.Duration(retentionMillis)*time.Millisecond).UnixMilli()); err != nil {
		return replay, fmt.Errorf("sqlite: prune expired status events: %w", err)
	}

	var newestRetainedID int64
	err = tx.QueryRowContext(ctx,
		`SELECT COALESCE(MIN(id), 0), COALESCE(MAX(id), 0)
		 FROM task_status_events`).Scan(&replay.OldestID, &newestRetainedID)
	if err != nil {
		return replay, fmt.Errorf("sqlite: query retained status event range: %w", err)
	}
	// sqlite_sequence is the durable high-water mark, including IDs whose
	// corresponding events have expired from the replay window.
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE((SELECT seq FROM sqlite_sequence WHERE name = 'task_status_events'), 0)`).Scan(&replay.LatestID); err != nil {
		return replay, fmt.Errorf("sqlite: query latest status event ID: %w", err)
	}
	if newestRetainedID > replay.LatestID {
		replay.LatestID = newestRetainedID
	}
	var prunedID int64
	if err := tx.QueryRowContext(ctx,
		`SELECT last_pruned_id FROM task_status_event_pruning WHERE id = 1`).Scan(&prunedID); err != nil {
		return replay, fmt.Errorf("sqlite: query pruned status event watermark: %w", err)
	}
	replay.Gap = since < prunedID

	rows, err := tx.QueryContext(ctx,
		`SELECT id, task_id, status FROM task_status_events WHERE id > ? ORDER BY id ASC`,
		since)
	if err != nil {
		return replay, fmt.Errorf("sqlite: query replay status events: %w", err)
	}
	defer rows.Close()
	replay.Events = make([]ports.TaskEvent, 0)
	for rows.Next() {
		var event ports.TaskEvent
		var status string
		if err := rows.Scan(&event.ID, &event.TaskID, &status); err != nil {
			return ports.TaskEventReplay{}, fmt.Errorf("sqlite: scan replay status event: %w", err)
		}
		event.Status = domain.TaskStatus(status)
		if isKnownStatus(normalizeStatus(status)) {
			event.Type = ports.EventType("task." + strings.ToLower(status))
		} else {
			// Foreign SQLite writers can store arbitrary status strings;
			// never confuse one with an unnumbered chunk or restart frame.
			event.Type = ports.EventType("task.status")
		}
		replay.Events = append(replay.Events, event)
	}
	if err := rows.Err(); err != nil {
		return ports.TaskEventReplay{}, fmt.Errorf("sqlite: iterate replay status events: %w", err)
	}
	if err := rows.Close(); err != nil {
		return ports.TaskEventReplay{}, fmt.Errorf("sqlite: close replay status events: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return ports.TaskEventReplay{}, fmt.Errorf("sqlite: commit replay task events: %w", err)
	}
	return replay, nil
}

// LatestTaskEventID returns the durable sequence high-water mark, even when
// retention has removed every event row.
func (r *Repository) LatestTaskEventID(ctx context.Context) (int64, error) {
	var id int64
	if err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE((SELECT seq FROM sqlite_sequence WHERE name = 'task_status_events'), 0)`).Scan(&id); err != nil {
		return 0, fmt.Errorf("sqlite: latest task event ID: %w", err)
	}
	return id, nil
}

var _ ports.TaskEventReplaySource = (*Repository)(nil)

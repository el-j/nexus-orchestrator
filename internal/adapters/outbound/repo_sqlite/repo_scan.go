package repo_sqlite

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"nexus-orchestrator/internal/core/domain"
	"strconv"
	"strings"
	"time"
)

type scanner interface {
	Scan(dest ...interface{}) error
}

// scanTask reads one task row.
func scanTask(s scanner) (domain.Task, error) {
	var t domain.Task
	var status string
	var command string
	var ctxJSON string
	var tagsJSON string
	var depsJSON string
	var createdRaw, updatedRaw any
	var waitRaw any

	if err := s.Scan(
		&t.ID, &t.ProjectPath, &t.TargetFile, &t.Instruction,
		&ctxJSON, &status, &createdRaw, &updatedRaw, &t.Logs,
		&t.ModelID, &t.ProviderHint, &command, &t.ProviderName, &t.Priority, &tagsJSON, &t.RetryCount, &t.AISessionID,
		&t.VerificationCommand, &t.MaxCorrectionTurns, &t.VerificationOutput,
		&t.Role, &t.Agentic, &t.MaxAgentTurns, &waitRaw, &depsJSON, &t.CaptureOutput,
	); err != nil {
		return t, fmt.Errorf("sqlite: scan task: %w", err)
	}

	createdMS, err := millisOf(createdRaw)
	if err != nil {
		return t, fmt.Errorf("sqlite: task %s: created_at: %w", t.ID, err)
	}
	updatedMS, err := millisOf(updatedRaw)
	if err != nil {
		return t, fmt.Errorf("sqlite: task %s: updated_at: %w", t.ID, err)
	}
	t.Status = normalizeStatus(status)
	t.Command = domain.CommandType(command)
	t.RanBy = domain.RanBy(t.Logs)
	t.CreatedAt = time.UnixMilli(createdMS)
	t.UpdatedAt = time.UnixMilli(updatedMS)
	// A wait time nobody can read (a hand-edited row) is dropped, it must not hide the task.
	if ms, err := millisOf(waitRaw); err == nil && ms > 0 {
		t.WaitUntil = time.UnixMilli(ms)
	}

	if err := json.Unmarshal([]byte(ctxJSON), &t.ContextFiles); err != nil {
		return t, fmt.Errorf("sqlite: unmarshal context files: %w", err)
	}
	if tagsJSON != "" && tagsJSON != "[]" {
		if err := json.Unmarshal([]byte(tagsJSON), &t.Tags); err != nil {
			log.Printf("repo_sqlite: task %s: unmarshal tags: %v", t.ID, err)
		}
	}
	if depsJSON != "" && depsJSON != "[]" {
		if err := json.Unmarshal([]byte(depsJSON), &t.DependsOn); err != nil {
			log.Printf("repo_sqlite: task %s: unmarshal depends_on: %v", t.ID, err)
		}
	}
	return t, nil
}

// collectTasks reads every row of a task query. A row that cannot be decoded is logged and
// skipped: one damaged or hand-edited row must not make the whole list unavailable (every client
// would show the daemon as offline). Asking for that task by id still reports the problem.
func collectTasks(rows *sql.Rows) ([]domain.Task, error) {
	tasks := []domain.Task{}
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			log.Printf("repo_sqlite: skipping an unreadable task row: %v", err)
			continue
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

// timeLayouts are the text forms of a time that tools other than this daemon write: SQLite's own
// datetime('now') (UTC, no zone), and ISO 8601.
var timeLayouts = []string{"2006-01-02 15:04:05", "2006-01-02T15:04:05", time.RFC3339Nano, time.RFC3339}

// millisOf reads a timestamp column. The daemon stores Unix milliseconds; a column edited by hand
// may hold the number as text or a datetime text, which is read as UTC when it names no zone.
func millisOf(v any) (int64, error) {
	switch x := v.(type) {
	case int64:
		return x, nil
	case float64:
		return int64(x), nil
	case time.Time:
		return x.UnixMilli(), nil
	case []byte:
		return millisOf(string(x))
	case string:
		x = strings.TrimSpace(x)
		if n, err := strconv.ParseInt(x, 10, 64); err == nil {
			return n, nil
		}
		for _, layout := range timeLayouts {
			if t, err := time.ParseInLocation(layout, x, time.UTC); err == nil {
				return t.UnixMilli(), nil
			}
		}
		return 0, fmt.Errorf("cannot read %q as a time", x)
	default:
		return 0, fmt.Errorf("cannot read a %T as a time", v)
	}
}

// statusAliases maps the words other tools use for a task's state to the daemon's statuses.
var statusAliases = map[string]domain.TaskStatus{
	"IN_PROGRESS": domain.StatusProcessing, "RUNNING": domain.StatusProcessing,
	"DONE": domain.StatusCompleted, "COMPLETE": domain.StatusCompleted,
	"ERROR": domain.StatusFailed, "PENDING": domain.StatusQueued, "TODO": domain.StatusQueued,
}

// normalizeStatus reads a status column, tolerating case and the aliases above.
func normalizeStatus(s string) domain.TaskStatus {
	key := strings.ToUpper(strings.TrimSpace(s))
	if alias, ok := statusAliases[key]; ok {
		return alias
	}
	if isKnownStatus(domain.TaskStatus(key)) {
		return domain.TaskStatus(key)
	}
	return domain.TaskStatus(s)
}

// waitMillis stores a wait time as Unix milliseconds; the zero time is stored as 0.
func waitMillis(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixMilli()
}

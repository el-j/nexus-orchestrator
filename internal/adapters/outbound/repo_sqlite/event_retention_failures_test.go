package repo_sqlite_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"
	"testing"
	"time"

	repo_sqlite "nexus-orchestrator/internal/adapters/outbound/repo_sqlite"
	"nexus-orchestrator/internal/core/domain"
)

// oldEvent stores a status event far outside the retention window, so the next prune deletes it.
func oldEvent(t *testing.T, r *repo_sqlite.Repository) {
	t.Helper()
	mustExec(t, r, `INSERT INTO task_status_events (task_id, status, created_at) VALUES ('x', 'QUEUED', 1)`)
}

func TestRetentionConfigurationRejectsBadSettings(t *testing.T) {
	for name, env := range map[string][2]string{
		"events not a number": {"NEXUS_EVENT_REPLAY_MAX_EVENTS", "many"},
		"events below one":    {"NEXUS_EVENT_REPLAY_MAX_EVENTS", "0"},
		"age not a duration":  {"NEXUS_EVENT_REPLAY_MAX_AGE", "soon"},
		"age below 1ms":       {"NEXUS_EVENT_REPLAY_MAX_AGE", "1us"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(env[0], env[1])
			if _, err := repo_sqlite.New(filepath.Join(t.TempDir(), "x.db")); err == nil {
				t.Fatal("bad setting accepted")
			}
		})
	}
	t.Setenv("NEXUS_EVENT_REPLAY_MAX_EVENTS", "5")
	t.Setenv("NEXUS_EVENT_REPLAY_MAX_AGE", "2h")
	r, err := repo_sqlite.New(filepath.Join(t.TempDir(), "ok.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	var maxEvents, millis int64
	if err := r.DB().QueryRow(`SELECT max_events, retention_millis FROM task_status_event_config`).Scan(&maxEvents, &millis); err != nil || maxEvents != 5 || millis != 7200000 {
		t.Fatalf("config = %d, %d, %v", maxEvents, millis, err)
	}
}

func TestRetentionConfigurationFailures(t *testing.T) {
	t.Run("closed handle", func(t *testing.T) {
		r := newTestRepo(t)
		_ = r.Close()
		wantErr(t, repo_sqlite.ConfigureStatusEventRetention(r.DB()), "begin status event retention")
	})
	for name, tc := range map[string]struct {
		inject  func(*testing.T, *repo_sqlite.Repository)
		message string
	}{
		"config update fails": {func(t *testing.T, r *repo_sqlite.Repository) { abortOn(t, r, "task_status_event_config", "UPDATE") }, "configure status event replay retention"},
		"age prune fails": {func(t *testing.T, r *repo_sqlite.Repository) {
			oldEvent(t, r)
			abortOn(t, r, "task_status_events", "DELETE")
		}, "prune expired task status events"},
		"count bound fails": {func(t *testing.T, r *repo_sqlite.Repository) { abortOn(t, r, "task_status_events", "DELETE") }, "bound task status event count"},
		"commit is refused": {func(t *testing.T, r *repo_sqlite.Repository) {
			oldEvent(t, r)
			refuseCommitAfter(t, r, "task_status_events", "DELETE")
		}, "commit status event retention"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("NEXUS_EVENT_REPLAY_MAX_EVENTS", "1")
			r := newTestRepo(t)
			defer r.Close()
			if name == "count bound fails" {
				mustExec(t, r, `INSERT INTO task_status_events (task_id, status, created_at) VALUES ('a','QUEUED',`+nowMillis+`), ('b','QUEUED',`+nowMillis+`)`)
			}
			tc.inject(t, r)
			wantErr(t, repo_sqlite.ConfigureStatusEventRetention(r.DB()), tc.message)
		})
	}
}

const nowMillis = "CAST((julianday('now') - 2440587.5) * 86400000 AS INTEGER)"

func TestReplayTaskEventsFailures(t *testing.T) {
	ctx := context.Background()
	if _, err := newTestRepo(t).ReplayTaskEvents(ctx, -1); err == nil {
		t.Error("negative cursor accepted")
	}
	closed := closedRepo(t)
	if _, err := closed.ReplayTaskEvents(ctx, 0); err == nil {
		t.Error("replay on a closed database")
	}
	if _, err := closed.LatestTaskEventID(ctx); err == nil {
		t.Error("latest ID on a closed database")
	}
	for name, tc := range map[string]struct {
		inject  func(*testing.T, *repo_sqlite.Repository)
		message string
	}{
		"retention row missing": {func(t *testing.T, r *repo_sqlite.Repository) { mustExec(t, r, `DELETE FROM task_status_event_config`) }, "read status event retention"},
		"expiry prune fails": {func(t *testing.T, r *repo_sqlite.Repository) {
			oldEvent(t, r)
			abortOn(t, r, "task_status_events", "DELETE")
		}, "prune expired status events"},
		"watermark row missing": {func(t *testing.T, r *repo_sqlite.Repository) { mustExec(t, r, `DELETE FROM task_status_event_pruning`) }, "status event range and watermark"},
		"commit is refused": {func(t *testing.T, r *repo_sqlite.Repository) {
			oldEvent(t, r)
			refuseCommitAfter(t, r, "task_status_events", "DELETE")
		}, "commit replay task events"},
		"event query fails": {func(t *testing.T, r *repo_sqlite.Repository) {
			mustExec(t, r, `ALTER TABLE task_status_events RENAME TO task_status_events_real`)
			mustExec(t, r, `CREATE VIEW task_status_events AS SELECT id, task_id, status, created_at FROM task_status_events_real UNION ALL SELECT 5, 'x', 'QUEUED', 1`)
			mustExec(t, r, `CREATE TRIGGER no_delete INSTEAD OF DELETE ON task_status_events BEGIN SELECT 1; END`)
			mustExec(t, r, `DROP TABLE task_status_event_pruning`)
			mustExec(t, r, `CREATE TABLE task_status_event_pruning (id INTEGER, last_pruned_id INTEGER)`)
			mustExec(t, r, `INSERT INTO task_status_event_pruning VALUES (1, 0)`)
		}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			r := newTestRepo(t)
			defer r.Close()
			tc.inject(t, r)
			_, err := r.ReplayTaskEvents(ctx, 0)
			if tc.message == "" {
				if err != nil {
					t.Fatalf("a readable view must replay: %v", err)
				}
				return
			}
			wantErr(t, err, tc.message)
		})
	}
}

func TestReplayTaskEventsReportsAnEventQueryThatCannotRun(t *testing.T) {
	r := newTestRepo(t)
	defer r.Close()
	mustExec(t, r, `ALTER TABLE task_status_events RENAME TO task_status_events_real`)
	mustExec(t, r, `CREATE VIEW task_status_events AS SELECT id, task_id, created_at FROM task_status_events_real`)
	mustExec(t, r, `CREATE TRIGGER no_delete INSTEAD OF DELETE ON task_status_events BEGIN SELECT 1; END`)
	_, err := r.ReplayTaskEvents(context.Background(), 0)
	wantErr(t, err, "query replay status events")
}

func TestReplayTaskEventsReportsUnreadableAndFailingRows(t *testing.T) {
	for name, failing := range map[string]bool{"unscannable row": false, "row failing midway": true} {
		t.Run(name, func(t *testing.T) {
			r := newTestRepo(t)
			defer r.Close()
			viewWithRow(t, r, "task_status_events", badRow{"id": "7", "created_at": nowMillis}, failing)
			mustExec(t, r, `CREATE TRIGGER no_delete INSTEAD OF DELETE ON task_status_events BEGIN SELECT 1; END`)
			if _, err := r.ReplayTaskEvents(context.Background(), 0); err == nil {
				t.Fatal("unreadable event accepted")
			}
		})
	}
}

func TestUpdateWithStatusEventFailures(t *testing.T) {
	ctx := context.Background()
	task := newTask("t1", domain.StatusQueued, time.Now())
	if err := closedRepo(t).UpdateWithStatusEvent(ctx, task); err == nil {
		t.Error("update on a closed database")
	}
	for name, tc := range map[string]struct {
		inject  func(*testing.T, *repo_sqlite.Repository)
		message string
	}{
		"event insert fails": {func(t *testing.T, r *repo_sqlite.Repository) { abortOn(t, r, "task_status_events", "INSERT") }, "record task update event"},
		"age prune fails": {func(t *testing.T, r *repo_sqlite.Repository) {
			oldEvent(t, r)
			abortOn(t, r, "task_status_events", "DELETE")
		}, "prune expired task update events"},
		"count bound fails": {func(t *testing.T, r *repo_sqlite.Repository) {
			mustExec(t, r, `UPDATE task_status_event_config SET max_events = 1`)
			mustExec(t, r, `INSERT INTO task_status_events (task_id, status, created_at) VALUES ('a','QUEUED',`+nowMillis+`)`)
			abortOn(t, r, "task_status_events", "DELETE")
		}, "bound task update events"},
		"commit is refused": {func(t *testing.T, r *repo_sqlite.Repository) { refuseCommitAfter(t, r, "task_status_events", "INSERT") }, "commit task update event"},
	} {
		t.Run(name, func(t *testing.T) {
			r := newTestRepo(t)
			defer r.Close()
			if err := r.Save(ctx, task); err != nil {
				t.Fatal(err)
			}
			tc.inject(t, r)
			wantErr(t, r.UpdateWithStatusEvent(ctx, task), tc.message)
		})
	}
}

func completedOutput(id, content string) domain.TaskOutput {
	sum := sha256.Sum256([]byte(content))
	return domain.TaskOutput{TaskID: id, Version: 1, Content: content, ByteLength: len(content), SHA256: hex.EncodeToString(sum[:])}
}

func TestCompleteWithOutputValidationAndFailures(t *testing.T) {
	ctx := context.Background()
	good := completedOutput("t1", "hello")
	bad := func(mutate func(*domain.TaskOutput)) domain.TaskOutput { o := good; mutate(&o); return o }
	r := newTestRepo(t)
	defer r.Close()
	for name, tc := range map[string]struct {
		out  domain.TaskOutput
		want error
	}{
		"no task":       {bad(func(o *domain.TaskOutput) { o.TaskID = "" }), nil},
		"wrong version": {bad(func(o *domain.TaskOutput) { o.Version = 2 }), nil},
		"invalid UTF-8": {bad(func(o *domain.TaskOutput) { o.Content = "\xff" }), domain.ErrTaskOutputInvalidUTF8},
		"too large":     {bad(func(o *domain.TaskOutput) { o.Content = string(make([]byte, domain.MaxTaskOutputBytes+1)) }), domain.ErrTaskOutputTooLarge},
		"wrong length":  {bad(func(o *domain.TaskOutput) { o.ByteLength = 1 }), nil},
		"wrong digest":  {bad(func(o *domain.TaskOutput) { o.SHA256 = "00" }), nil},
		"missing task":  {good, domain.ErrNotFound},
	} {
		err := r.CompleteWithOutput(ctx, tc.out)
		if err == nil || (tc.want != nil && !errors.Is(err, tc.want)) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := r.Save(ctx, newTask("t1", domain.StatusQueued, time.Now())); err != nil {
		t.Fatal(err)
	}
	if err := r.CompleteWithOutput(ctx, good); !errors.Is(err, domain.ErrTaskStateChanged) {
		t.Errorf("queued task: %v", err)
	}
	if err := closedRepo(t).CompleteWithOutput(ctx, good); err == nil {
		t.Error("closed database")
	}
	mustExec(t, r, `UPDATE tasks SET status = 'PROCESSING'`)
	if err := r.CompleteWithOutput(ctx, good); err != nil {
		t.Fatal(err)
	}
	if out, err := r.GetTaskOutput(ctx, "t1"); err != nil || out.Content != "hello" || out.CapturedAt.IsZero() {
		t.Fatalf("stored output: %+v %v", out, err)
	}
}

func TestCompleteWithOutputStatementFailures(t *testing.T) {
	ctx := context.Background()
	for name, tc := range map[string]struct {
		inject  func(*testing.T, *repo_sqlite.Repository)
		message string
	}{
		"status update fails": {func(t *testing.T, r *repo_sqlite.Repository) { abortOn(t, r, "tasks", "UPDATE") }, "set completed with output"},
		"output insert fails": {func(t *testing.T, r *repo_sqlite.Repository) { abortOn(t, r, "task_outputs", "INSERT") }, "insert task output"},
		"commit is refused":   {func(t *testing.T, r *repo_sqlite.Repository) { refuseCommitAfter(t, r, "tasks", "UPDATE") }, "commit output completion"},
	} {
		t.Run(name, func(t *testing.T) {
			r := newTestRepo(t)
			defer r.Close()
			if err := r.Save(ctx, newTask("t1", domain.StatusProcessing, time.Now())); err != nil {
				t.Fatal(err)
			}
			tc.inject(t, r)
			wantErr(t, r.CompleteWithOutput(ctx, completedOutput("t1", "x")), tc.message)
		})
	}
}

func TestGetTaskOutputReportsDamagedRows(t *testing.T) {
	ctx := context.Background()
	r := newTestRepo(t)
	defer r.Close()
	if _, err := r.GetTaskOutput(ctx, "none"); !errors.Is(err, domain.ErrTaskOutputUnavailable) {
		t.Fatalf("missing output: %v", err)
	}
	mustExec(t, r, `DROP TABLE task_outputs`)
	mustExec(t, r, `CREATE TABLE task_outputs (task_id TEXT, version INTEGER, content TEXT, byte_length INTEGER, sha256 TEXT, captured_at INTEGER)`)
	mustExec(t, r, `INSERT INTO task_outputs VALUES ('null', 1, NULL, 0, '', 0)`)
	mustExec(t, r, `INSERT INTO task_outputs VALUES ('tampered', 1, 'abc', 3, 'deadbeef', 0)`)
	if _, err := r.GetTaskOutput(ctx, "null"); err == nil || errors.Is(err, domain.ErrTaskOutputStorage) {
		t.Errorf("unscannable row: %v", err)
	}
	if _, err := r.GetTaskOutput(ctx, "tampered"); !errors.Is(err, domain.ErrTaskOutputStorage) {
		t.Errorf("tampered row: %v", err)
	}
}

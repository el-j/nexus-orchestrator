package repo_sqlite_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	repo_sqlite "nexus-orchestrator/internal/adapters/outbound/repo_sqlite"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

var (
	idemCtx    = context.Background()
	idemExpiry = time.Now().Add(time.Hour)
)

func saveKeyed(r *repo_sqlite.Repository, id, op, key, hash string, expires time.Time) (ports.IdempotencyRecord, bool, error) {
	return r.SaveTaskWithIdempotency(idemCtx, newTask(id, domain.StatusQueued, time.Now()), op, key, hash, expires)
}

func promoteKeyed(r *repo_sqlite.Repository, id, key, hash string) (ports.IdempotencyRecord, bool, error) {
	return r.PromoteWithIdempotency(idemCtx, id, string(domain.StatusDraft), key, hash, `{"promoted":true}`, idemExpiry)
}

func wantErr(t *testing.T, err error, contains string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), contains) {
		t.Fatalf("err = %v, want it to contain %q", err, contains)
	}
}

// looseIdempotencyTable replaces the table with one that has no constraints, so rows the code
// cannot read (NULL columns) or dangling task references can be stored.
func looseIdempotencyTable(t *testing.T, r *repo_sqlite.Repository) {
	t.Helper()
	mustExec(t, r, `DROP TABLE task_idempotency`)
	mustExec(t, r, `CREATE TABLE task_idempotency (key TEXT PRIMARY KEY, operation TEXT, request_sha256 TEXT, task_id TEXT, result_json TEXT, expires_at INTEGER)`)
}

func TestSaveTaskWithIdempotencyReplaysAndConflicts(t *testing.T) {
	r := newTestRepo(t)
	defer r.Close()
	rec, replayed, err := saveKeyed(r, "t1", "submit", "k", "h1", idemExpiry)
	if err != nil || replayed || rec.TaskID != "t1" {
		t.Fatalf("first save: %+v %t %v", rec, replayed, err)
	}
	rec, replayed, err = saveKeyed(r, "t2", "submit", "k", "h1", idemExpiry)
	if err != nil || !replayed || rec.TaskID != "t1" {
		t.Fatalf("replay: %+v %t %v", rec, replayed, err)
	}
	if _, err := r.GetByID(idemCtx, "t2"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("a replay stored a second task: %v", err)
	}
	for name, args := range map[string][2]string{"another request": {"submit", "h2"}, "another operation": {"draft", "h1"}} {
		if _, _, err := saveKeyed(r, "t3", args[0], "k", args[1], idemExpiry); !errors.Is(err, domain.ErrIdempotencyConflict) {
			t.Errorf("%s: %v", name, err)
		}
	}
	found, err := r.FindIdempotency(idemCtx, "k")
	if err != nil || found.TaskID != "t1" {
		t.Fatalf("find: %+v %v", found, err)
	}
	task, err := r.GetTaskByIdempotencyKey(idemCtx, "k")
	if err != nil || task.ID != "t1" {
		t.Fatalf("get by key: %+v %v", task, err)
	}
	if _, err := r.GetTaskByIdempotencyKey(idemCtx, "unknown"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown key: %v", err)
	}
}

func TestExpiredKeysAreReusableAndCleanedUp(t *testing.T) {
	r := newTestRepo(t)
	defer r.Close()
	past := time.Now().Add(-time.Minute)
	if _, _, err := saveKeyed(r, "t1", "submit", "k", "h1", past); err != nil {
		t.Fatal(err)
	}
	if _, err := r.FindIdempotency(idemCtx, "k"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expired key still found: %v", err)
	}
	if _, _, err := saveKeyed(r, "t2", "submit", "k", "h1", past); err != nil {
		t.Fatal(err)
	}
	if _, replayed, err := saveKeyed(r, "t3", "draft", "k", "other", idemExpiry); err != nil || replayed {
		t.Fatalf("an expired key must not conflict: %t %v", replayed, err)
	}
	if _, _, err := saveKeyed(r, "t4", "submit", "old", "h", past); err != nil {
		t.Fatal(err)
	}
	if err := r.CleanupExpiredIdempotency(idemCtx, time.Now()); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := r.DB().QueryRow(`SELECT count(*) FROM task_idempotency`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("rows left = %d, %v", n, err)
	}
}

func TestPromoteWithIdempotency(t *testing.T) {
	r := newTestRepo(t)
	defer r.Close()
	if err := r.Save(idemCtx, newTask("d1", domain.StatusDraft, time.Now())); err != nil {
		t.Fatal(err)
	}
	rec, replayed, err := promoteKeyed(r, "d1", "pk", "h")
	if err != nil || replayed || rec.ResultJSON != `{"promoted":true}` {
		t.Fatalf("promote: %+v %t %v", rec, replayed, err)
	}
	if task, _ := r.GetByID(idemCtx, "d1"); task.Status != domain.StatusQueued {
		t.Errorf("status = %s", task.Status)
	}
	if rec, replayed, err = promoteKeyed(r, "d1", "pk", "h"); err != nil || !replayed || rec.TaskID != "d1" {
		t.Fatalf("replay after the task left draft: %+v %t %v", rec, replayed, err)
	}
	if _, _, err = promoteKeyed(r, "d1", "pk", "other"); !errors.Is(err, domain.ErrIdempotencyConflict) {
		t.Errorf("same key, another request: %v", err)
	}
	if _, _, err = promoteKeyed(r, "d1", "fresh", "h"); err == nil || !strings.Contains(err.Error(), "state changed") {
		t.Errorf("task no longer a draft: %v", err)
	}
	if _, _, err = promoteKeyed(r, "ghost", "fresh2", "h"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("missing task: %v", err)
	}
}

func TestIdempotencyFailuresOnAClosedDatabase(t *testing.T) {
	r := closedRepo(t)
	if _, err := r.FindIdempotency(idemCtx, "k"); err == nil {
		t.Error("find")
	}
	if _, _, err := saveKeyed(r, "t", "submit", "k", "h", idemExpiry); err == nil {
		t.Error("save")
	}
	if _, _, err := promoteKeyed(r, "t", "k", "h"); err == nil {
		t.Error("promote")
	}
	if err := r.CleanupExpiredIdempotency(idemCtx, time.Now()); err == nil {
		t.Error("cleanup")
	}
	if _, err := r.GetTaskByIdempotencyKey(idemCtx, "k"); err == nil {
		t.Error("get by key")
	}
}

func TestIdempotencyStatementFailures(t *testing.T) {
	setup := func(t *testing.T, inject func(*testing.T, *repo_sqlite.Repository)) *repo_sqlite.Repository {
		r := newTestRepo(t)
		t.Cleanup(func() { _ = r.Close() })
		if err := r.Save(idemCtx, newTask("d1", domain.StatusDraft, time.Now())); err != nil {
			t.Fatal(err)
		}
		// An expired record for the key makes the expiry DELETE touch a row, which the injected
		// failure needs.
		mustExec(t, r, `INSERT INTO task_idempotency VALUES ('k', 'submit', 'old', 'd1', '', 1)`)
		inject(t, r)
		return r
	}
	for name, tc := range map[string]struct {
		inject  func(*testing.T, *repo_sqlite.Repository)
		message string
	}{
		"expiring the key fails": {func(t *testing.T, r *repo_sqlite.Repository) { abortOn(t, r, "task_idempotency", "DELETE") }, "expire idempotency key"},
		"storing the task fails": {func(t *testing.T, r *repo_sqlite.Repository) { abortOn(t, r, "tasks", "INSERT") }, "save idempotent task"},
		"storing the key fails":  {func(t *testing.T, r *repo_sqlite.Repository) { abortOn(t, r, "task_idempotency", "INSERT") }, "save idempotency key"},
		"the commit is refused":  {func(t *testing.T, r *repo_sqlite.Repository) { refuseCommitAfter(t, r, "tasks", "INSERT") }, "commit idempotency key"},
		"the stored key is unreadable": {func(t *testing.T, r *repo_sqlite.Repository) {
			looseIdempotencyTable(t, r)
			mustExec(t, r, `INSERT INTO task_idempotency VALUES ('k', NULL, NULL, NULL, NULL, 99999999999999)`)
		}, "read idempotency key"},
	} {
		t.Run("save: "+name, func(t *testing.T) {
			r := setup(t, tc.inject)
			_, _, err := saveKeyed(r, "t1", "submit", "k", "h", idemExpiry)
			wantErr(t, err, tc.message)
		})
	}
	for name, tc := range map[string]struct {
		inject  func(*testing.T, *repo_sqlite.Repository)
		message string
	}{
		"expiring the key fails": {func(t *testing.T, r *repo_sqlite.Repository) { abortOn(t, r, "task_idempotency", "DELETE") }, "expire idempotency key"},
		"the update fails":       {func(t *testing.T, r *repo_sqlite.Repository) { abortOn(t, r, "tasks", "UPDATE") }, "promote task"},
		"storing the key fails":  {func(t *testing.T, r *repo_sqlite.Repository) { abortOn(t, r, "task_idempotency", "INSERT") }, "save idempotency key"},
		"the commit is refused":  {func(t *testing.T, r *repo_sqlite.Repository) { refuseCommitAfter(t, r, "tasks", "UPDATE") }, "commit idempotency key"},
	} {
		t.Run("promote: "+name, func(t *testing.T) {
			r := setup(t, tc.inject)
			_, _, err := promoteKeyed(r, "d1", "k", "h")
			wantErr(t, err, tc.message)
		})
	}
	t.Run("find: unreadable row", func(t *testing.T) {
		r := setup(t, func(t *testing.T, r *repo_sqlite.Repository) {
			looseIdempotencyTable(t, r)
			mustExec(t, r, `INSERT INTO task_idempotency VALUES ('k', NULL, NULL, NULL, NULL, 99999999999999)`)
		})
		_, err := r.FindIdempotency(idemCtx, "k")
		wantErr(t, err, "read idempotency key")
	})
	t.Run("get by key: the task is gone", func(t *testing.T) {
		r := setup(t, func(t *testing.T, r *repo_sqlite.Repository) {
			looseIdempotencyTable(t, r)
			mustExec(t, r, `INSERT INTO task_idempotency VALUES ('k', 'submit', 'h', 'gone', '', 99999999999999)`)
		})
		_, err := r.GetTaskByIdempotencyKey(idemCtx, "k")
		wantErr(t, err, "get task by idempotency key")
	})
	t.Run("promote: promotion promotes only once under a refused status read", func(t *testing.T) {
		wantErr(t, repo_sqlite.RefusalError("", sql.ErrConnDone), "read task status")
	})
}

func TestLostInsertRaceIsResolvedFromTheStoredRecord(t *testing.T) {
	r := newTestRepo(t)
	defer r.Close()
	if err := r.Save(idemCtx, newTask("t1", domain.StatusQueued, time.Now())); err != nil {
		t.Fatal(err)
	}
	stored := ports.IdempotencyRecord{Operation: "submit", RequestSHA256: "h", TaskID: "t1"}
	if _, replayed, err := r.CommitWithKey(idemCtx, "k", stored, idemExpiry); err != nil || replayed {
		t.Fatalf("first store: %t %v", replayed, err)
	}
	if rec, replayed, err := r.CommitWithKey(idemCtx, "k", stored, idemExpiry); err != nil || !replayed || rec.TaskID != "t1" {
		t.Fatalf("lost race, same request: %+v %t %v", rec, replayed, err)
	}
	other := stored
	other.RequestSHA256 = "different"
	if _, _, err := r.CommitWithKey(idemCtx, "k", other, idemExpiry); !errors.Is(err, domain.ErrIdempotencyConflict) {
		t.Fatalf("lost race, other request: %v", err)
	}
	if rec, replayed, err := r.ReadIdempotencyAfterConflict(idemCtx, "absent", "submit", "h"); err != nil || replayed || rec.TaskID != "" {
		t.Errorf("no record: %+v %t %v", rec, replayed, err)
	}
	mustExec(t, r, `DROP TABLE task_idempotency`)
	if _, _, err := r.ReadIdempotencyAfterConflict(idemCtx, "k", "submit", "h"); err == nil {
		t.Error("a failing lookup was hidden")
	}
	for name, err := range map[string]error{
		"gone":        repo_sqlite.RefusalError("", sql.ErrNoRows),
		"state moved": repo_sqlite.RefusalError("running", nil),
	} {
		if err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

package dbbackup

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nexus-orchestrator/internal/adapters/outbound/repo_sqlite"
	"nexus-orchestrator/internal/core/domain"
)

var errBoom = errors.New("boom")

// nexusDB makes a Nexus database with one task and closes it.
func nexusDB(t *testing.T, dir, name string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	repo, err := repo_sqlite.New(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(context.Background(), domain.Task{ID: "x", ProjectPath: "/p", Instruction: "i", Status: domain.StatusQueued}); err != nil {
		t.Fatal(err)
	}
	_ = repo.Close()
	return path
}

// reset puts the real file operations back.
func reset() {
	statFile, mkdirAll, renameFile, chmodFile, openFile, openInput, copyContent, sqlOpen = os.Stat, os.MkdirAll, os.Rename, os.Chmod, os.OpenFile, os.Open, io.Copy, sql.Open
}

// restoring puts the real file operations back after a test that replaced some.
func restoring(t *testing.T) {
	t.Helper()
	t.Cleanup(reset)
}

// nth makes the n-th call (1-based) of a counted operation fail.
func nth(n int) func() bool {
	calls := 0
	return func() bool { calls++; return calls == n }
}

func TestVerify_ReportsEachWayADatabaseCanBeUnusable(t *testing.T) {
	restoring(t)
	ctx := context.Background()
	dir := t.TempDir()
	good := nexusDB(t, dir, "good.db")

	if _, err := Verify(ctx, filepath.Join(dir, "none.db")); err == nil {
		t.Error("a missing file")
	}
	sqlOpen = func(string, string) (*sql.DB, error) { return nil, errBoom }
	if _, err := Verify(ctx, good); err == nil || !strings.Contains(err.Error(), "open") {
		t.Errorf("the driver cannot open: %v", err)
	}
	sqlOpen = sql.Open

	openInput = func(string) (*os.File, error) { return nil, errBoom }
	if _, err := Verify(ctx, good); err == nil {
		t.Error("the digest cannot read the file")
	}
	openInput = os.Open
	copyContent = func(io.Writer, io.Reader) (int64, error) { return 0, errBoom }
	if _, err := Verify(ctx, good); err == nil {
		t.Error("the digest read fails")
	}
	copyContent = io.Copy

	// a database with a damaged page: SQLite reports it instead of "ok"
	raw, _ := os.ReadFile(good)
	for i := 4096; i < len(raw) && i < 4096*3; i++ {
		raw[i] = 0xFF
	}
	damaged := filepath.Join(dir, "damaged.db")
	_ = os.WriteFile(damaged, raw, 0o600)
	if _, err := Verify(ctx, damaged); err == nil {
		t.Error("a damaged database must not verify")
	}
}

func TestBackup_EveryFailureLeavesNoFileBehind(t *testing.T) {
	restoring(t)
	ctx := context.Background()
	dir := t.TempDir()
	src := nexusDB(t, dir, "src.db")
	out := filepath.Join(dir, "b", "out.db")

	cases := map[string]func(){
		"cannot create the directory": func() { mkdirAll = func(string, os.FileMode) error { return errBoom } },
		"cannot open the source":      func() { sqlOpen = func(string, string) (*sql.DB, error) { return nil, errBoom } },
		"the copy does not verify": func() {
			fail := nth(2) // the first open is the source, the second the snapshot
			sqlOpen = func(d, dsn string) (*sql.DB, error) {
				if fail() {
					return nil, errBoom
				}
				return sql.Open(d, dsn)
			}
		},
		"cannot make it private":    func() { chmodFile = func(string, os.FileMode) error { return errBoom } },
		"cannot move it into place": func() { renameFile = func(string, string) error { return errBoom } },
	}
	for name, inject := range cases {
		reset()
		inject()
		if _, err := Backup(ctx, src, out); err == nil {
			t.Errorf("%s: want an error", name)
		}
		if _, err := os.Stat(out); err == nil {
			t.Errorf("%s: a failed backup left %s", name, out)
		}
		if _, err := os.Stat(out + ".partial"); err == nil {
			t.Errorf("%s: the partial file stayed", name)
		}
	}
}

func TestRestore_EveryFailureAfterTheSwapPutsTheOldDatabaseBack(t *testing.T) {
	restoring(t)
	ctx := context.Background()
	dir := t.TempDir()
	db := nexusDB(t, dir, "nexus.db")
	before, _ := os.ReadFile(db)
	backup := filepath.Join(dir, "snap.db")
	if _, err := Backup(ctx, db, backup); err != nil {
		t.Fatal(err)
	}

	cases := map[string]func(){
		"cannot create the directory": func() { mkdirAll = func(string, os.FileMode) error { return errBoom } },
		"cannot keep the old one": func() {
			fail := nth(1)
			renameFile = func(a, b string) error {
				if fail() {
					return errBoom
				}
				return os.Rename(a, b)
			}
		},
		"cannot read the backup": func() {
			fail := nth(2)
			openInput = func(p string) (*os.File, error) {
				if fail() {
					return nil, errBoom
				}
				return os.Open(p)
			}
		},
		"cannot create the new file": func() { openFile = func(string, int, os.FileMode) (*os.File, error) { return nil, errBoom } },
		"the copy fails": func() {
			fail := nth(2)
			copyContent = func(w io.Writer, r io.Reader) (int64, error) {
				if fail() {
					return 0, errBoom
				}
				return io.Copy(w, r)
			}
		},
		"the swap fails": func() {
			fail := nth(2)
			renameFile = func(a, b string) error {
				if fail() {
					return errBoom
				}
				return os.Rename(a, b)
			}
		},
		"the result does not verify": func() {
			fail := nth(2)
			copyContent = func(w io.Writer, r io.Reader) (int64, error) {
				if fail() {
					n, err := io.WriteString(w, "not a database") // a copy that succeeds with the wrong content
					return int64(n), err
				}
				return io.Copy(w, r)
			}
		},
	}
	for name, inject := range cases {
		reset()
		inject()
		if _, err := Restore(ctx, backup, db); err == nil {
			t.Errorf("%s: want an error", name)
		}
		reset()
		after, err := os.ReadFile(db)
		if err != nil || !bytes.Equal(after, before) {
			t.Errorf("%s: the original database must be back, byte for byte (err %v)", name, err)
		}
		entries, _ := filepath.Glob(db + ".*")
		for _, e := range entries {
			if strings.HasSuffix(e, ".restoring") {
				t.Errorf("%s: left %s", name, e)
			}
		}
	}
}

func TestRestore_ADatabaseThatCannotBeCheckpointedIsTreatedAsInUse(t *testing.T) {
	restoring(t)
	dir := t.TempDir()
	good := nexusDB(t, dir, "good.db")
	snap := filepath.Join(dir, "snap.db")
	if _, err := Backup(context.Background(), good, snap); err != nil {
		t.Fatal(err)
	}
	notDB := filepath.Join(dir, "target.db")
	_ = os.WriteFile(notDB, []byte("garbage that is not a database"), 0o600)
	if _, err := Restore(context.Background(), snap, notDB); err == nil || !strings.Contains(err.Error(), "in use") {
		t.Errorf("err = %v", err)
	}
	sqlOpen = func(string, string) (*sql.DB, error) { return nil, errBoom }
	good2 := nexusDB(t, dir, "good2.db")
	if err := ensureUnused(context.Background(), good2); err == nil {
		t.Error("the driver cannot open the database")
	}
}

func TestRollbackName_NeverReusesAnExistingCopy(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "nexus.db")
	now := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	first := rollbackName(db, now)
	_ = os.WriteFile(first, nil, 0o600)
	second := rollbackName(db, now)
	_ = os.WriteFile(second, nil, 0o600)
	third := rollbackName(db, now)
	if first == second || second == third || first == third {
		t.Errorf("names collide: %s %s %s", first, second, third)
	}
}

func TestRestore_WhenTheOldDatabaseCannotBePutBackTheErrorSaysWhereItIs(t *testing.T) {
	restoring(t)
	ctx := context.Background()
	dir := t.TempDir()
	db := nexusDB(t, dir, "nexus.db")
	backup := filepath.Join(dir, "snap.db")
	if _, err := Backup(ctx, db, backup); err != nil {
		t.Fatal(err)
	}
	// the swap and the roll back both fail; the first rename keeps the old database
	calls := 0
	renameFile = func(a, b string) error {
		calls++
		if calls == 1 {
			return os.Rename(a, b)
		}
		return errBoom
	}
	_, err := Restore(ctx, backup, db)
	if err == nil || !strings.Contains(err.Error(), "pre-restore") {
		t.Errorf("the error must say where the previous database is: %v", err)
	}
}

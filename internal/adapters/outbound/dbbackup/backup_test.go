package dbbackup_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nexus-orchestrator/internal/adapters/outbound/dbbackup"
	"nexus-orchestrator/internal/adapters/outbound/repo_sqlite"
	"nexus-orchestrator/internal/core/domain"
)

var bg = context.Background()

// seed makes a Nexus database holding one task per id and leaves it open when keepOpen is set.
func seed(t *testing.T, path string, keepOpen bool, ids ...string) *repo_sqlite.Repository {
	t.Helper()
	repo, err := repo_sqlite.New(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		if err := repo.Save(bg, domain.Task{ID: id, ProjectPath: "/p", Instruction: "task " + id, Status: domain.StatusQueued}); err != nil {
			t.Fatal(err)
		}
	}
	if !keepOpen {
		if err := repo.Close(); err != nil {
			t.Fatal(err)
		}
		return nil
	}
	return repo
}

func has(t *testing.T, path, id string) bool {
	t.Helper()
	repo, err := repo_sqlite.New(path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer repo.Close()
	_, err = repo.GetByID(bg, id)
	return err == nil
}

// guarantee: BK1
func TestBackup_ACopyOfARunningDatabaseHoldsEveryCommittedRowAndVerifies(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "nexus.db")
	live := seed(t, db, true, "a", "b") // the daemon's connection stays open, rows may still be only in the WAL
	defer live.Close()

	out := filepath.Join(dir, "backups", "snap.db")
	info, err := dbbackup.Backup(bg, db, out)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(out) // before anything opens it: opening a database touches it
	sum := sha256.Sum256(raw)
	if info.SHA256 != hex.EncodeToString(sum[:]) || info.Bytes != int64(len(raw)) || info.Tasks != 2 {
		t.Errorf("info = %+v", info)
	}
	if !has(t, out, "a") || !has(t, out, "b") {
		t.Error("the backup misses rows that were committed before it")
	}
	if st, _ := os.Stat(out); st.Mode().Perm() != 0o600 {
		t.Errorf("a backup holds credentials and must be private: mode %v", st.Mode().Perm())
	}
	if _, err := dbbackup.Backup(bg, db, out); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Errorf("an existing backup must not be overwritten: %v", err)
	}
	// the source is untouched
	if !has(t, db+"", "a") {
		t.Error("the source lost data")
	}
}

func TestBackup_RefusesAMissingOrForeignSource(t *testing.T) {
	dir := t.TempDir()
	if _, err := dbbackup.Backup(bg, filepath.Join(dir, "nope.db"), filepath.Join(dir, "o.db")); err == nil {
		t.Error("a missing database must be an error, not an empty backup")
	}
	foreign := filepath.Join(dir, "foreign.db")
	if err := os.WriteFile(foreign, []byte("not a database at all"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := dbbackup.Backup(bg, foreign, filepath.Join(dir, "o2.db")); err == nil {
		t.Error("a file that is not a database must be refused")
	}
	if _, err := os.Stat(filepath.Join(dir, "o2.db")); err == nil {
		t.Error("a failed backup must not leave a file behind")
	}
}

// guarantee: BK2
func TestRestore_ReplacesTheDatabaseAndKeepsTheOldOneAsARollbackCopy(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "nexus.db")
	seed(t, db, false, "old")
	snap := filepath.Join(dir, "snap.db")
	good := filepath.Join(dir, "good.db")
	seed(t, good, false, "kept")
	if _, err := dbbackup.Backup(bg, good, snap); err != nil {
		t.Fatal(err)
	}

	res, err := dbbackup.Restore(bg, snap, db)
	if err != nil {
		t.Fatal(err)
	}
	if !has(t, db, "kept") || has(t, db, "old") {
		t.Error("the database must now be the backup")
	}
	if res.RollbackPath == "" || !has(t, res.RollbackPath, "old") {
		t.Errorf("the previous database must survive as a rollback copy: %+v", res)
	}
	// rolling back is restoring the rollback copy
	if _, err := dbbackup.Restore(bg, res.RollbackPath, db); err != nil {
		t.Fatal(err)
	}
	if !has(t, db, "old") {
		t.Error("restoring the rollback copy must bring the old data back")
	}
}

// guarantee: BK3
func TestRestore_RefusesABadBackupAndAnInUseDatabaseAndChangesNothing(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "nexus.db")
	seed(t, db, false, "mine")
	before, _ := os.ReadFile(db)

	garbage := filepath.Join(dir, "garbage.db")
	_ = os.WriteFile(garbage, []byte("garbage"), 0o600)
	other := filepath.Join(dir, "other.db") // empty: SQLite opens it as a database with no tables
	if err := os.WriteFile(other, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, bad := range map[string]string{"garbage": garbage, "empty file": other, "missing": filepath.Join(dir, "none.db")} {
		if _, err := dbbackup.Restore(bg, bad, db); err == nil {
			t.Errorf("%s must be refused", name)
		}
	}
	after, _ := os.ReadFile(db)
	if !bytes.Equal(before, after) {
		t.Error("a refused restore changed the database")
	}

	// a daemon that still has the database open
	snap := filepath.Join(dir, "snap.db")
	if _, err := dbbackup.Backup(bg, db, snap); err != nil {
		t.Fatal(err)
	}
	live, err := repo_sqlite.New(db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := dbbackup.Restore(bg, snap, db); err == nil || !strings.Contains(err.Error(), "in use") {
		t.Errorf("a database that is open elsewhere must be refused: %v", err)
	}
	_ = live.Close()
	if _, err := dbbackup.Restore(bg, snap, db); err != nil {
		t.Errorf("once the daemon has stopped the restore works: %v", err)
	}
}

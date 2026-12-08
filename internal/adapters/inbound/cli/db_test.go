package cli

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"nexus-orchestrator/internal/adapters/outbound/repo_sqlite"
	"nexus-orchestrator/internal/core/domain"
)

func runDB(t *testing.T, args ...string) (string, error) {
	t.Helper()
	cmd := newDBCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.ExecuteContext(context.Background())
	return out.String(), err
}

func seededDB(t *testing.T, path string) {
	t.Helper()
	repo, err := repo_sqlite.New(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(context.Background(), domain.Task{ID: "t1", ProjectPath: "/p", Instruction: "i", Status: domain.StatusQueued}); err != nil {
		t.Fatal(err)
	}
	_ = repo.Close()
}

func TestDBCmd_BackupVerifyRestoreAndRollback(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "nexus.db")
	seededDB(t, db)
	snap := filepath.Join(dir, "snap.db")

	out, err := runDB(t, "backup", snap, "--db", db)
	if err != nil || !strings.Contains(out, "1 tasks") || !strings.Contains(out, "sha256") {
		t.Fatalf("backup: %v\n%s", err, out)
	}
	if out, err := runDB(t, "verify", snap); err != nil || !strings.Contains(out, "ok:") {
		t.Fatalf("verify: %v\n%s", err, out)
	}
	if _, err := runDB(t, "restore", snap, "--db", db); err == nil || !strings.Contains(err.Error(), "--yes") {
		t.Errorf("restore without --yes must refuse: %v", err)
	}
	out, err = runDB(t, "restore", snap, "--db", db, "--yes")
	if err != nil || !strings.Contains(out, "previous database kept at") || !strings.Contains(out, "to undo: nexus db restore") {
		t.Fatalf("restore: %v\n%s", err, out)
	}
}

func TestDBCmd_ErrorsAreReturned(t *testing.T) {
	dir := t.TempDir()
	if _, err := runDB(t, "backup", filepath.Join(dir, "o.db"), "--db", filepath.Join(dir, "missing.db")); err == nil {
		t.Error("backup of a missing database")
	}
	if _, err := runDB(t, "verify", filepath.Join(dir, "missing.db")); err == nil {
		t.Error("verify of a missing file")
	}
	if _, err := runDB(t, "restore", filepath.Join(dir, "missing.db"), "--db", filepath.Join(dir, "x.db"), "--yes"); err == nil {
		t.Error("restore of a missing backup")
	}
}

func TestDBPath_FlagThenEnvironmentThenTheDefault(t *testing.T) {
	t.Setenv("NEXUS_DB_PATH", "/env/nexus.db")
	if got := dbPath("/flag.db"); got != "/flag.db" {
		t.Errorf("flag: %q", got)
	}
	if got := dbPath(""); got != "/env/nexus.db" {
		t.Errorf("env: %q", got)
	}
	t.Setenv("NEXUS_DB_PATH", "")
	if got := dbPath(""); !strings.HasSuffix(got, "nexus.db") {
		t.Errorf("default: %q", got)
	}
}

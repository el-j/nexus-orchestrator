//go:build e2e

package e2e_test

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nexus-orchestrator/internal/adapters/outbound/dbbackup"
)

// guarantee: BK4
// A backup taken from the running daemon holds its tasks and brain; after the daemon is stopped the database
// can be replaced by it, the daemon then serves the backed-up data, and the database it replaced is kept.
func TestBackupOfARunningDaemonRestoresIntoANewOne(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "nexus.db")
	project := t.TempDir()
	d := startDaemon(t, nil, daemonOpts{db: db, home: t.TempDir()})
	d.waitHealthy()

	var draft struct {
		ID string `json:"id"`
	}
	if code := d.do(http.MethodPost, "/api/tasks/draft", map[string]any{"projectPath": project, "instruction": "before the backup"}, &draft); code != http.StatusCreated {
		t.Fatalf("draft: HTTP %d", code)
	}
	if code := d.do(http.MethodPost, "/api/brain/knowledge", map[string]any{"projectPath": project, "kind": "learning", "topic": "kept", "content": "BRAINMARKER survives"}, nil); code != http.StatusCreated {
		t.Fatalf("knowledge: HTTP %d", code)
	}

	snap := filepath.Join(dir, "snap.db")
	info, err := dbbackup.Backup(t.Context(), db, snap) // the daemon is still running
	if err != nil || info.Tasks < 1 {
		t.Fatalf("backup of the running daemon: %+v, %v", info, err)
	}
	// more work after the backup: it must be gone after the restore
	d.do(http.MethodPost, "/api/tasks/draft", map[string]any{"projectPath": project, "instruction": "after the backup"}, nil)

	if err := d.stop(); err != nil {
		t.Logf("stop: %v", err)
	}
	res, err := dbbackup.Restore(t.Context(), snap, db)
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	if res.RollbackPath == "" {
		t.Error("the replaced database must be kept")
	}

	d2 := startDaemon(t, nil, daemonOpts{db: db, home: t.TempDir()})
	d2.waitHealthy()
	var raw rawJSON
	d2.do(http.MethodGet, "/api/tasks/all", nil, &raw)
	if !strings.Contains(string(raw), "before the backup") || strings.Contains(string(raw), "after the backup") {
		t.Errorf("the restored daemon must hold exactly the backed-up tasks: %.300s", raw)
	}
	var found rawJSON
	d2.do(http.MethodGet, "/api/brain/search?projectPath="+project+"&q=BRAINMARKER", nil, &found)
	if !strings.Contains(string(found), "BRAINMARKER") {
		t.Errorf("the brain did not come back: %.300s", found)
	}
	if _, err := os.Stat(res.RollbackPath); err != nil {
		t.Errorf("rollback copy: %v", err)
	}
}

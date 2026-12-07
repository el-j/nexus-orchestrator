//go:build e2e

package e2e_test

import (
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"nexus-orchestrator/internal/adapters/outbound/dbbackup"
)

// guarantee: RB1
// The rollback drill of docs/rollout-safety.md, run against real daemons: back up, let the new version accept
// more work, stop it, restore the backup, start again. Everything accepted before the backup is still there and
// a client retrying a keyed submit gets the original task, not a duplicate; what was accepted after the backup
// is gone, which is why the procedure says to stop accepting work first.
func TestRollbackDrillKeepsAcceptedTasksAndKeyedRetries(t *testing.T) {
	dir := t.TempDir()
	db, home, project := filepath.Join(dir, "nexus.db"), t.TempDir(), t.TempDir()
	submit := func(d *daemon, key, instruction string) (int, string) {
		var out struct {
			TaskID string `json:"task_id"`
		}
		code := d.doWithHeader(http.MethodPost, "/api/tasks", map[string]any{"projectPath": project, "targetFile": "r.go", "instruction": instruction},
			map[string]string{"Idempotency-Key": key}, &out)
		return code, out.TaskID
	}

	old := startDaemon(t, nil, daemonOpts{db: db, home: home})
	old.waitHealthy()
	code, accepted := submit(old, "accepted-before", "accepted before the upgrade")
	if code != http.StatusCreated || accepted == "" {
		t.Fatalf("submit: HTTP %d", code)
	}
	snap := filepath.Join(dir, "pre-upgrade.db")
	if _, err := dbbackup.Backup(t.Context(), db, snap); err != nil { // step 1 of the procedure
		t.Fatal(err)
	}
	// the upgraded daemon keeps working and accepts a task the backup does not hold
	if code, _ := submit(old, "accepted-after", "accepted after the backup"); code != http.StatusCreated {
		t.Fatalf("submit after backup: HTTP %d", code)
	}
	_ = old.stop()

	if _, err := dbbackup.Restore(t.Context(), snap, db); err != nil { // the rollback
		t.Fatal(err)
	}
	back := startDaemon(t, nil, daemonOpts{db: db, home: home})
	back.waitHealthy()

	if code, id := submit(back, "accepted-before", "accepted before the upgrade"); code != http.StatusOK || id != accepted {
		t.Errorf("a keyed retry after the rollback = HTTP %d, task %q; want 200 and the original %q", code, id, accepted)
	}
	var raw rawJSON
	back.do(http.MethodGet, "/api/tasks/all", nil, &raw)
	if !strings.Contains(string(raw), "accepted before the upgrade") || strings.Contains(string(raw), "accepted after the backup") {
		t.Errorf("after the rollback the daemon must hold the pre-upgrade tasks only: %.300s", raw)
	}
}

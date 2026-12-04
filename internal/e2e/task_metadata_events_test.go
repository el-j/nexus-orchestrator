//go:build e2e

package e2e_test

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type metadataSSEEvent struct {
	ID     int64  `json:"id"`
	Type   string `json:"type"`
	TaskID string `json:"taskId"`
	Status string `json:"status"`
}

func metadataStream(t *testing.T, d *daemon, lastID int64) *bufio.Reader {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	t.Cleanup(cancel)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.http+"/api/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	if lastID > 0 {
		req.Header.Set("Last-Event-ID", strconv.FormatInt(lastID, 10))
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("open event stream: HTTP %d", resp.StatusCode)
	}
	return bufio.NewReader(resp.Body)
}

func nextMetadataEvent(t *testing.T, r *bufio.Reader, taskID string) metadataSSEEvent {
	t.Helper()
	var frameID int64
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			t.Fatalf("read event stream: %v", err)
		}
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), "id: "); ok {
			frameID, err = strconv.ParseInt(value, 10, 64)
			if err != nil {
				t.Fatal(err)
			}
		}
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), "data: "); ok {
			var event metadataSSEEvent
			if err := json.Unmarshal([]byte(value), &event); err != nil {
				t.Fatal(err)
			}
			if event.TaskID == taskID {
				if event.ID <= 0 || event.ID != frameID {
					t.Fatalf("SSE and JSON IDs differ: %d / %+v", frameID, event)
				}
				return event
			}
		}
	}
}

// Before TASK-668, PUT of draft metadata sent task.draft to a no-cursor live
// subscriber. It must still do so, now with the same durable ID on replay.
func TestDaemonMetadataEditPreservesLegacyStatusAndReplays(t *testing.T) {
	d := startDaemon(t, nil, daemonOpts{})
	d.waitHealthy()
	var draft struct {
		ID string `json:"id"`
	}
	if code := d.do(http.MethodPost, "/api/tasks/draft",
		map[string]string{"projectPath": t.TempDir(), "instruction": "before"}, &draft); code != http.StatusCreated {
		t.Fatalf("create draft: HTTP %d", code)
	}
	var before struct {
		ID int64 `json:"id"`
	}
	if code := d.do(http.MethodGet, "/api/events/latest", nil, &before); code != http.StatusOK || before.ID <= 0 {
		t.Fatalf("initial cursor: HTTP %d, ID %d", code, before.ID)
	}
	live := metadataStream(t, d, 0)
	if code := d.do(http.MethodPut, "/api/tasks/"+draft.ID,
		map[string]string{"instruction": "after"}, nil); code != http.StatusOK {
		t.Fatalf("update draft: HTTP %d", code)
	}
	first := nextMetadataEvent(t, live, draft.ID)
	if first.Type != "task.draft" || first.Status != "DRAFT" || first.ID <= before.ID {
		t.Fatalf("metadata live event = %+v after cursor %d", first, before.ID)
	}
	if code := d.do(http.MethodPut, "/api/tasks/"+draft.ID,
		map[string]string{"status": "BACKLOG"}, nil); code != http.StatusOK {
		t.Fatalf("transition draft: HTTP %d", code)
	}
	second := nextMetadataEvent(t, live, draft.ID)
	if second.Type != "task.backlog" || second.Status != "BACKLOG" || second.ID <= first.ID {
		t.Fatalf("status transition = %+v after %+v", second, first)
	}
	if code := d.do(http.MethodPut, "/api/tasks/missing",
		map[string]string{"instruction": "failed edit"}, nil); code != http.StatusNotFound {
		t.Fatalf("missing update: HTTP %d", code)
	}
	db, err := sql.Open("sqlite3", d.db)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TRIGGER reject_test_edit BEFORE UPDATE ON tasks
		BEGIN SELECT RAISE(ABORT, 'injected update failure'); END`); err != nil {
		t.Fatal(err)
	}
	if code := d.do(http.MethodPut, "/api/tasks/"+draft.ID,
		map[string]string{"instruction": "must roll back"}, nil); code != http.StatusBadRequest {
		t.Fatalf("injected failed edit: HTTP %d", code)
	}
	var persisted struct {
		Instruction string `json:"instruction"`
	}
	if code := d.do(http.MethodGet, "/api/tasks/"+draft.ID, nil, &persisted); code != http.StatusOK || persisted.Instruction != "after" {
		t.Fatalf("failed edit changed task: HTTP %d, %+v", code, persisted)
	}
	var latest struct {
		ID int64 `json:"id"`
	}
	d.do(http.MethodGet, "/api/events/latest", nil, &latest)
	if latest.ID != second.ID {
		t.Fatalf("failed edit changed cursor: %d, want %d", latest.ID, second.ID)
	}
	if _, err := db.Exec("DROP TRIGGER reject_test_edit"); err != nil {
		t.Fatal(err)
	}
	if code := d.do(http.MethodPut, "/api/tasks/"+draft.ID,
		map[string]string{"instruction": "final"}, nil); code != http.StatusOK {
		t.Fatalf("second metadata edit: HTTP %d", code)
	}
	third := nextMetadataEvent(t, live, draft.ID)
	if third.Type != "task.backlog" || third.Status != "BACKLOG" || third.ID != second.ID+1 {
		t.Fatalf("event after failed edit = %+v after %+v", third, second)
	}
	replayed := metadataStream(t, d, before.ID)
	for _, want := range []metadataSSEEvent{first, second, third} {
		if got := nextMetadataEvent(t, replayed, draft.ID); got != want {
			t.Fatalf("replayed event = %s, want %s", fmt.Sprint(got), fmt.Sprint(want))
		}
	}
}

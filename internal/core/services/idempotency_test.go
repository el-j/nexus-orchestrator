package services_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"nexus-orchestrator/internal/adapters/inbound/httpapi"
	"nexus-orchestrator/internal/adapters/inbound/mcp"
	"nexus-orchestrator/internal/adapters/outbound/fs_writer"
	"nexus-orchestrator/internal/adapters/outbound/repo_sqlite"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
	"nexus-orchestrator/internal/core/services"
)

type idempotencyFixture struct {
	repo *repo_sqlite.Repository
	orch *services.OrchestratorService
}

func newIdempotencyFixture(t *testing.T, path string) *idempotencyFixture {
	t.Helper()
	repo, err := repo_sqlite.New(path)
	if err != nil {
		t.Fatal(err)
	}
	orch := services.NewOrchestrator(
		services.NewDiscoveryService(), repo, fs_writer.New(), nil,
		services.WithDisableBackgroundWorkers(),
	)
	t.Cleanup(func() {
		orch.Stop()
		if err := repo.Close(); err != nil {
			t.Errorf("close repository: %v", err)
		}
	})
	return &idempotencyFixture{repo: repo, orch: orch}
}

func testSubmitTask(projectPath, instruction string) domain.Task {
	return domain.Task{ProjectPath: projectPath, TargetFile: "main.go", Instruction: instruction}
}

func TestIdempotentSubmitSequentialReplayAndConflict(t *testing.T) {
	fixture := newIdempotencyFixture(t, filepath.Join(t.TempDir(), "submit.db"))
	request := testSubmitTask(t.TempDir(), "create the same task")

	firstID, firstReplay, err := fixture.orch.SubmitTaskWithIdempotency(request, "submit-001")
	if err != nil || firstReplay {
		t.Fatalf("first submit: id=%q replay=%t err=%v", firstID, firstReplay, err)
	}
	canonicalVariant := request
	canonicalVariant.ProjectPath += "/."
	canonicalVariant.Command = domain.CommandAuto
	canonicalVariant.ContextFiles = []string{}
	canonicalVariant.Tags = []string{}
	canonicalVariant.DependsOn = []string{}
	replayID, replayed, err := fixture.orch.SubmitTaskWithIdempotency(canonicalVariant, "submit-001")
	if err != nil || !replayed || replayID != firstID {
		t.Fatalf("same request replay: id=%q replay=%t err=%v; want %q, true", replayID, replayed, err, firstID)
	}
	if _, _, err := fixture.orch.SubmitTaskWithIdempotency(testSubmitTask(request.ProjectPath, "different instruction"), "submit-001"); !errors.Is(err, domain.ErrIdempotencyConflict) {
		t.Fatalf("conflicting payload error = %v, want ErrIdempotencyConflict", err)
	}
	tasks, err := fixture.orch.GetAllTasks()
	if err != nil || len(tasks) != 1 {
		t.Fatalf("stored tasks = %d, err=%v; want exactly one", len(tasks), err)
	}
}

func TestIdempotentSubmitFingerprintIncludesAllPersistedFields(t *testing.T) {
	fixture := newIdempotencyFixture(t, filepath.Join(t.TempDir(), "all-fields.db"))
	request := testSubmitTask(t.TempDir(), "all persisted submit fields")
	request.WaitUntil = time.Date(2026, time.December, 4, 15, 30, 0, 123_000_000, time.UTC)

	firstID, replayed, err := fixture.orch.SubmitTaskWithIdempotency(request, "all-fields-key")
	if err != nil || replayed {
		t.Fatalf("first submit: id=%q replay=%t err=%v", firstID, replayed, err)
	}
	canonicalVariant := request
	canonicalVariant.WaitUntil = request.WaitUntil.In(time.FixedZone("UTC+2", 2*60*60)).Add(500 * time.Microsecond)
	replayID, replayed, err := fixture.orch.SubmitTaskWithIdempotency(canonicalVariant, "all-fields-key")
	if err != nil || !replayed || replayID != firstID {
		t.Fatalf("same payload replay: id=%q replay=%t err=%v; want %q, true", replayID, replayed, err, firstID)
	}

	changes := []struct {
		name   string
		change func(*domain.Task)
	}{
		{name: "logs", change: func(task *domain.Task) { task.Logs = "client logs" }},
		{name: "retry count", change: func(task *domain.Task) { task.RetryCount = 1 }},
		{name: "AI session ID", change: func(task *domain.Task) { task.AISessionID = "session-1" }},
		{name: "verification output", change: func(task *domain.Task) { task.VerificationOutput = "PASS" }},
		{name: "wait until", change: func(task *domain.Task) { task.WaitUntil = request.WaitUntil.Add(time.Second) }},
	}
	for _, change := range changes {
		t.Run(change.name, func(t *testing.T) {
			changed := request
			change.change(&changed)
			if _, _, err := fixture.orch.SubmitTaskWithIdempotency(changed, "all-fields-key"); !errors.Is(err, domain.ErrIdempotencyConflict) {
				t.Fatalf("changed %s error = %v, want ErrIdempotencyConflict", change.name, err)
			}
		})
	}
}

func TestIdempotentSubmitConcurrentDuplicatesCreateOneTask(t *testing.T) {
	fixture := newIdempotencyFixture(t, filepath.Join(t.TempDir(), "concurrent.db"))
	request := testSubmitTask(t.TempDir(), "concurrent duplicate")
	const attempts = 24
	type outcome struct {
		id       string
		replayed bool
		err      error
	}
	start := make(chan struct{})
	results := make(chan outcome, attempts)
	var wg sync.WaitGroup
	for range attempts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			id, replayed, err := fixture.orch.SubmitTaskWithIdempotency(request, "one-concurrent-key")
			results <- outcome{id: id, replayed: replayed, err: err}
		}()
	}
	close(start)
	wg.Wait()
	close(results)

	taskID := ""
	created := 0
	for result := range results {
		if result.err != nil {
			t.Fatalf("concurrent submit failed: %v", result.err)
		}
		if taskID == "" {
			taskID = result.id
		}
		if result.id != taskID {
			t.Fatalf("duplicate submit returned IDs %q and %q", taskID, result.id)
		}
		if !result.replayed {
			created++
		}
	}
	tasks, err := fixture.orch.GetAllTasks()
	if err != nil {
		t.Fatal(err)
	}
	if created != 1 || len(tasks) != 1 {
		t.Fatalf("created=%d stored=%d, want one task from %d callers", created, len(tasks), attempts)
	}
}

func TestIdempotencyPersistsAcrossRepositoryRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "restart.db")
	first := newIdempotencyFixture(t, path)
	request := testSubmitTask(t.TempDir(), "survive restart")
	taskID, replayed, err := first.orch.SubmitTaskWithIdempotency(request, "restart-key")
	if err != nil || replayed {
		t.Fatalf("initial submit: replay=%t err=%v", replayed, err)
	}
	first.orch.Stop()
	if err := first.repo.Close(); err != nil {
		t.Fatal(err)
	}

	secondRepo, err := repo_sqlite.New(path)
	if err != nil {
		t.Fatal(err)
	}
	secondOrch := services.NewOrchestrator(
		services.NewDiscoveryService(), secondRepo, fs_writer.New(), nil,
		services.WithDisableBackgroundWorkers(),
	)
	t.Cleanup(func() {
		secondOrch.Stop()
		_ = secondRepo.Close()
	})
	replayedID, replayed, err := secondOrch.SubmitTaskWithIdempotency(request, "restart-key")
	if err != nil || !replayed || replayedID != taskID {
		t.Fatalf("post-restart replay: id=%q replay=%t err=%v; want %q, true", replayedID, replayed, err, taskID)
	}
	task, err := secondOrch.GetTaskByIdempotencyKey("restart-key")
	if err != nil || task.ID != taskID {
		t.Fatalf("post-restart lookup: task=%q err=%v; want %q", task.ID, err, taskID)
	}
}

func TestExpiredIdempotencyKeyIsCleanedAndReusable(t *testing.T) {
	fixture := newIdempotencyFixture(t, filepath.Join(t.TempDir(), "expiry.db"))
	expiredTask := domain.Task{
		ID: "expired-task", ProjectPath: t.TempDir(), Instruction: "old request",
		Status: domain.StatusQueued, CreatedAt: time.Now().Add(-time.Hour), UpdatedAt: time.Now().Add(-time.Hour),
	}
	if _, _, err := fixture.repo.SaveTaskWithIdempotency(
		context.Background(), expiredTask, "submit", "expired-key", "old-fingerprint", time.Now().Add(-time.Minute),
	); err != nil {
		t.Fatal(err)
	}
	if _, err := fixture.orch.GetTaskByIdempotencyKey("expired-key"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expired lookup error = %v, want ErrNotFound", err)
	}
	newID, replayed, err := fixture.orch.SubmitTaskWithIdempotency(testSubmitTask(t.TempDir(), "new request"), "expired-key")
	if err != nil || replayed || newID == expiredTask.ID {
		t.Fatalf("expired key reuse: id=%q replay=%t err=%v", newID, replayed, err)
	}
}

func TestIdempotentPromotionReplaysOriginalResult(t *testing.T) {
	fixture := newIdempotencyFixture(t, filepath.Join(t.TempDir(), "promote.db"))
	taskID, err := fixture.orch.CreateDraft(domain.Task{ProjectPath: t.TempDir(), Instruction: "promote once"})
	if err != nil {
		t.Fatal(err)
	}
	first, replayed, err := fixture.orch.PromoteTaskWithIdempotency(taskID, "promote-001")
	if err != nil || replayed || !first.Promoted {
		t.Fatalf("first promote: result=%+v replay=%t err=%v", first, replayed, err)
	}
	second, replayed, err := fixture.orch.PromoteTaskWithIdempotency(taskID, "promote-001")
	if err != nil || !replayed || second != first {
		t.Fatalf("replayed promote: result=%+v replay=%t err=%v; want %+v", second, replayed, err, first)
	}
	task, err := fixture.orch.GetTask(taskID)
	if err != nil || task.Status != domain.StatusQueued {
		t.Fatalf("promoted task status=%q err=%v", task.Status, err)
	}
}

// stalePromotionRepo forces a real SQLite state-change failure after the
// service reads the draft, then holds that failure until another call commits.
type stalePromotionRepo struct {
	*repo_sqlite.Repository
	failed  chan error
	release chan struct{}
}

func (r *stalePromotionRepo) PromoteWithIdempotency(
	ctx context.Context, taskID, expectedStatus, key, hash, result string, expiry time.Time,
) (ports.IdempotencyRecord, bool, error) {
	ok, err := r.UpdateStatusIfCurrent(ctx, taskID, domain.TaskStatus(expectedStatus), domain.StatusBacklog)
	if err != nil || !ok {
		r.failed <- errors.New("failed to arrange stale task status")
		<-r.release
		return ports.IdempotencyRecord{}, false, errors.New("failed to arrange stale task status")
	}
	record, replayed, err := r.Repository.PromoteWithIdempotency(ctx, taskID, expectedStatus, key, hash, result, expiry)
	r.failed <- err
	<-r.release
	return record, replayed, err
}

func TestIdempotentPromotionConcurrentFailureRechecksCommittedRecord(t *testing.T) {
	for _, scenario := range []string{"same request", "different request", "no committed record"} {
		t.Run(scenario, func(t *testing.T) {
			fixture := newIdempotencyFixture(t, filepath.Join(t.TempDir(), "promotion-race.db"))
			taskID, err := fixture.orch.CreateDraft(domain.Task{ProjectPath: t.TempDir(), Instruction: "concurrent promotion"})
			if err != nil {
				t.Fatal(err)
			}
			otherID, err := fixture.orch.CreateDraft(domain.Task{ProjectPath: t.TempDir(), Instruction: "other promotion"})
			if err != nil {
				t.Fatal(err)
			}
			repo := &stalePromotionRepo{Repository: fixture.repo, failed: make(chan error, 1), release: make(chan struct{})}
			loser := services.NewOrchestrator(services.NewDiscoveryService(), repo, fs_writer.New(), nil, services.WithDisableBackgroundWorkers())
			t.Cleanup(loser.Stop)
			type outcome struct {
				result ports.PromoteResult
				replay bool
				err    error
			}
			done := make(chan outcome, 1)
			go func() {
				result, replay, err := loser.PromoteTaskWithIdempotency(taskID, "concurrent-promotion")
				done <- outcome{result, replay, err}
			}()
			// Always release the blocked call even if an assertion fails.
			t.Cleanup(func() {
				select {
				case <-repo.release:
				default:
					close(repo.release)
				}
				select {
				case <-done:
				case <-time.After(5 * time.Second):
					t.Error("promotion did not finish")
				}
			})
			select {
			case err := <-repo.failed:
				if err == nil || !strings.Contains(err.Error(), "task state changed during promotion") {
					t.Fatalf("expected SQLite state-change failure, got %v", err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("timed out waiting for stale promotion")
			}

			var original ports.PromoteResult
			if scenario != "no committed record" {
				winnerID := taskID
				if scenario == "different request" {
					winnerID = otherID
				}
				var replayed bool
				original, replayed, err = fixture.orch.PromoteTaskWithIdempotency(winnerID, "concurrent-promotion")
				if err != nil || replayed || !original.Promoted {
					t.Fatalf("winning promotion: result=%+v replay=%t err=%v", original, replayed, err)
				}
			}
			close(repo.release)
			var got outcome
			select {
			case got = <-done:
			case <-time.After(5 * time.Second):
				t.Fatal("timed out waiting for promotion replay")
			}
			// Return the received result for the cleanup's join.
			done <- got
			switch scenario {
			case "same request":
				if got.err != nil || !got.replay || got.result != original {
					t.Fatalf("concurrent replay: result=%+v replay=%t err=%v; want %+v", got.result, got.replay, got.err, original)
				}
			case "different request":
				if !errors.Is(got.err, domain.ErrIdempotencyConflict) || got.replay {
					t.Fatalf("concurrent conflict: replay=%t err=%v", got.replay, got.err)
				}
			case "no committed record":
				if got.err == nil || !strings.Contains(got.err.Error(), "task state changed during promotion") || got.replay {
					t.Fatalf("original promotion failure: replay=%t err=%v", got.replay, got.err)
				}
			}
			tasks, err := fixture.orch.GetAllTasks()
			if err != nil || len(tasks) != 2 {
				t.Fatalf("stored tasks=%d err=%v; want 2", len(tasks), err)
			}
			task, err := fixture.orch.GetTask(taskID)
			wantStatus := domain.StatusBacklog
			if scenario == "same request" {
				wantStatus = domain.StatusQueued
			}
			if err != nil || task.Status != wantStatus {
				t.Fatalf("task status=%s err=%v; want %s", task.Status, err, wantStatus)
			}
		})
	}
}

func TestSubmitWithoutKeyRemainsNonIdempotentAndInvalidKeyRejected(t *testing.T) {
	fixture := newIdempotencyFixture(t, filepath.Join(t.TempDir(), "legacy.db"))
	request := testSubmitTask(t.TempDir(), "legacy request")
	firstID, err := fixture.orch.SubmitTask(request)
	if err != nil {
		t.Fatal(err)
	}
	secondID, err := fixture.orch.SubmitTask(request)
	if err != nil {
		t.Fatal(err)
	}
	if firstID == secondID {
		t.Fatal("submissions without a key unexpectedly deduplicated")
	}
	if err := domain.ValidateIdempotencyKey(strings.Repeat("a", domain.MaxIdempotencyKeyLength)); err != nil {
		t.Errorf("maximum length key rejected: %v", err)
	}
	if err := domain.ValidateIdempotencyKey(strings.Repeat("a", domain.MaxIdempotencyKeyLength+1)); !errors.Is(err, domain.ErrInvalidIdempotencyKey) {
		t.Errorf("129-byte key error = %v, want ErrInvalidIdempotencyKey", err)
	}
	for _, invalid := range []string{"", "has space", "bad/key", "unicode-λ"} {
		if _, _, err := fixture.orch.SubmitTaskWithIdempotency(request, invalid); !errors.Is(err, domain.ErrInvalidIdempotencyKey) {
			t.Errorf("key %q: error=%v, want ErrInvalidIdempotencyKey", invalid, err)
		}
	}
}

func TestRESTIdempotencyStatusCodesAndLookup(t *testing.T) {
	fixture := newIdempotencyFixture(t, filepath.Join(t.TempDir(), "rest.db"))
	server := httptest.NewServer(httpapi.NewServer(fixture.orch, nil, nil).Handler())
	defer server.Close()
	payload := testSubmitTask(t.TempDir(), "REST idempotent request")
	body, _ := json.Marshal(payload)
	request := func(method, path, key string, payload []byte) *http.Response {
		t.Helper()
		req, err := http.NewRequest(method, server.URL+path, bytes.NewReader(payload))
		if err != nil {
			t.Fatal(err)
		}
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}

	first := request(http.MethodPost, "/api/tasks", "rest-key", body)
	var created struct {
		TaskID string `json:"task_id"`
	}
	if err := json.NewDecoder(first.Body).Decode(&created); err != nil {
		first.Body.Close()
		t.Fatal(err)
	}
	first.Body.Close()
	if first.StatusCode != http.StatusCreated {
		t.Fatalf("first submit status %d, want 201", first.StatusCode)
	}
	replay := request(http.MethodPost, "/api/tasks", "rest-key", body)
	if replay.StatusCode != http.StatusOK {
		t.Errorf("replay status %d, want 200", replay.StatusCode)
	}
	replay.Body.Close()
	conflictingPayload, _ := json.Marshal(testSubmitTask(payload.ProjectPath, "different REST request"))
	conflict := request(http.MethodPost, "/api/tasks", "rest-key", conflictingPayload)
	if conflict.StatusCode != http.StatusConflict {
		t.Errorf("conflicting request status %d, want 409", conflict.StatusCode)
	}
	conflict.Body.Close()
	invalid := request(http.MethodPost, "/api/tasks", "invalid/key", body)
	if invalid.StatusCode != http.StatusBadRequest {
		t.Errorf("invalid key status %d, want 400", invalid.StatusCode)
	}
	invalid.Body.Close()
	found := request(http.MethodGet, "/api/tasks/by-key/rest-key", "", nil)
	if found.StatusCode != http.StatusOK {
		t.Errorf("lookup status %d, want 200", found.StatusCode)
	}
	found.Body.Close()
	missing := request(http.MethodGet, "/api/tasks/by-key/not-found", "", nil)
	if missing.StatusCode != http.StatusNotFound {
		t.Errorf("unknown lookup status %d, want 404", missing.StatusCode)
	}
	missing.Body.Close()
	draftID, err := fixture.orch.CreateDraft(domain.Task{ProjectPath: t.TempDir(), Instruction: "REST promotion replay"})
	if err != nil {
		t.Fatal(err)
	}
	crossOperation := request(http.MethodPost, "/api/tasks/"+draftID+"/promote", "rest-key", nil)
	if crossOperation.StatusCode != http.StatusConflict {
		t.Errorf("cross-operation key reuse status %d, want 409", crossOperation.StatusCode)
	}
	crossOperation.Body.Close()
	promote := request(http.MethodPost, "/api/tasks/"+draftID+"/promote", "rest-promote-key", nil)
	if promote.StatusCode != http.StatusOK {
		t.Errorf("first promotion status %d, want 200", promote.StatusCode)
	}
	promote.Body.Close()
	promoteReplay := request(http.MethodPost, "/api/tasks/"+draftID+"/promote", "rest-promote-key", nil)
	if promoteReplay.StatusCode != http.StatusOK {
		t.Errorf("promotion replay status %d, want 200", promoteReplay.StatusCode)
	}
	promoteReplay.Body.Close()
	if created.TaskID == "" {
		t.Fatal("REST submit did not return task_id")
	}
}

func TestMCPIdempotencyArgumentAndLookupBehavior(t *testing.T) {
	fixture := newIdempotencyFixture(t, filepath.Join(t.TempDir(), "mcp.db"))
	server := httptest.NewServer(mcp.NewMcpServer(fixture.orch, nil))
	defer server.Close()
	call := func(id int, name string, args map[string]any) (*http.Response, struct {
		Result *struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
		Error *struct {
			Code int `json:"code"`
		} `json:"error"`
	}) {
		t.Helper()
		payload, err := json.Marshal(map[string]any{
			"jsonrpc": "2.0", "id": id, "method": "tools/call",
			"params": map[string]any{"name": name, "arguments": args},
		})
		if err != nil {
			t.Fatal(err)
		}
		resp, err := http.Post(server.URL+"/mcp", "application/json", bytes.NewReader(payload))
		if err != nil {
			t.Fatal(err)
		}
		var decoded struct {
			Result *struct {
				Content []struct {
					Text string `json:"text"`
				} `json:"content"`
			} `json:"result"`
			Error *struct {
				Code int `json:"code"`
			} `json:"error"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
			resp.Body.Close()
			t.Fatal(err)
		}
		return resp, decoded
	}
	args := map[string]any{"projectPath": t.TempDir(), "instruction": "MCP idempotency", "idempotencyKey": "mcp-key"}
	first, firstBody := call(1, "submit_task", args)
	if firstBody.Error != nil {
		t.Fatalf("MCP submit error code %d", firstBody.Error.Code)
	}
	first.Body.Close()
	replay, replayBody := call(2, "submit_task", args)
	if replayBody.Error != nil {
		t.Fatalf("MCP replay error code %d", replayBody.Error.Code)
	}
	replay.Body.Close()
	found, foundBody := call(3, "get_task_by_key", map[string]any{"idempotencyKey": "mcp-key"})
	if foundBody.Error != nil || foundBody.Result == nil {
		t.Fatalf("MCP lookup: response=%+v", foundBody)
	}
	found.Body.Close()
	unknown, unknownBody := call(4, "get_task_by_key", map[string]any{"idempotencyKey": "unknown-key"})
	if unknownBody.Error == nil || unknownBody.Error.Code != -32004 {
		t.Errorf("unknown MCP lookup error=%v, want -32004", unknownBody.Error)
	}
	unknown.Body.Close()
	invalid, invalidBody := call(5, "submit_task", map[string]any{
		"projectPath": t.TempDir(), "instruction": "bad key", "idempotencyKey": "bad/key",
	})
	if invalidBody.Error == nil || invalidBody.Error.Code != -32602 {
		t.Errorf("invalid MCP key error=%v, want -32602", invalidBody.Error)
	}
	invalid.Body.Close()

	draftID, err := fixture.orch.CreateDraft(domain.Task{ProjectPath: t.TempDir(), Instruction: "promote via MCP"})
	if err != nil {
		t.Fatal(err)
	}
	promoteArgs := map[string]any{"id": draftID, "idempotencyKey": "mcp-promote-key"}
	promoted, promotedBody := call(6, "promote_task", promoteArgs)
	if promotedBody.Error != nil {
		t.Fatalf("MCP promote error code %d", promotedBody.Error.Code)
	}
	promoted.Body.Close()
	promotedAgain, promotedAgainBody := call(7, "promote_task", promoteArgs)
	if promotedAgainBody.Error != nil {
		t.Fatalf("MCP promote replay error code %d", promotedAgainBody.Error.Code)
	}
	promotedAgain.Body.Close()
	if first.StatusCode != http.StatusOK || replay.StatusCode != http.StatusOK {
		t.Errorf("MCP HTTP transport statuses = %d, %d", first.StatusCode, replay.StatusCode)
	}
}

package services_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"

	"nexus-orchestrator/internal/adapters/outbound/fs_workspace"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
	"nexus-orchestrator/internal/core/services"
)

// scriptedIdemRepo is a task repository whose idempotency capability is scripted per test.
// Unset hooks behave like an empty store.
type scriptedIdemRepo struct {
	*faultyRepo
	finds      int
	find       func(call int) (ports.IdempotencyRecord, error)
	save       func() (ports.IdempotencyRecord, bool, error)
	promote    func() (ports.IdempotencyRecord, bool, error)
	byKey      func() (domain.Task, error)
	cleanup    func() error
	lastSave   domain.Task
	lastExpiry time.Time
}

func (s *scriptedIdemRepo) FindIdempotency(context.Context, string) (ports.IdempotencyRecord, error) {
	s.finds++
	if s.find != nil {
		return s.find(s.finds)
	}
	return ports.IdempotencyRecord{}, domain.ErrNotFound
}

func (s *scriptedIdemRepo) SaveTaskWithIdempotency(_ context.Context, task domain.Task, _, _, _ string, expiresAt time.Time) (ports.IdempotencyRecord, bool, error) {
	s.lastSave, s.lastExpiry = task, expiresAt
	if s.save != nil {
		return s.save()
	}
	return ports.IdempotencyRecord{TaskID: task.ID}, false, nil
}

func (s *scriptedIdemRepo) PromoteWithIdempotency(context.Context, string, string, string, string, string, time.Time) (ports.IdempotencyRecord, bool, error) {
	if s.promote != nil {
		return s.promote()
	}
	return ports.IdempotencyRecord{}, false, nil
}

func (s *scriptedIdemRepo) GetTaskByIdempotencyKey(context.Context, string) (domain.Task, error) {
	if s.byKey != nil {
		return s.byKey()
	}
	return domain.Task{}, domain.ErrNotFound
}

func (s *scriptedIdemRepo) CleanupExpiredIdempotency(context.Context, time.Time) error {
	if s.cleanup != nil {
		return s.cleanup()
	}
	return nil
}

func newScriptedOrch(t *testing.T, opts ...services.Option) (*services.OrchestratorService, *scriptedIdemRepo) {
	t.Helper()
	repo := &scriptedIdemRepo{faultyRepo: newFaultyRepo()}
	opts = append([]services.Option{services.WithDisableBackgroundWorkers()}, opts...)
	orch := services.NewOrchestrator(services.NewDiscoveryService(), repo, &noopWriter{}, nil, opts...)
	t.Cleanup(orch.Stop)
	return orch, repo
}

// promoteHash is the persisted fingerprint of a promotion; keys stored by older
// daemons must keep matching it.
func promoteHash(taskID string) string {
	sum := sha256.Sum256([]byte(`{"operation":"promote","request":{"taskId":"` + taskID + `"}}`))
	return hex.EncodeToString(sum[:])
}

func promoteRecord(taskID, resultJSON string) ports.IdempotencyRecord {
	return ports.IdempotencyRecord{Operation: "promote", RequestSHA256: promoteHash(taskID), ResultJSON: resultJSON}
}

func TestSubmitWithIdempotencyRejections(t *testing.T) {
	good := domain.Task{ProjectPath: t.TempDir(), TargetFile: "a.go", Instruction: "i"}
	cases := []struct {
		name  string
		task  func() domain.Task
		setup func(*scriptedIdemRepo)
		want  string
	}{
		{"invalid command", func() domain.Task { x := good; x.Command = "bogus"; return x }, nil, "invalid command type"},
		{"unrepresentable wait time", func() domain.Task { x := good; x.WaitUntil = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC); return x }, nil, "canonicalize request"},
		{"lookup failure", func() domain.Task { return good }, func(r *scriptedIdemRepo) {
			r.find = func(int) (ports.IdempotencyRecord, error) { return ports.IdempotencyRecord{}, errInjected }
		}, "find idempotency key"},
		{"output capture unsupported", func() domain.Task { x := good; x.CaptureOutput, x.Agentic = true, true; return x }, nil, "output"},
		{"queue admission", func() domain.Task { return good }, func(r *scriptedIdemRepo) { r.set("GetPending", true) }, "queue"},
		{"save failure", func() domain.Task { return good }, func(r *scriptedIdemRepo) {
			r.save = func() (ports.IdempotencyRecord, bool, error) { return ports.IdempotencyRecord{}, false, errInjected }
		}, "save idempotent task"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			orch, repo := newScriptedOrch(t)
			if tc.setup != nil {
				tc.setup(repo)
			}
			_, replayed, err := orch.SubmitTaskWithIdempotency(tc.task(), "key-1")
			if err == nil || replayed || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, replayed = %t, want error containing %q", err, replayed, tc.want)
			}
		})
	}
}

func TestSubmitWithIdempotencyDefaultsCommandAndReplaysSave(t *testing.T) {
	orch, repo := newScriptedOrch(t)
	task := domain.Task{ProjectPath: t.TempDir(), TargetFile: "a.go", Instruction: "i"}
	id, replayed, err := orch.SubmitTaskWithIdempotency(task, "key-1")
	if err != nil || replayed || id == "" || repo.lastSave.Command != domain.CommandAuto {
		t.Fatalf("id=%q replayed=%t err=%v command=%q", id, replayed, err, repo.lastSave.Command)
	}
	repo.save = func() (ports.IdempotencyRecord, bool, error) {
		return ports.IdempotencyRecord{TaskID: "winner"}, true, nil
	}
	id, replayed, err = orch.SubmitTaskWithIdempotency(task, "key-2")
	if err != nil || !replayed || id != "winner" {
		t.Fatalf("lost race: id=%q replayed=%t err=%v", id, replayed, err)
	}
}

func TestIdempotencyUnsupportedRepository(t *testing.T) {
	orch, _, _ := newFaultyOrch(t)
	task := domain.Task{ProjectPath: t.TempDir(), TargetFile: "a.go", Instruction: "i"}
	if _, _, err := orch.SubmitTaskWithIdempotency(task, "key-1"); !errors.Is(err, domain.ErrIdempotencyUnsupported) {
		t.Errorf("submit error = %v", err)
	}
	if _, _, err := orch.PromoteTaskWithIdempotency("t", "key-1"); !errors.Is(err, domain.ErrIdempotencyUnsupported) {
		t.Errorf("promote error = %v", err)
	}
	if _, err := orch.GetTaskByIdempotencyKey("key-1"); !errors.Is(err, domain.ErrIdempotencyUnsupported) {
		t.Errorf("lookup error = %v", err)
	}
}

func TestGetTaskByIdempotencyKeyErrors(t *testing.T) {
	orch, repo := newScriptedOrch(t)
	if _, err := orch.GetTaskByIdempotencyKey("bad key!"); !errors.Is(err, domain.ErrInvalidIdempotencyKey) {
		t.Errorf("invalid key error = %v", err)
	}
	repo.cleanup = func() error { return errInjected }
	if _, err := orch.GetTaskByIdempotencyKey("key-1"); !errors.Is(err, errInjected) {
		t.Errorf("cleanup error = %v", err)
	}
	repo.cleanup = nil
	if _, err := orch.GetTaskByIdempotencyKey("key-1"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("missing key error = %v", err)
	}
	repo.byKey = func() (domain.Task, error) { return domain.Task{ID: "t"}, nil }
	if task, err := orch.GetTaskByIdempotencyKey("key-1"); err != nil || task.ID != "t" {
		t.Errorf("lookup = %+v, %v", task, err)
	}
}

func TestPromoteWithIdempotencyRejections(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	policy, err := fs_workspace.New([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name  string
		opts  []services.Option
		task  domain.Task
		setup func(*scriptedIdemRepo)
		want  string
	}{
		{"missing task", nil, domain.Task{}, nil, "promote task"},
		{"outside workspace", []services.Option{services.WithWorkspaces(policy)},
			domain.Task{ID: "t", ProjectPath: outside, Status: domain.StatusDraft}, nil, "promote task"},
		{"already queued", nil, domain.Task{ID: "t", Status: domain.StatusQueued}, nil, "cannot promote task with status"},
		{"output capture unsupported", nil,
			domain.Task{ID: "t", Status: domain.StatusDraft, CaptureOutput: true, Agentic: true}, nil, "output"},
		{"queue admission", nil, domain.Task{ID: "t", Status: domain.StatusDraft},
			func(r *scriptedIdemRepo) { r.set("GetPending", true) }, "queue"},
		{"store failure", nil, domain.Task{ID: "t", Status: domain.StatusDraft}, func(r *scriptedIdemRepo) {
			r.promote = func() (ports.IdempotencyRecord, bool, error) { return ports.IdempotencyRecord{}, false, errInjected }
		}, "promote task"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			orch, repo := newScriptedOrch(t, tc.opts...)
			if tc.task.ID != "" {
				if err := repo.memRepo.Save(context.Background(), tc.task); err != nil {
					t.Fatal(err)
				}
			}
			if tc.setup != nil {
				tc.setup(repo)
			}
			_, replayed, err := orch.PromoteTaskWithIdempotency("t", "key-1")
			if err == nil || replayed || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, replayed = %t, want error containing %q", err, replayed, tc.want)
			}
		})
	}
}

func TestPromoteWithIdempotencyReplays(t *testing.T) {
	const stored = `{"promoted":true,"warning":"w"}`
	refusals := map[string]func(*scriptedIdemRepo){
		"task already advanced": nil,
		"queue full":            func(r *scriptedIdemRepo) { r.set("GetPending", true) },
		"store refused": func(r *scriptedIdemRepo) {
			r.promote = func() (ports.IdempotencyRecord, bool, error) { return ports.IdempotencyRecord{}, false, errInjected }
		},
	}
	for name, setup := range refusals {
		t.Run(name, func(t *testing.T) {
			orch, repo := newScriptedOrch(t)
			status := domain.StatusDraft
			if setup == nil {
				status = domain.StatusQueued
			}
			if err := repo.memRepo.Save(context.Background(), domain.Task{ID: "t", Status: status}); err != nil {
				t.Fatal(err)
			}
			if setup != nil {
				setup(repo)
			}
			// The first lookup finds nothing; the retry after the refusal finds the winner's record.
			repo.find = func(call int) (ports.IdempotencyRecord, error) {
				if call == 1 {
					return ports.IdempotencyRecord{}, domain.ErrNotFound
				}
				return promoteRecord("t", stored), nil
			}
			result, replayed, err := orch.PromoteTaskWithIdempotency("t", "key-1")
			if err != nil || !replayed || !result.Promoted || result.Warning != "w" {
				t.Fatalf("result=%+v replayed=%t err=%v", result, replayed, err)
			}
		})
	}
}

func TestPromoteWithIdempotencyReplayFailures(t *testing.T) {
	t.Run("lookup after refusal fails", func(t *testing.T) {
		orch, repo := newScriptedOrch(t)
		if err := repo.memRepo.Save(context.Background(), domain.Task{ID: "t", Status: domain.StatusQueued}); err != nil {
			t.Fatal(err)
		}
		repo.find = func(call int) (ports.IdempotencyRecord, error) {
			if call == 1 {
				return ports.IdempotencyRecord{}, domain.ErrNotFound
			}
			return ports.IdempotencyRecord{}, errInjected
		}
		if _, replayed, err := orch.PromoteTaskWithIdempotency("t", "key-1"); !errors.Is(err, errInjected) || replayed {
			t.Fatalf("replayed=%t err=%v", replayed, err)
		}
	})
	t.Run("stored result is corrupt", func(t *testing.T) {
		orch, repo := newScriptedOrch(t)
		repo.find = func(int) (ports.IdempotencyRecord, error) { return promoteRecord("t", "{not json"), nil }
		if _, replayed, err := orch.PromoteTaskWithIdempotency("t", "key-1"); err == nil || replayed {
			t.Fatalf("replayed=%t err=%v", replayed, err)
		}
	})
	t.Run("store replays a corrupt result", func(t *testing.T) {
		orch, repo := newScriptedOrch(t)
		if err := repo.memRepo.Save(context.Background(), domain.Task{ID: "t", Status: domain.StatusDraft}); err != nil {
			t.Fatal(err)
		}
		repo.promote = func() (ports.IdempotencyRecord, bool, error) {
			return ports.IdempotencyRecord{ResultJSON: "{not json"}, true, nil
		}
		if _, replayed, err := orch.PromoteTaskWithIdempotency("t", "key-1"); err == nil || replayed {
			t.Fatalf("replayed=%t err=%v", replayed, err)
		}
	})
	t.Run("store replays a good result", func(t *testing.T) {
		orch, repo := newScriptedOrch(t)
		if err := repo.memRepo.Save(context.Background(), domain.Task{ID: "t", Status: domain.StatusDraft}); err != nil {
			t.Fatal(err)
		}
		repo.promote = func() (ports.IdempotencyRecord, bool, error) {
			return ports.IdempotencyRecord{ResultJSON: `{"promoted":true}`}, true, nil
		}
		if result, replayed, err := orch.PromoteTaskWithIdempotency("t", "key-1"); err != nil || !replayed || !result.Promoted {
			t.Fatalf("result=%+v replayed=%t err=%v", result, replayed, err)
		}
	})
}

func TestIdempotencyLookupConflictAndCleanupFailure(t *testing.T) {
	orch, repo := newScriptedOrch(t)
	repo.find = func(int) (ports.IdempotencyRecord, error) {
		return ports.IdempotencyRecord{Operation: "submit", RequestSHA256: "other"}, nil
	}
	if _, _, err := orch.PromoteTaskWithIdempotency("t", "key-1"); !errors.Is(err, domain.ErrIdempotencyConflict) {
		t.Errorf("conflict error = %v", err)
	}
	repo.cleanup = func() error { return errInjected }
	if _, _, err := orch.PromoteTaskWithIdempotency("t", "key-1"); !errors.Is(err, errInjected) {
		t.Errorf("cleanup error = %v", err)
	}
	if _, _, err := orch.PromoteTaskWithIdempotency("t", "bad key!"); !errors.Is(err, domain.ErrInvalidIdempotencyKey) {
		t.Errorf("invalid key error = %v", err)
	}
}

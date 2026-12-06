package services_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/services"
)

// scriptedOutputRepo adds the durable task-output capability to a faulty task store.
type scriptedOutputRepo struct {
	*faultyRepo
	get      func(taskID string) (domain.TaskOutput, error)
	complete func(domain.TaskOutput) error
	saved    []domain.TaskOutput
}

func (s *scriptedOutputRepo) CompleteWithOutput(_ context.Context, output domain.TaskOutput) error {
	if s.complete != nil {
		if err := s.complete(output); err != nil {
			return err
		}
	}
	s.saved = append(s.saved, output)
	return nil
}

func (s *scriptedOutputRepo) GetTaskOutput(_ context.Context, taskID string) (domain.TaskOutput, error) {
	return s.get(taskID)
}

func newOutputOrch(t *testing.T) (*services.OrchestratorService, *scriptedOutputRepo) {
	t.Helper()
	repo := &scriptedOutputRepo{faultyRepo: newFaultyRepo()}
	orch := services.NewOrchestrator(services.NewDiscoveryService(), repo, &noopWriter{}, nil, services.WithDisableBackgroundWorkers())
	t.Cleanup(orch.Stop)
	return orch, repo
}

func TestGetTaskOutputByStatus(t *testing.T) {
	cases := []struct {
		status domain.TaskStatus
		want   error
	}{
		{domain.StatusQueued, domain.ErrTaskOutputNotTerminal},
		{domain.StatusProcessing, domain.ErrTaskOutputNotTerminal},
		{domain.StatusWaiting, domain.ErrTaskOutputNotTerminal},
		{domain.StatusDraft, domain.ErrTaskOutputNotTerminal},
		{domain.StatusBacklog, domain.ErrTaskOutputNotTerminal},
		{domain.TaskStatus("SOMETHING_ELSE"), domain.ErrTaskOutputNotTerminal},
		{domain.StatusCancelled, domain.ErrTaskOutputCancelled},
		{domain.StatusFailed, domain.ErrTaskOutputFailed},
		{domain.StatusTooLarge, domain.ErrTaskOutputFailed},
		{domain.StatusNoProvider, domain.ErrTaskOutputFailed},
	}
	for _, tc := range cases {
		t.Run(string(tc.status), func(t *testing.T) {
			orch, repo := newOutputOrch(t)
			seedTask(t, repo.faultyRepo, "t", tc.status)
			if _, err := orch.GetTaskOutput("t"); !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestGetTaskOutputOfCompletedTask(t *testing.T) {
	good := domain.TaskOutput{TaskID: "t", Content: "hello"}
	cases := []struct {
		name    string
		capture bool
		get     func(string) (domain.TaskOutput, error)
		want    error
	}{
		{"capture was not requested", false, nil, domain.ErrTaskOutputUnavailable},
		{"nothing stored", true, func(string) (domain.TaskOutput, error) { return domain.TaskOutput{}, domain.ErrTaskOutputUnavailable }, domain.ErrTaskOutputUnavailable},
		{"storage failure", true, func(string) (domain.TaskOutput, error) { return domain.TaskOutput{}, errInjected }, domain.ErrTaskOutputStorage},
		{"snapshot of another task", true, func(string) (domain.TaskOutput, error) { return domain.TaskOutput{TaskID: "other"}, nil }, domain.ErrTaskOutputStorage},
		{"stored", true, func(string) (domain.TaskOutput, error) { return good, nil }, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			orch, repo := newOutputOrch(t)
			repo.get = tc.get
			if err := repo.memRepo.Save(context.Background(), domain.Task{ID: "t", Status: domain.StatusCompleted, CaptureOutput: tc.capture}); err != nil {
				t.Fatal(err)
			}
			output, err := orch.GetTaskOutput("t")
			if !errors.Is(err, tc.want) || (tc.want == nil && output.Content != "hello") {
				t.Fatalf("output = %+v, error = %v, want %v", output, err, tc.want)
			}
		})
	}
	t.Run("missing task", func(t *testing.T) {
		orch, _ := newOutputOrch(t)
		if _, err := orch.GetTaskOutput("missing"); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("error = %v", err)
		}
	})
	t.Run("store without output support", func(t *testing.T) {
		orch, repo, _ := newFaultyOrch(t)
		if err := repo.memRepo.Save(context.Background(), domain.Task{ID: "t", Status: domain.StatusCompleted, CaptureOutput: true}); err != nil {
			t.Fatal(err)
		}
		if _, err := orch.GetTaskOutput("t"); !errors.Is(err, domain.ErrTaskOutputStorage) {
			t.Fatalf("error = %v", err)
		}
	})
}

func TestMarkCompletedWithCapturedOutput(t *testing.T) {
	big := strings.Repeat("x", domain.MaxTaskOutputBytes+1)
	cases := []struct {
		name       string
		output     []string
		complete   func(domain.TaskOutput) error
		wantOK     bool
		wantStatus domain.TaskStatus
		wantLog    string
	}{
		{"no output produced", nil, nil, false, domain.StatusFailed, "failed to persist captured task output"},
		{"invalid UTF-8", []string{"\xff\xfe"}, nil, false, domain.StatusFailed, "not valid UTF-8"},
		{"too large", []string{big}, nil, false, domain.StatusFailed, "exceeds the"},
		{"storage failure", []string{"ok"}, func(domain.TaskOutput) error { return errInjected }, false, domain.StatusFailed, "failed to persist captured task output"},
		{"task changed meanwhile", []string{"ok"}, func(domain.TaskOutput) error { return domain.ErrTaskStateChanged }, false, domain.StatusProcessing, ""},
		{"task deleted meanwhile", []string{"ok"}, func(domain.TaskOutput) error { return domain.ErrNotFound }, false, domain.StatusProcessing, ""},
		{"stored", []string{"ok"}, nil, true, domain.StatusProcessing, "done"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			orch, repo := newOutputOrch(t)
			repo.complete = tc.complete
			task := domain.Task{ID: "t", Status: domain.StatusProcessing, CaptureOutput: true}
			if err := repo.memRepo.Save(context.Background(), task); err != nil {
				t.Fatal(err)
			}
			if ok := orch.MarkCompleted(task, "done", "line", tc.output...); ok != tc.wantOK {
				t.Fatalf("MarkCompleted = %t, want %t", ok, tc.wantOK)
			}
			got, err := repo.memRepo.GetByID(context.Background(), "t")
			if err != nil || got.Status != tc.wantStatus || !strings.Contains(got.Logs, tc.wantLog) {
				t.Fatalf("task = %+v (%v), want status %s and log containing %q", got, err, tc.wantStatus, tc.wantLog)
			}
			if tc.wantOK && (len(repo.saved) != 1 || repo.saved[0].SHA256 == "" || repo.saved[0].ByteLength != 2) {
				t.Fatalf("saved snapshots = %+v", repo.saved)
			}
		})
	}
	t.Run("store without output support", func(t *testing.T) {
		orch, repo, _ := newFaultyOrch(t)
		task := domain.Task{ID: "t", Status: domain.StatusProcessing, CaptureOutput: true}
		if err := repo.memRepo.Save(context.Background(), task); err != nil {
			t.Fatal(err)
		}
		if orch.MarkCompleted(task, "done", "line", "ok") {
			t.Fatal("completed without a place to store the output")
		}
	})
}

func TestSubmitCaptureNeedsOutputStorage(t *testing.T) {
	task := domain.Task{ProjectPath: t.TempDir(), TargetFile: "a.go", Instruction: "i", CaptureOutput: true}
	withStorage, _ := newOutputOrch(t)
	if _, err := withStorage.SubmitTask(task); err != nil {
		t.Errorf("submit with output storage: %v", err)
	}
	withoutStorage, _, _ := newFaultyOrch(t)
	if _, err := withoutStorage.SubmitTask(task); !errors.Is(err, domain.ErrTaskOutputStorage) {
		t.Errorf("submit without output storage: %v", err)
	}
}

// A task that heals through correction turns and then cannot store its captured output must fail,
// not report success: the capture is the point of the opt-in.
func TestHealedTaskFailsWhenItsCapturedOutputCannotBeStored(t *testing.T) {
	llm := &scriptLLM{name: "Fast", alive: true, model: "m", replies: []string{"first", "second"}}
	var runs int
	runner := &mockCommandRunner{runFunc: func(context.Context, string, string) (string, error) {
		runs++
		if runs == 1 {
			return "boom", errors.New("tests failed")
		}
		return "ok", nil
	}}
	e := newEngine(t, &contextWriter{}, nil, runner, llm)
	id := e.queue(domain.Task{Instruction: "captured", TargetFile: "a.go", VerificationCommand: "go test", MaxCorrectionTurns: 2, CaptureOutput: true})
	got := e.runOne(id, domain.StatusFailed)
	if !strings.Contains(got.Logs, "failed to persist captured task output") {
		t.Errorf("logs = %q", got.Logs)
	}
}

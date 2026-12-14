package services_test

import (
	"context"
	"errors"
	"testing"

	"nexus-orchestrator/internal/adapters/outbound/fs_writer"
	"nexus-orchestrator/internal/adapters/outbound/repo_sqlite"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
	"nexus-orchestrator/internal/core/services"
)

// registerSession registers an agent session and returns it.
func registerSession(t *testing.T, ctx context.Context, orchSvc interface {
	RegisterAISession(context.Context, domain.AISession) (domain.AISession, error)
}, externalID string) domain.AISession {
	t.Helper()
	s, err := orchSvc.RegisterAISession(ctx, domain.AISession{
		Source: domain.SessionSourceVSCode, ExternalID: externalID, AgentName: "Copilot",
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	return s
}

func TestSetAISessionPreference(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("stores the preference and lists it", func(t *testing.T) {
		t.Parallel()
		orch := newTestOrchestratorWithAISessionRepo(t)
		s := registerSession(t, ctx, orch, "ext-1")
		got, err := orch.SetAISessionPreference(ctx, s.ID, "MockLLM", "mock-model")
		if err != nil {
			t.Fatalf("set: %v", err)
		}
		if got.PreferredProvider != "MockLLM" || got.PreferredModel != "mock-model" {
			t.Fatalf("returned %+v", got)
		}
		list, _ := orch.ListAISessions(ctx)
		if len(list) != 1 || list[0].PreferredProvider != "MockLLM" {
			t.Fatalf("listed %+v", list)
		}
	})

	t.Run("an unknown provider is an invalid request and changes nothing", func(t *testing.T) {
		t.Parallel()
		orch := newTestOrchestratorWithAISessionRepo(t)
		s := registerSession(t, ctx, orch, "ext-2")
		_, err := orch.SetAISessionPreference(ctx, s.ID, "NoSuchProvider", "")
		if !errors.Is(err, domain.ErrInvalidRequest) {
			t.Fatalf("want ErrInvalidRequest, got %v", err)
		}
		list, _ := orch.ListAISessions(ctx)
		if list[0].PreferredProvider != "" {
			t.Fatalf("preference changed: %+v", list[0])
		}
	})

	t.Run("an unknown session is not found", func(t *testing.T) {
		t.Parallel()
		orch := newTestOrchestratorWithAISessionRepo(t)
		if _, err := orch.SetAISessionPreference(ctx, "nope", "MockLLM", ""); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})

	t.Run("an empty provider clears the preference and the model needs a provider", func(t *testing.T) {
		t.Parallel()
		orch := newTestOrchestratorWithAISessionRepo(t)
		s := registerSession(t, ctx, orch, "ext-3")
		if _, err := orch.SetAISessionPreference(ctx, s.ID, "MockLLM", "mock-model"); err != nil {
			t.Fatal(err)
		}
		if _, err := orch.SetAISessionPreference(ctx, s.ID, "", "mock-model"); !errors.Is(err, domain.ErrInvalidRequest) {
			t.Fatalf("a model without a provider: want ErrInvalidRequest, got %v", err)
		}
		got, err := orch.SetAISessionPreference(ctx, s.ID, "", "")
		if err != nil || got.PreferredProvider != "" || got.PreferredModel != "" {
			t.Fatalf("clear: %+v %v", got, err)
		}
	})

	t.Run("registering the same session again keeps the preference", func(t *testing.T) {
		t.Parallel()
		orch := newTestOrchestratorWithAISessionRepo(t)
		s := registerSession(t, ctx, orch, "ext-4")
		if _, err := orch.SetAISessionPreference(ctx, s.ID, "MockLLM", ""); err != nil {
			t.Fatal(err)
		}
		again := registerSession(t, ctx, orch, "ext-4")
		if again.PreferredProvider != "MockLLM" {
			t.Fatalf("lost on re-register: %+v", again)
		}
	})
}

func TestTaskInheritsSessionPreference(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	submit := func(t *testing.T, sessionID, provider string) domain.Task {
		t.Helper()
		orch := newTestOrchestratorWithAISessionRepo(t)
		s := registerSession(t, ctx, orch, "ext-task")
		if _, err := orch.SetAISessionPreference(ctx, s.ID, "MockLLM", "mock-model"); err != nil {
			t.Fatal(err)
		}
		if sessionID == "use" {
			sessionID = s.ID
		}
		id, err := orch.SubmitTask(domain.Task{
			TargetFile: "a.txt", Instruction: "x", ProjectPath: t.TempDir(),
			AISessionID: sessionID, ProviderName: provider,
		})
		if err != nil {
			t.Fatalf("submit: %v", err)
		}
		got, err := orch.GetTask(id)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}

	t.Run("a task of the session without a provider runs on the preferred one", func(t *testing.T) {
		t.Parallel()
		got := submit(t, "use", "")
		if got.ProviderName != "MockLLM" || got.ModelID != "mock-model" {
			t.Fatalf("provider %q model %q", got.ProviderName, got.ModelID)
		}
	})
	t.Run("an explicit provider on the task wins", func(t *testing.T) {
		t.Parallel()
		got := submit(t, "use", "Other")
		if got.ProviderName != "Other" || got.ModelID != "" {
			t.Fatalf("provider %q model %q", got.ProviderName, got.ModelID)
		}
	})
	t.Run("a task of an unknown session is left alone", func(t *testing.T) {
		t.Parallel()
		got := submit(t, "no-such-session", "")
		if got.ProviderName != "" {
			t.Fatalf("provider %q", got.ProviderName)
		}
	})
}

// saveFailsRepo is a session store that knows one session and refuses to save.
type saveFailsRepo struct {
	ports.AISessionRepository
}

func (saveFailsRepo) GetAISessionByID(context.Context, string) (domain.AISession, error) {
	return domain.AISession{ID: "s1", PreferredProvider: "MockLLM"}, nil
}
func (saveFailsRepo) SaveAISession(context.Context, domain.AISession) error {
	return errors.New("disk full")
}

func TestSessionPreferenceNeedsAStore(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	newBare := func() *services.OrchestratorService {
		repo, err := repo_sqlite.New(":memory:")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = repo.Close() })
		orch := services.NewOrchestrator(services.NewDiscoveryService(&mockLLM{}), repo, fs_writer.New(), repo_sqlite.NewSessionRepo(repo))
		t.Cleanup(orch.Stop)
		return orch
	}

	t.Run("setting a preference without a session store fails", func(t *testing.T) {
		t.Parallel()
		if _, err := newBare().SetAISessionPreference(ctx, "s1", "MockLLM", ""); err == nil {
			t.Fatal("want an error")
		}
	})
	t.Run("a task of a session is submitted unchanged without a session store", func(t *testing.T) {
		t.Parallel()
		orch := newBare()
		id, err := orch.SubmitTask(domain.Task{TargetFile: "a.txt", Instruction: "x", ProjectPath: t.TempDir(), AISessionID: "s1"})
		if err != nil {
			t.Fatal(err)
		}
		if got, _ := orch.GetTask(id); got.ProviderName != "" {
			t.Fatalf("provider %q", got.ProviderName)
		}
	})
	t.Run("a store that cannot save fails the call", func(t *testing.T) {
		t.Parallel()
		orch := newTestOrchestratorWithAISessionRepo(t)
		orch.SetAISessionRepo(saveFailsRepo{})
		if _, err := orch.SetAISessionPreference(ctx, "s1", "MockLLM", ""); err == nil {
			t.Fatal("want the save error")
		}
	})
}

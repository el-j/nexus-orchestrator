package services_test

import (
	"context"
	"testing"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// A client whose response was lost repeats the call. For the calls an agent makes, the repeat must give
// the answer the first call gave and must not do the work or announce it a second time.

// guarantee: E4
func TestCancelTask_RepeatOnACancelledTaskIsAnAnswerNotAnError(t *testing.T) {
	orch, repo, _ := newFaultyOrch(t)
	b := &capturingBroadcaster{}
	orch.SetBroadcaster(b)
	seedTask(t, repo, "t", domain.StatusQueued)

	if err := orch.CancelTask("t"); err != nil {
		t.Fatal(err)
	}
	if err := orch.CancelTask("t"); err != nil {
		t.Fatalf("a repeated cancel of a cancelled task must succeed, got %v", err)
	}
	if len(b.events) != 1 || b.events[0].Status != domain.StatusCancelled {
		t.Errorf("the cancellation is announced once, got %+v", b.events)
	}
}

func TestCancelTask_FinishedTasksStillRefuseTheCancel(t *testing.T) {
	for _, status := range []domain.TaskStatus{domain.StatusCompleted, domain.StatusFailed, domain.StatusTooLarge} {
		orch, repo, _ := newFaultyOrch(t)
		seedTask(t, repo, "t", status)
		if err := orch.CancelTask("t"); err == nil {
			t.Errorf("a %s task is not cancelled: its work happened", status)
		}
	}
}

// guarantee: E4
func TestClaimTask_RepeatBySameSessionReturnsTheClaim(t *testing.T) {
	orch, repo, aiRepo := newFaultyOrch(t)
	b := &capturingBroadcaster{}
	orch.SetBroadcaster(b)
	seedActiveSession(t, aiRepo, "s")
	seedTask(t, repo, "t", domain.StatusQueued)

	first, err := orch.ClaimTask(bg, "t", "s")
	if err != nil {
		t.Fatal(err)
	}
	again, err := orch.ClaimTask(bg, "t", "s")
	if err != nil {
		t.Fatalf("the session that holds the claim repeats it: %v", err)
	}
	if again.ID != first.ID || again.Status != domain.StatusProcessing || again.AISessionID != "s" {
		t.Errorf("repeat = %+v", again)
	}
	if len(b.events) != 1 {
		t.Errorf("the claim is announced once, got %+v", b.events)
	}
	if sess, _ := aiRepo.GetAISessionByID(context.Background(), "s"); len(sess.RoutedTaskIDs) != 1 {
		t.Errorf("the task is on the session once, got %v", sess.RoutedTaskIDs)
	}
}

func TestClaimTask_AnotherSessionCannotTakeAClaimedTask(t *testing.T) {
	orch, repo, aiRepo := newFaultyOrch(t)
	seedActiveSession(t, aiRepo, "s")
	seedActiveSession(t, aiRepo, "other")
	seedTask(t, repo, "t", domain.StatusQueued)
	if _, err := orch.ClaimTask(bg, "t", "s"); err != nil {
		t.Fatal(err)
	}
	if _, err := orch.ClaimTask(bg, "t", "other"); err == nil {
		t.Error("a second session must not take a claimed task")
	}
}

// guarantee: E4
func TestUpdateTaskStatus_RepeatOfTheSameReportReturnsTheTask(t *testing.T) {
	for _, status := range []domain.TaskStatus{domain.StatusCompleted, domain.StatusFailed} {
		orch, repo, _ := newFaultyOrch(t)
		b := &capturingBroadcaster{}
		orch.SetBroadcaster(b)
		if err := repo.memRepo.Save(context.Background(), domain.Task{ID: "t", ProjectPath: "/proj", Status: domain.StatusProcessing, AISessionID: "s"}); err != nil {
			t.Fatal(err)
		}
		if _, err := orch.UpdateTaskStatus(bg, "t", "s", status, "first report"); err != nil {
			t.Fatal(err)
		}
		again, err := orch.UpdateTaskStatus(bg, "t", "s", status, "repeated report")
		if err != nil {
			t.Fatalf("%s: repeating the report must give the task back: %v", status, err)
		}
		if again.Status != status {
			t.Errorf("%s: repeat = %+v", status, again)
		}
		stored, _ := repo.GetByID(context.Background(), "t")
		if stored.Logs != "first report" {
			t.Errorf("%s: the first report's logs stay, got %q", status, stored.Logs)
		}
		if len(b.events) != 1 || b.events[0].Type != ports.EventType(statusType(status)) {
			t.Errorf("%s: announced once, got %+v", status, b.events)
		}
	}
}

func TestUpdateTaskStatus_ADifferentOutcomeAfterAFinishedReportIsRefused(t *testing.T) {
	orch, repo, _ := newFaultyOrch(t)
	if err := repo.memRepo.Save(context.Background(), domain.Task{ID: "t", ProjectPath: "/proj", Status: domain.StatusProcessing, AISessionID: "s"}); err != nil {
		t.Fatal(err)
	}
	if _, err := orch.UpdateTaskStatus(bg, "t", "s", domain.StatusCompleted, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := orch.UpdateTaskStatus(bg, "t", "s", domain.StatusFailed, ""); err == nil {
		t.Error("a finished task does not change its outcome")
	}
	if _, err := orch.UpdateTaskStatus(bg, "t", "intruder", domain.StatusCompleted, ""); err == nil {
		t.Error("another session cannot repeat the report")
	}
}

// statusType names the event type of a terminal status for the assertions above.
func statusType(s domain.TaskStatus) string {
	if s == domain.StatusCompleted {
		return string(ports.EventTaskCompleted)
	}
	return string(ports.EventTaskFailed)
}

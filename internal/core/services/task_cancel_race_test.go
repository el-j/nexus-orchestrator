package services_test

import (
	"context"
	"testing"

	"nexus-orchestrator/internal/core/domain"
)

// shiftingRepo moves the task to another status just before the cancel's last "not running" check, the way
// the worker does when it gives up on a task it has just picked up.
type shiftingRepo struct {
	*faultyRepo
	to    domain.TaskStatus
	moved bool
}

func (s *shiftingRepo) UpdateStatusIfCurrent(ctx context.Context, id string, from, to domain.TaskStatus) (bool, error) {
	if from == domain.StatusBacklog && !s.moved {
		s.moved = true
		_ = s.UpdateStatus(ctx, id, s.to)
	}
	return s.faultyRepo.UpdateStatusIfCurrent(ctx, id, from, to)
}

func TestCancelTask_AStatusChangeDuringTheCancelDoesNotMakeItFail(t *testing.T) {
	for _, shifted := range []domain.TaskStatus{domain.StatusNoProvider, domain.StatusQueued, domain.StatusWaiting} {
		repo := &shiftingRepo{faultyRepo: newFaultyRepo(), to: shifted}
		orch := newOrchOver(t, repo)
		seedTask(t, repo.faultyRepo, "t", domain.StatusProcessing)
		if err := orch.CancelTask("t"); err != nil {
			t.Fatalf("task moved to %s during the cancel: %v", shifted, err)
		}
		if got, _ := repo.GetByID(context.Background(), "t"); got.Status != domain.StatusCancelled {
			t.Errorf("moved to %s: status = %s", shifted, got.Status)
		}
	}
}

func TestCancelTask_GivesUpWhenEveryAttemptLosesTheRace(t *testing.T) {
	repo := &raceRepo{newFaultyRepo()}
	orch := newOrchOver(t, repo)
	seedTask(t, repo.faultyRepo, "t", domain.StatusQueued)
	if err := orch.CancelTask("t"); err == nil {
		t.Error("a cancel that never wins must report it")
	}
}

func TestCancelTask_RepeatOnACancelledTaskIsAnAnswerNotAnError(t *testing.T) {
	orch, repo, _ := newFaultyOrch(t)
	seedTask(t, repo, "t", domain.StatusQueued)
	for i := 0; i < 2; i++ {
		if err := orch.CancelTask("t"); err != nil {
			t.Fatalf("cancel #%d: %v", i+1, err)
		}
	}
	for _, status := range []domain.TaskStatus{domain.StatusCompleted, domain.StatusFailed, domain.StatusTooLarge} {
		orch, repo, _ := newFaultyOrch(t)
		seedTask(t, repo, "t", status)
		if err := orch.CancelTask("t"); err == nil {
			t.Errorf("a %s task is not cancelled: its work happened", status)
		}
	}
}

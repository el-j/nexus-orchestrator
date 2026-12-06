package services

import (
	"log"

	"nexus-orchestrator/internal/core/domain"
)

// logAndSetStatus records entry in the task's log and moves the task to status. A failure to write
// the log is only logged: the status change must still happen.
func (o *OrchestratorService) logAndSetStatus(taskID string, status domain.TaskStatus, entry string) {
	if err := o.repo.UpdateLogs(o.dbCtx(), taskID, entry); err != nil {
		log.Printf("orchestrator: update logs for task %s: %v", taskID, err)
	}
	o.updateStatusAndEmit(taskID, status)
}

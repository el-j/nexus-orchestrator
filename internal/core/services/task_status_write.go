package services

import (
	"log"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// updateStatusAndEmit does not publish an outcome when its status write fails.
func (o *OrchestratorService) updateStatusAndEmit(id string, status domain.TaskStatus) bool {
	if repo, ok := o.repo.(ports.TaskStatusTransitionWriter); ok {
		changed, err := repo.UpdateStatusIfDifferent(o.dbCtx(), id, status)
		if err != nil {
			log.Printf("orchestrator: update status for task %s: %v", id, err)
			return false
		}
		if !changed {
			log.Printf("orchestrator: task %s status %s unchanged or task missing; no status event", id, status)
			return false
		}
		o.emit(id, status)
		return true
	}
	if err := o.repo.UpdateStatus(o.dbCtx(), id, status); err != nil {
		log.Printf("orchestrator: update status for task %s: %v", id, err)
		return false
	}
	o.emit(id, status)
	return true
}

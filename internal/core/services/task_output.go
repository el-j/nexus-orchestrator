package services

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"nexus-orchestrator/internal/core/domain"
)

// GetTaskOutput returns a captured result only after the task has completed.
// It never falls back to task logs or workspace files.
func (o *OrchestratorService) GetTaskOutput(taskID string) (domain.TaskOutput, error) {
	task, err := o.repo.GetByID(o.dbCtx(), taskID)
	if err != nil {
		return domain.TaskOutput{}, fmt.Errorf("orchestrator: get task output: %w", err)
	}
	switch task.Status {
	case domain.StatusQueued, domain.StatusProcessing, domain.StatusWaiting, domain.StatusDraft, domain.StatusBacklog:
		return domain.TaskOutput{}, fmt.Errorf("orchestrator: get task output: %w", domain.ErrTaskOutputNotTerminal)
	case domain.StatusCancelled:
		return domain.TaskOutput{}, fmt.Errorf("orchestrator: get task output: %w", domain.ErrTaskOutputCancelled)
	case domain.StatusFailed, domain.StatusTooLarge, domain.StatusNoProvider:
		return domain.TaskOutput{}, fmt.Errorf("orchestrator: get task output: %w", domain.ErrTaskOutputFailed)
	case domain.StatusCompleted:
	default:
		return domain.TaskOutput{}, fmt.Errorf("orchestrator: get task output: %w", domain.ErrTaskOutputNotTerminal)
	}
	if !task.CaptureOutput {
		return domain.TaskOutput{}, fmt.Errorf("orchestrator: get task output: %w", domain.ErrTaskOutputUnavailable)
	}
	if o.outputRepo == nil {
		return domain.TaskOutput{}, fmt.Errorf("orchestrator: get task output: %w", domain.ErrTaskOutputStorage)
	}
	output, err := o.outputRepo.GetTaskOutput(o.dbCtx(), taskID)
	if err != nil {
		if errors.Is(err, domain.ErrTaskOutputUnavailable) {
			return domain.TaskOutput{}, fmt.Errorf("orchestrator: get task output: %w", domain.ErrTaskOutputUnavailable)
		}
		return domain.TaskOutput{}, fmt.Errorf("orchestrator: get task output: %w", domain.ErrTaskOutputStorage)
	}
	if output.TaskID != taskID {
		return domain.TaskOutput{}, fmt.Errorf("orchestrator: get task output: %w", domain.ErrTaskOutputStorage)
	}
	return output, nil
}

// extractedCaptureOutput applies the same code-fence extraction as the target
// file writer, then enforces the capture contract in UTF-8 bytes.
func extractedCaptureOutput(task domain.Task, modelReply string) (string, error) {
	output := extractCode(modelReply)
	if !task.CaptureOutput {
		return output, nil
	}
	if !utf8.ValidString(output) {
		return "", domain.ErrTaskOutputInvalidUTF8
	}
	if len(output) > domain.MaxTaskOutputBytes {
		return "", domain.ErrTaskOutputTooLarge
	}
	return output, nil
}

// makeTaskOutput constructs the versioned snapshot and digest for persistence.
func makeTaskOutput(taskID, content string) domain.TaskOutput {
	sum := sha256.Sum256([]byte(content))
	return domain.TaskOutput{
		TaskID:     taskID,
		Version:    1,
		Content:    content,
		ByteLength: len(content),
		SHA256:     hex.EncodeToString(sum[:]),
		CapturedAt: time.Now().UTC(),
	}
}

package services

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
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

// validateOutputCapture rejects modes that cannot produce a durable single-shot result.
func (o *OrchestratorService) validateOutputCapture(task domain.Task) error {
	if !task.CaptureOutput {
		return nil
	}
	if task.Agentic || (strings.TrimSpace(task.TargetFile) == "" && strings.TrimSpace(task.VerificationCommand) != "") {
		return domain.ErrTaskOutputUnsupported
	}
	if o.outputRepo == nil {
		return domain.ErrTaskOutputStorage
	}
	return nil
}

// validateCapturedOutput checks the final extracted content at completion time,
// after the target-file write and any verification/correction have finished.
func validateCapturedOutput(output string) error {
	if !utf8.ValidString(output) {
		return domain.ErrTaskOutputInvalidUTF8
	}
	if len(output) > domain.MaxTaskOutputBytes {
		return domain.ErrTaskOutputTooLarge
	}
	return nil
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

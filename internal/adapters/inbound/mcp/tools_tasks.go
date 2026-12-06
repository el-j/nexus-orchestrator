package mcp

import (
	"encoding/json"
	"errors"
	"fmt"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// ----- Task Handlers -----

// toolSubmitTask serves submit_task: it queues a code-generation task.
func (s *Server) toolSubmitTask(args json.RawMessage) (callToolResult, error) {
	var p struct {
		ProjectPath         string   `json:"projectPath"`
		WorkspaceID         string   `json:"workspaceId"`
		TargetFile          string   `json:"targetFile"`
		Instruction         string   `json:"instruction"`
		ContextFiles        []string `json:"contextFiles"`
		Command             string   `json:"command"`
		VerificationCommand string   `json:"verificationCommand"`
		MaxCorrectionTurns  int      `json:"maxCorrectionTurns"`
		ProviderName        string   `json:"providerName"`
		ProviderHint        string   `json:"providerHint"`
		ModelID             string   `json:"modelId"`
		Role                string   `json:"role"`
		Priority            int      `json:"priority"`
		Tags                []string `json:"tags"`
		DependsOn           []string `json:"dependsOn"`
		Agentic             bool     `json:"agentic"`
		MaxAgentTurns       int      `json:"maxAgentTurns"`
		CaptureOutput       bool     `json:"captureOutput"`
		IdempotencyKey      *string  `json:"idempotencyKey"`
	}
	if err := json.Unmarshal(args, &p); err != nil {
		return callToolResult{}, fmt.Errorf("mcp: submit_task: invalid arguments: %w", err)
	}
	if p.WorkspaceID != "" && s.workspaces == nil {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: "workspace roots are not configured"}
	}
	t := domain.Task{
		ProjectPath:         p.ProjectPath,
		TargetFile:          p.TargetFile,
		Instruction:         p.Instruction,
		ContextFiles:        p.ContextFiles,
		Command:             domain.CommandType(p.Command),
		VerificationCommand: p.VerificationCommand,
		MaxCorrectionTurns:  p.MaxCorrectionTurns,
		ProviderName:        p.ProviderName,
		ProviderHint:        p.ProviderHint,
		ModelID:             p.ModelID,
		Role:                p.Role,
		Priority:            p.Priority,
		Tags:                p.Tags,
		DependsOn:           p.DependsOn,
		Agentic:             p.Agentic,
		MaxAgentTurns:       p.MaxAgentTurns,
		CaptureOutput:       p.CaptureOutput,
	}
	var (
		id  string
		err error
	)
	if p.IdempotencyKey != nil {
		if err := domain.ValidateIdempotencyKey(*p.IdempotencyKey); err != nil {
			return callToolResult{}, &mcpError{code: codeInvalidParams, msg: domain.ErrInvalidIdempotencyKey.Error()}
		}
		ops, ok := s.orch.(ports.IdempotentTaskOperations)
		if !ok {
			return callToolResult{}, &mcpError{code: codeInternalError, msg: domain.ErrIdempotencyUnsupported.Error()}
		}
		id, _, err = ops.SubmitTaskWithIdempotency(t, *p.IdempotencyKey)
	} else {
		id, err = s.orch.SubmitTask(t)
	}
	if err != nil {
		if rpcErr := mapIdempotencyError(err); rpcErr != nil {
			return callToolResult{}, rpcErr
		}
		if errors.Is(err, domain.ErrTaskOutputUnsupported) {
			return callToolResult{}, &mcpError{code: codeInvalidParams, msg: domain.ErrTaskOutputUnsupported.Error()}
		}
		if errors.Is(err, domain.ErrTaskOutputStorage) {
			return callToolResult{}, &mcpError{code: codeInternalError, msg: "durable task output storage is unavailable"}
		}
		return callToolResult{}, fmt.Errorf("mcp: submit_task: %w", err)
	}
	b, _ := json.Marshal(map[string]string{"id": id})
	return textResult(string(b)), nil
}

// toolGetTaskByKey resolves a submit or promotion result while its key is retained.
func (s *Server) toolGetTaskByKey(args json.RawMessage) (callToolResult, error) {
	var p struct {
		IdempotencyKey string `json:"idempotencyKey"`
	}
	if err := json.Unmarshal(args, &p); err != nil {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: "invalid get_task_by_key arguments"}
	}
	if err := domain.ValidateIdempotencyKey(p.IdempotencyKey); err != nil {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: domain.ErrInvalidIdempotencyKey.Error()}
	}
	ops, ok := s.orch.(ports.IdempotentTaskOperations)
	if !ok {
		return callToolResult{}, &mcpError{code: codeInternalError, msg: domain.ErrIdempotencyUnsupported.Error()}
	}
	task, err := ops.GetTaskByIdempotencyKey(p.IdempotencyKey)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return callToolResult{}, &mcpError{code: codeTaskNotFound, msg: "task not found for idempotency key"}
		}
		if rpcErr := mapIdempotencyError(err); rpcErr != nil {
			return callToolResult{}, rpcErr
		}
		return callToolResult{}, fmt.Errorf("mcp: get_task_by_key: %w", err)
	}
	b, err := json.Marshal(task)
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: get_task_by_key: marshal: %w", err)
	}
	return textResult(string(b)), nil
}

// mapIdempotencyError converts stable domain failures to JSON-RPC task errors.
func mapIdempotencyError(err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidIdempotencyKey):
		return &mcpError{code: codeInvalidParams, msg: domain.ErrInvalidIdempotencyKey.Error()}
	case errors.Is(err, domain.ErrIdempotencyConflict):
		return &mcpError{code: codeConflict, msg: domain.ErrIdempotencyConflict.Error()}
	case errors.Is(err, domain.ErrIdempotencyUnsupported):
		return &mcpError{code: codeInternalError, msg: domain.ErrIdempotencyUnsupported.Error()}
	default:
		return nil
	}
}

// toolGetTask serves get_task.
func (s *Server) toolGetTask(args json.RawMessage) (callToolResult, error) {
	var p struct {
		ID           string `json:"id"`
		Compact      bool   `json:"compact,omitempty"`
		TruncateLogs int    `json:"truncateLogs,omitempty"`
	}
	if err := json.Unmarshal(args, &p); err != nil {
		return callToolResult{}, fmt.Errorf("mcp: get_task: invalid arguments: %w", err)
	}
	task, err := s.orch.GetTask(p.ID)
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: get_task: %w", err)
	}
	if p.Compact {
		b, _ := json.Marshal(toTaskSummary(task))
		return textResult(string(b)), nil
	}
	if p.TruncateLogs > 0 && len(task.Logs) > p.TruncateLogs {
		excess := len(task.Logs) - p.TruncateLogs
		task.Logs = task.Logs[:p.TruncateLogs] + fmt.Sprintf("... [truncated %d chars for token economy]", excess)
	}
	b, err := json.Marshal(task)
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: get_task: marshal: %w", err)
	}
	return textResult(string(b)), nil
}

// decodeOptionalArgs decodes tool arguments where every field is optional.
// Absent, empty and JSON null arguments leave v untouched; anything else that
// does not decode is an invalid-params error. Silently ignoring a malformed
// projectPath would make list tools fall back to the unfiltered, cross-project
// result.
func decodeOptionalArgs(args json.RawMessage, v any) error {
	if len(args) == 0 || string(args) == "null" {
		return nil
	}
	if err := json.Unmarshal(args, v); err != nil {
		return &mcpError{code: codeInvalidParams, msg: "invalid arguments: " + err.Error()}
	}
	return nil
}

// toolGetQueue serves get_queue: the tasks that are waiting or running.
func (s *Server) toolGetQueue(args json.RawMessage) (callToolResult, error) {
	var p struct {
		ProjectPath string `json:"projectPath"`
		Compact     bool   `json:"compact,omitempty"`
		Limit       int    `json:"limit,omitempty"`
	}
	if err := decodeOptionalArgs(args, &p); err != nil {
		return callToolResult{}, err
	}
	var (
		tasks []domain.Task
		err   error
	)
	if p.ProjectPath != "" {
		tasks, err = s.orch.GetQueueForProject(p.ProjectPath)
	} else {
		tasks, err = s.orch.GetQueue()
	}
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: get_queue: %w", err)
	}
	if p.Compact {
		sums := applyTaskLimit(toTaskSummaries(tasks), p.Limit)
		b, _ := json.Marshal(sums)
		return textResult(string(b)), nil
	}
	tasks = applyTaskLimit(tasks, p.Limit)
	b, err := json.Marshal(tasks)
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: get_queue: marshal: %w", err)
	}
	return textResult(string(b)), nil
}

// toolGetAllTasks serves get_all_tasks: every task of a project, or of all projects.
func (s *Server) toolGetAllTasks(args json.RawMessage) (callToolResult, error) {
	var p struct {
		ProjectPath string `json:"projectPath"`
		Compact     bool   `json:"compact,omitempty"`
		Limit       int    `json:"limit,omitempty"`
	}
	if err := decodeOptionalArgs(args, &p); err != nil {
		return callToolResult{}, err
	}
	var (
		tasks []domain.Task
		err   error
	)
	if p.ProjectPath != "" {
		tasks, err = s.orch.GetTasksForProject(p.ProjectPath)
	} else {
		tasks, err = s.orch.GetAllTasks()
	}
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: get_all_tasks: %w", err)
	}
	if p.Compact {
		sums := applyTaskLimit(toTaskSummaries(tasks), p.Limit)
		b, _ := json.Marshal(sums)
		return textResult(string(b)), nil
	}
	tasks = applyTaskLimit(tasks, p.Limit)
	b, err := json.Marshal(tasks)
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: get_all_tasks: marshal: %w", err)
	}
	return textResult(string(b)), nil
}

// toolCancelTask serves cancel_task.
func (s *Server) toolCancelTask(args json.RawMessage) (callToolResult, error) {
	var p struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(args, &p); err != nil {
		return callToolResult{}, fmt.Errorf("mcp: cancel_task: invalid arguments: %w", err)
	}
	if err := s.orch.CancelTask(p.ID); err != nil {
		return callToolResult{}, fmt.Errorf("mcp: cancel_task: %w", err)
	}
	b, _ := json.Marshal(map[string]bool{"cancelled": true})
	return textResult(string(b)), nil
}

// toolCreateDraft serves create_draft: a task that is kept in the backlog and not run yet.
func (s *Server) toolCreateDraft(args json.RawMessage) (callToolResult, error) {
	var p struct {
		ProjectPath  string   `json:"projectPath"`
		WorkspaceID  string   `json:"workspaceId"`
		Instruction  string   `json:"instruction"`
		TargetFile   string   `json:"targetFile"`
		ProviderName string   `json:"providerName"`
		ProviderHint string   `json:"providerHint"`
		ModelID      string   `json:"modelId"`
		Role         string   `json:"role"`
		Priority     int      `json:"priority"`
		Tags         []string `json:"tags"`
		DependsOn    []string `json:"dependsOn"`
	}
	if err := json.Unmarshal(args, &p); err != nil {
		return callToolResult{}, fmt.Errorf("mcp: create_draft: invalid arguments: %w", err)
	}
	if p.WorkspaceID != "" && s.workspaces == nil {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: "workspace roots are not configured"}
	}
	t := domain.Task{
		ProjectPath:  p.ProjectPath,
		Instruction:  p.Instruction,
		TargetFile:   p.TargetFile,
		ProviderName: p.ProviderName,
		ProviderHint: p.ProviderHint,
		ModelID:      p.ModelID,
		Role:         p.Role,
		Priority:     p.Priority,
		Tags:         p.Tags,
		DependsOn:    p.DependsOn,
	}
	id, err := s.orch.CreateDraft(t)
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: create_draft: %w", err)
	}
	b, _ := json.Marshal(map[string]string{"id": id, "status": string(domain.StatusDraft)})
	return textResult(string(b)), nil
}

// toolGetBacklog serves get_backlog: the drafts of a project.
func (s *Server) toolGetBacklog(args json.RawMessage) (callToolResult, error) {
	var p struct {
		ProjectPath string `json:"projectPath"`
		Compact     bool   `json:"compact,omitempty"`
		Limit       int    `json:"limit,omitempty"`
	}
	if err := json.Unmarshal(args, &p); err != nil {
		return callToolResult{}, fmt.Errorf("mcp: get_backlog: invalid arguments: %w", err)
	}
	tasks, err := s.orch.GetBacklog(p.ProjectPath)
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: get_backlog: %w", err)
	}
	if p.Compact {
		sums := applyTaskLimit(toTaskSummaries(tasks), p.Limit)
		b, _ := json.Marshal(sums)
		return textResult(string(b)), nil
	}
	tasks = applyTaskLimit(tasks, p.Limit)
	b, err := json.Marshal(tasks)
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: get_backlog: marshal: %w", err)
	}
	return textResult(string(b)), nil
}

// toolPromoteTask serves promote_task: a draft moves into the queue.
func (s *Server) toolPromoteTask(args json.RawMessage) (callToolResult, error) {
	var p struct {
		ID             string  `json:"id"`
		IdempotencyKey *string `json:"idempotencyKey"`
	}
	if err := json.Unmarshal(args, &p); err != nil {
		return callToolResult{}, fmt.Errorf("mcp: promote_task: invalid arguments: %w", err)
	}
	var (
		result ports.PromoteResult
		err    error
	)
	if p.IdempotencyKey != nil {
		if err := domain.ValidateIdempotencyKey(*p.IdempotencyKey); err != nil {
			return callToolResult{}, &mcpError{code: codeInvalidParams, msg: domain.ErrInvalidIdempotencyKey.Error()}
		}
		ops, ok := s.orch.(ports.IdempotentTaskOperations)
		if !ok {
			return callToolResult{}, &mcpError{code: codeInternalError, msg: domain.ErrIdempotencyUnsupported.Error()}
		}
		result, _, err = ops.PromoteTaskWithIdempotency(p.ID, *p.IdempotencyKey)
	} else {
		result, err = s.orch.PromoteTask(p.ID)
	}
	if err != nil {
		if rpcErr := mapIdempotencyError(err); rpcErr != nil {
			return callToolResult{}, rpcErr
		}
		return callToolResult{}, fmt.Errorf("mcp: promote_task: %w", err)
	}
	resp := map[string]any{"promoted": result.Promoted}
	if result.Warning != "" {
		resp["warning"] = result.Warning
	}
	b, _ := json.Marshal(resp)
	return textResult(string(b)), nil
}

// toolUpdateTask serves update_task: it edits a task that has not started.
func (s *Server) toolUpdateTask(args json.RawMessage) (callToolResult, error) {
	var p struct {
		ID           string   `json:"id"`
		Instruction  string   `json:"instruction"`
		TargetFile   string   `json:"targetFile"`
		Priority     int      `json:"priority"`
		ProviderName string   `json:"providerName"`
		ProviderHint string   `json:"providerHint"`
		ModelID      string   `json:"modelId"`
		Status       string   `json:"status"`
		Tags         []string `json:"tags"`
	}
	if err := json.Unmarshal(args, &p); err != nil {
		return callToolResult{}, fmt.Errorf("mcp: update_task: invalid arguments: %w", err)
	}
	updates := domain.Task{
		Instruction:  p.Instruction,
		TargetFile:   p.TargetFile,
		Priority:     p.Priority,
		ProviderName: p.ProviderName,
		ProviderHint: p.ProviderHint,
		ModelID:      p.ModelID,
		Status:       domain.TaskStatus(p.Status),
		Tags:         p.Tags,
	}
	updated, err := s.orch.UpdateTask(p.ID, updates)
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: update_task: %w", err)
	}
	b, err := json.Marshal(updated)
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: update_task: marshal: %w", err)
	}
	return textResult(string(b)), nil
}

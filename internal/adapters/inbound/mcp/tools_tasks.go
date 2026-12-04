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

// ----- Task Schema Definitions -----

// taskToolDefs lists the task tools for tools/list.
func taskToolDefs() []toolDef {
	return []toolDef{
		{
			Name:        "submit_task",
			Description: "Submit a new code-generation task to the orchestrator.",
			InputSchema: inputSchema{
				Type: "object",
				Properties: map[string]property{
					"projectPath":         {Type: "string", Description: "Absolute path to the project root."},
					"targetFile":          {Type: "string", Description: "Relative path of the file to generate or modify."},
					"instruction":         {Type: "string", Description: "Natural-language instruction for the LLM."},
					"contextFiles":        {Type: "array", Description: "Optional list of relative file paths to include as context.", Items: &propertyItems{Type: "string"}},
					"command":             {Type: "string", Description: "Task type: plan, execute, or auto (default: auto)."},
					"verificationCommand": {Type: "string", Description: "Optional command (e.g. 'go test ./...', 'npm test') to verify output and trigger self-healing if it fails."},
					"maxCorrectionTurns":  {Type: "integer", Description: "Max self-healing attempts if verification fails (default: 2)."},
					"agentic":             {Type: "boolean", Description: "Run as a multi-turn tool loop: the model reads/writes project files and re-verifies before finishing (optional)."},
					"maxAgentTurns":       {Type: "integer", Description: "Upper bound on model turns for an agentic task (default 8, max 25)."},
					"captureOutput":       {Type: "boolean", Description: "Opt in to durable retrieval of the final extracted single-shot output (max 1,048,576 UTF-8 bytes)."},
					"idempotencyKey":      {Type: "string", Description: "Optional 1-128 character client key for safe retries; live keys are daemon-wide and retained for 7 days by default."},
					"providerName":        {Type: "string", Description: "Exact provider name to lock routing to (optional)."},
					"providerHint":        {Type: "string", Description: "Preferred provider when several serve the model (optional)."},
					"modelId":             {Type: "string", Description: "Model that must process the task (optional)."},
					"role":                {Type: "string", Description: "Routing tier hint: architect, techlead, coder, tester or linter (optional)."},
					"priority":            {Type: "integer", Description: "Priority 1=high, 2=medium, 3=low (default 2)."},
					"tags":                {Type: "array", Description: "Labels (optional).", Items: &propertyItems{Type: "string"}},
				},
				Required: []string{"projectPath", "instruction"},
			},
		},
		{
			Name:        "get_task_by_key",
			Description: "Resolve a submit_task or promote_task outcome by its live daemon-wide idempotency key.",
			InputSchema: inputSchema{
				Type:       "object",
				Properties: map[string]property{"idempotencyKey": {Type: "string", Description: "The 1-128 character client key used on submit_task or promote_task."}},
				Required:   []string{"idempotencyKey"},
			},
		},
		{
			Name:        "get_task",
			Description: "Get task status and execution logs by ID. Captured result content is available separately through get_task_output.",
			InputSchema: inputSchema{
				Type: "object",
				Properties: map[string]property{
					"id":           {Type: "string", Description: "Task ID returned by submit_task."},
					"compact":      {Type: "boolean", Description: "When true, returns a lightweight summary omitting bulky result strings to conserve context tokens."},
					"truncateLogs": {Type: "integer", Description: "Truncate the logs output to this maximum number of characters."},
				},
				Required: []string{"id"},
			},
		},
		{
			Name:        "get_queue",
			Description: "List all tasks currently in the queue, optionally filtered by project.",
			InputSchema: inputSchema{
				Type: "object",
				Properties: map[string]property{
					"projectPath": {Type: "string", Description: "Optional absolute path to filter tasks by project."},
					"compact":     {Type: "boolean", Description: "When true, returns lightweight summaries omitting bulky result strings and context files to conserve context tokens."},
					"limit":       {Type: "integer", Description: "Maximum number of queued tasks to return."},
				},
			},
		},
		{
			Name:        "get_all_tasks",
			Description: "Return every task regardless of status, optionally filtered by project.",
			InputSchema: inputSchema{
				Type: "object",
				Properties: map[string]property{
					"projectPath": {Type: "string", Description: "Optional absolute path to filter tasks by project."},
					"compact":     {Type: "boolean", Description: "When true, returns lightweight summaries omitting bulky result strings and context files to conserve context tokens."},
					"limit":       {Type: "integer", Description: "Maximum number of tasks to return."},
				},
			},
		},
		{
			Name:        "cancel_task",
			Description: "Cancel a pending task by ID.",
			InputSchema: inputSchema{
				Type:       "object",
				Properties: map[string]property{"id": {Type: "string", Description: "Task ID to cancel."}},
				Required:   []string{"id"},
			},
		},
		{
			Name:        "create_draft",
			Description: "Create a draft idea for a project without entering the execution queue.",
			InputSchema: inputSchema{
				Type: "object",
				Properties: map[string]property{
					"projectPath":  {Type: "string", Description: "Absolute path to the project."},
					"instruction":  {Type: "string", Description: "What the task should do."},
					"targetFile":   {Type: "string", Description: "File to write output to (optional)."},
					"providerName": {Type: "string", Description: "Exact provider name for routing (optional)."},
					"providerHint": {Type: "string", Description: "Preferred provider when several serve the model (optional)."},
					"modelId":      {Type: "string", Description: "Model to use (optional)."},
					"role":         {Type: "string", Description: "Routing tier hint: architect, techlead, coder, tester or linter (optional)."},
					"priority":     {Type: "integer", Description: "Priority 1=high, 2=medium, 3=low (default 2)."},
					"tags":         {Type: "array", Description: "Labels (optional).", Items: &propertyItems{Type: "string"}},
				},
				Required: []string{"projectPath", "instruction"},
			},
		},
		{
			Name:        "get_backlog",
			Description: "List draft and backlog items for a project, ordered by priority.",
			InputSchema: inputSchema{
				Type: "object",
				Properties: map[string]property{
					"projectPath": {Type: "string", Description: "Absolute path to the project."},
					"compact":     {Type: "boolean", Description: "When true, returns lightweight summaries to conserve context tokens."},
					"limit":       {Type: "integer", Description: "Maximum number of backlog drafts to return."},
				},
				Required: []string{"projectPath"},
			},
		},
		{
			Name:        "promote_task",
			Description: "Promote a draft or backlog task to the execution queue.",
			InputSchema: inputSchema{
				Type: "object",
				Properties: map[string]property{
					"id":             {Type: "string", Description: "Task ID to promote."},
					"idempotencyKey": {Type: "string", Description: "Optional 1-128 character client key for safe retries; live keys are daemon-wide and retained for 7 days by default."},
				},
				Required: []string{"id"},
			},
		},
		{
			Name:        "update_task",
			Description: "Update mutable fields on an existing task (instruction, targetFile, priority, provider, providerHint, tags, status).",
			InputSchema: inputSchema{
				Type: "object",
				Properties: map[string]property{
					"id":           {Type: "string", Description: "Task ID to update."},
					"instruction":  {Type: "string", Description: "Updated instruction."},
					"targetFile":   {Type: "string", Description: "Updated target file."},
					"priority":     {Type: "integer", Description: "Updated priority."},
					"providerName": {Type: "string", Description: "Updated provider name."},
					"providerHint": {Type: "string", Description: "Updated provider hint."},
					"modelId":      {Type: "string", Description: "Updated model ID."},
					"status":       {Type: "string", Description: "Updated status (DRAFT or BACKLOG)."},
					"tags":         {Type: "array", Description: "Updated tags.", Items: &propertyItems{Type: "string"}},
				},
				Required: []string{"id"},
			},
		},
	}
}

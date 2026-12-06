package mcp

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

const (
	codeOutputTaskNotFound   = -32004
	codeOutputUnavailable    = -32005
	codeOutputNotTerminal    = -32006
	codeOutputTaskFailed     = -32007
	codeOutputTaskCancelled  = -32008
	codeOutputStorageFailure = -32009
	codeOutputTooLarge       = -32010
)

// toolGetTaskOutput explicitly retrieves metadata and, only when requested
// with a byte bound, the captured output content.
func (s *Server) toolGetTaskOutput(args json.RawMessage) (callToolResult, error) {
	var p struct {
		ID             string `json:"id"`
		IncludeContent bool   `json:"includeContent"`
		MaxBytes       int    `json:"maxBytes"`
	}
	if err := json.Unmarshal(args, &p); err != nil {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: "invalid get_task_output arguments"}
	}
	if p.ID == "" {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: "id is required"}
	}
	if p.MaxBytes < 0 || p.MaxBytes > domain.MaxTaskOutputBytes {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: fmt.Sprintf("maxBytes must be between 1 and %d", domain.MaxTaskOutputBytes)}
	}
	if p.IncludeContent && p.MaxBytes == 0 {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: "maxBytes is required when includeContent is true"}
	}
	reader, ok := s.orch.(ports.TaskOutputReader)
	if !ok {
		return callToolResult{}, &mcpError{code: codeOutputStorageFailure, msg: "task output storage is unavailable"}
	}
	output, err := reader.GetTaskOutput(p.ID)
	if err != nil {
		return callToolResult{}, taskOutputMCPError(err)
	}
	if p.IncludeContent && output.ByteLength > p.MaxBytes {
		return callToolResult{}, &mcpError{
			code: codeOutputTooLarge,
			msg:  fmt.Sprintf("output is %d bytes; requested maxBytes is %d; no content was returned", output.ByteLength, p.MaxBytes),
		}
	}
	result := struct {
		TaskID     string    `json:"taskId"`
		Version    int       `json:"version"`
		ByteLength int       `json:"byteLength"`
		SHA256     string    `json:"sha256"`
		CapturedAt time.Time `json:"capturedAt"`
		Content    *string   `json:"content,omitempty"`
	}{
		TaskID: output.TaskID, Version: output.Version, ByteLength: output.ByteLength,
		SHA256: output.SHA256, CapturedAt: output.CapturedAt,
	}
	if p.IncludeContent {
		result.Content = &output.Content
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: get_task_output: marshal: %w", err)
	}
	return textResult(string(encoded)), nil
}

// taskOutputMCPError maps domain output failures to stable JSON-RPC server codes.
func taskOutputMCPError(err error) error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return &mcpError{code: codeOutputTaskNotFound, msg: "task not found"}
	case errors.Is(err, domain.ErrTaskOutputUnavailable):
		return &mcpError{code: codeOutputUnavailable, msg: "task output was not captured or is unavailable"}
	case errors.Is(err, domain.ErrTaskOutputNotTerminal):
		return &mcpError{code: codeOutputNotTerminal, msg: "task has not reached a terminal state"}
	case errors.Is(err, domain.ErrTaskOutputFailed):
		return &mcpError{code: codeOutputTaskFailed, msg: "task did not complete successfully"}
	case errors.Is(err, domain.ErrTaskOutputCancelled):
		return &mcpError{code: codeOutputTaskCancelled, msg: "task was cancelled"}
	default:
		return &mcpError{code: codeOutputStorageFailure, msg: "task output could not be read"}
	}
}

// taskOutputToolDefs describes explicit output retrieval; content is never part
// of ordinary task status or wait tool replies.
func taskOutputToolDefs() []toolDef {
	return []toolDef{{
		Name:        "get_task_output",
		Description: "Retrieve metadata for a captured task result; set includeContent=true and a bounded maxBytes to explicitly retrieve exact content.",
		InputSchema: inputSchema{
			Type: "object",
			Properties: map[string]property{
				"id":             {Type: "string", Description: "Task ID returned by submit_task."},
				"includeContent": {Type: "boolean", Description: "Explicitly include content; defaults to false (metadata only)."},
				"maxBytes":       {Type: "integer", Description: "Required with includeContent=true; maximum accepted content size, from 1 through 1,048,576 bytes. Oversize requests fail without truncation."},
			},
			Required: []string{"id"},
		},
	}}
}

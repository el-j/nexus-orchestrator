package mcp

import (
	"encoding/json"
	"fmt"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// withBrain is the common shape of a knowledge tool: decode the arguments into P, require the
// brain service, then call. A decode failure, a missing brain service or a failed call becomes an
// error that names the tool.
func withBrain[P any](s *Server, tool string, args json.RawMessage, call func(brain ports.BrainService, p P) (callToolResult, error)) (callToolResult, error) {
	var p P
	if err := json.Unmarshal(args, &p); err != nil {
		return callToolResult{}, fmt.Errorf("mcp: %s: invalid args: %w", tool, err)
	}
	if s.brain == nil {
		return callToolResult{}, fmt.Errorf("brain service not configured")
	}
	res, err := call(s.brain, p)
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: %s: %w", tool, err)
	}
	return res, nil
}

// withBrainJSON is withBrain for a knowledge tool whose answer is the call's result encoded as JSON.
func withBrainJSON[P, R any](s *Server, tool string, args json.RawMessage, call func(brain ports.BrainService, p P) (R, error)) (callToolResult, error) {
	return withBrain(s, tool, args, func(brain ports.BrainService, p P) (callToolResult, error) {
		out, err := call(brain, p)
		if err != nil {
			return callToolResult{}, err
		}
		return jsonResult(tool, out)
	})
}

// requiredStringArg reads the string member field of a tool's arguments. A malformed argument
// object or a non-string value is an invalid-params error naming the tool; a missing or empty
// value is an invalid-params error saying the field is required.
func requiredStringArg(args json.RawMessage, tool, field string) (string, error) {
	var members map[string]json.RawMessage
	if err := json.Unmarshal(args, &members); err != nil {
		return "", &mcpError{code: codeInvalidParams, msg: "invalid " + tool + " params"}
	}
	var value string
	if raw, ok := members[field]; ok {
		if err := json.Unmarshal(raw, &value); err != nil {
			return "", &mcpError{code: codeInvalidParams, msg: "invalid " + tool + " params"}
		}
	}
	if value == "" {
		return "", &mcpError{code: codeInvalidParams, msg: field + " is required"}
	}
	return value, nil
}

// okResult is the answer of a tool that only acts: {"ok": true} on success, or an error naming the
// tool.
func okResult(tool string, err error) (callToolResult, error) {
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: %s: %w", tool, err)
	}
	return jsonResult(tool, map[string]bool{"ok": true})
}

// taskListArgs are the arguments the task-listing tools share.
type taskListArgs struct {
	ProjectPath string `json:"projectPath"`
	Compact     bool   `json:"compact,omitempty"`
	Limit       int    `json:"limit,omitempty"`
}

// listTasksTool serves a task-listing tool: the tasks of one project when projectPath is given
// (forProject), otherwise all of them (all), limited and optionally compacted.
func listTasksTool(tool string, args json.RawMessage, forProject func(string) ([]domain.Task, error), all func() ([]domain.Task, error)) (callToolResult, error) {
	var p taskListArgs
	if err := decodeOptionalArgs(args, &p); err != nil {
		return callToolResult{}, err
	}
	var (
		tasks []domain.Task
		err   error
	)
	if p.ProjectPath != "" {
		tasks, err = forProject(p.ProjectPath)
	} else {
		tasks, err = all()
	}
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: %s: %w", tool, err)
	}
	if p.Compact {
		return jsonResult(tool, applyTaskLimit(toTaskSummaries(tasks), p.Limit))
	}
	return jsonResult(tool, applyTaskLimit(tasks, p.Limit))
}

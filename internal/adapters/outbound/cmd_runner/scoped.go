package cmd_runner

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"nexus-orchestrator/internal/core/ports"
)

// ErrCommandNotAllowed is returned for a verification command the command scope does not permit.
var ErrCommandNotAllowed = errors.New("command not allowed by the daemon's command scope")

var _ ports.CommandRunner = (*Scoped)(nil)

// Scoped runs a command only when its program is on an allow-list and the line is a single plain command:
// no shell operators, redirections, substitutions, line breaks or variables. The program is the first word
// as written, so a path ("./go", "/usr/bin/go") or an assignment ("GO=1 go") is not the allowed program.
type Scoped struct {
	inner   ports.CommandRunner
	allowed map[string]bool
}

// NewScoped limits inner to the given programs. An empty list allows no command at all.
func NewScoped(inner ports.CommandRunner, programs []string) *Scoped {
	allowed := make(map[string]bool, len(programs))
	for _, p := range programs {
		if p = strings.TrimSpace(p); p != "" {
			allowed[p] = true
		}
	}
	return &Scoped{inner: inner, allowed: allowed}
}

// Run refuses a command outside the scope, with the reason as its output, and otherwise runs it.
func (s *Scoped) Run(ctx context.Context, dir, command string) (string, error) {
	if strings.TrimSpace(command) == "" {
		return s.inner.Run(ctx, dir, command)
	}
	if strings.ContainsAny(command, ";&|<>`$\\\n\r") {
		return refusal(command, "shell operators, redirections, substitutions and line breaks are not allowed")
	}
	program := strings.Fields(command)[0]
	if !s.allowed[program] {
		return refusal(command, fmt.Sprintf("%q is not on the allow-list (NEXUS_VERIFY_ALLOW)", program))
	}
	return s.inner.Run(ctx, dir, command)
}

// refusal builds the output and the error for a command the scope does not permit.
func refusal(command, why string) (string, error) {
	return "command not allowed: " + why, fmt.Errorf("cmd_runner: %q: %w", command, ErrCommandNotAllowed)
}

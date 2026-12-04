package ports

import (
	"os"

	"nexus-orchestrator/internal/core/domain"
)

// WorkspacePolicy resolves and validates project and file paths.
type WorkspacePolicy interface {
	List() []domain.Workspace
	Resolve(workspaceID, path string) (string, error)
	ValidateChild(project, path string) error
	OpenProject(project string) (*os.Root, error)
	Probe(workspaceID, nonceFile, nonce string) error
}

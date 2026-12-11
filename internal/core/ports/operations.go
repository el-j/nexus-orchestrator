package ports

import (
	"context"

	"nexus-orchestrator/internal/core/domain"
)

// OperationsReporter gives an operator the state of the daemon: readiness, backlog, errors, routing, cost
// and, for a project, the ingestion state. The daemon implements it in process and the HTTP client over REST.
type OperationsReporter interface {
	// GetOperations builds the report. A non-empty projectPath adds that project's brain status.
	GetOperations(ctx context.Context, projectPath string) (domain.Operations, error)
}

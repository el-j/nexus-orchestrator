package httpapi_client

import (
	"context"

	"nexus-orchestrator/internal/core/domain"
)

// GetOperations asks a running daemon for its operator report (GET /api/ops). It implements
// ports.OperationsReporter, so the CLI reads a remote daemon the way it reads the in-process one.
func (r *Client) GetOperations(ctx context.Context, projectPath string) (domain.Operations, error) {
	return getReport[domain.Operations](ctx, r, "get operations", "/api/ops", "projectPath", projectPath)
}

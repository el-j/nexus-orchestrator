package ports

import (
	"context"
	"nexus-orchestrator/internal/core/domain"
	"time"
)

// FileWriter is the port for reading context from disk and writing generated code back.
type FileWriter interface {
	WriteCodeToFile(projectPath, targetFile, code string) error
	ReadContextFiles(projectPath string, files []string) (string, error)
}

// ProjectExplorer is the optional FileWriter capability of browsing directories and searching files
// inside a project root. Implementations must keep all paths within projectPath.
type ProjectExplorer interface {
	// ListDir returns entry names (directories suffixed with "/") inside relDir under projectPath.
	ListDir(projectPath, relDir string) ([]string, error)
	// SearchFiles returns matching file paths or "path:line: text" hits for query under projectPath.
	SearchFiles(projectPath, query string) ([]string, error)
}

// CommandRunner is the port for executing verification commands within a project directory.
type CommandRunner interface {
	Run(ctx context.Context, dir string, command string) (string, error)
}

// SystemScanner scans the local system for AI providers/agents.
type SystemScanner interface {
	Scan(ctx context.Context) ([]domain.DiscoveredProvider, error)
}

// AgentScanner scans the local system for running AI agent tools.
// Distinct from SystemScanner which probes LLM server endpoints.
type AgentScanner interface {
	ScanAgents(ctx context.Context) ([]domain.DiscoveredAgent, error)
	// ScanPlanFiles scans the provided root directories for plan/task/orchestration files.
	ScanPlanFiles(ctx context.Context, rootPaths []string) ([]domain.DiscoveredPlanFile, error)
}

// AISessionMonitor is the optional inbound port for push-based session discovery adapters.
type AISessionMonitor interface {
	RegisterSession(s domain.AISession) error
	ListActive() ([]domain.AISession, error)
}

// ActivityReader is the outbound port for reading AI activity from a single
// passive data source (filesystem logs, network probes, etc.).
type ActivityReader interface {
	// ReadActivities returns activities from this source since the given timestamp.
	ReadActivities(ctx context.Context, since time.Time) ([]domain.AIActivity, error)
	// SourceName identifies this reader (e.g. "claude-jsonl", "continue-sessions").
	SourceName() string
}

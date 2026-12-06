package mcp_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"nexus-orchestrator/internal/adapters/inbound/mcp"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// mockBrainForMCP implements ports.BrainService with configurable return values.
type mockBrainForMCP struct {
	contextResp       domain.ContextResponse
	contextErr        error
	focusedResp       domain.ContextResponse
	focusedErr        error
	ingestResult      domain.ProjectKnowledge
	ingestErr         error
	ingestFileCount   int
	ingestFileErr     error
	searchResults     []domain.ContextSection
	searchErr         error
	fileMapPaths      []string
	fileMapErr        error
	initStatus        domain.BrainStatus
	initErr           error
	status            domain.BrainStatus
	statusErr         error
	listEntries       []domain.ProjectKnowledge
	listErr           error
	deleteErr         error
	onboardingContext string
	onboardingErr     error
}

func (m *mockBrainForMCP) GetContext(_ context.Context, _ domain.ContextQuery) (domain.ContextResponse, error) {
	return m.contextResp, m.contextErr
}
func (m *mockBrainForMCP) GetFocusedContext(_ context.Context, _ domain.ContextQuery) (domain.ContextResponse, error) {
	return m.focusedResp, m.focusedErr
}
func (m *mockBrainForMCP) IngestKnowledge(_ context.Context, k domain.ProjectKnowledge) (domain.ProjectKnowledge, error) {
	return m.ingestResult, m.ingestErr
}
func (m *mockBrainForMCP) IngestFromFile(_ context.Context, _, _ string) (int, error) {
	return m.ingestFileCount, m.ingestFileErr
}
func (m *mockBrainForMCP) SearchKnowledge(_ context.Context, _, _ string, _ int) ([]domain.ContextSection, error) {
	return m.searchResults, m.searchErr
}
func (m *mockBrainForMCP) GetFileMap(_ context.Context, _, _ string) ([]string, error) {
	return m.fileMapPaths, m.fileMapErr
}
func (m *mockBrainForMCP) InitProject(_ context.Context, _, _ string) (domain.BrainStatus, error) {
	return m.initStatus, m.initErr
}
func (m *mockBrainForMCP) GetStatus(_ context.Context, _ string) (domain.BrainStatus, error) {
	return m.status, m.statusErr
}
func (m *mockBrainForMCP) ListKnowledge(_ context.Context, _, _ string) ([]domain.ProjectKnowledge, error) {
	return m.listEntries, m.listErr
}
func (m *mockBrainForMCP) DeleteKnowledge(_ context.Context, _ string) error {
	return m.deleteErr
}
func (m *mockBrainForMCP) GetOnboardingContext(_ context.Context, _ string, _ int) (string, error) {
	return m.onboardingContext, m.onboardingErr
}

// newBrainToolServer creates a test HTTP server with the given brain mock (and a nil orch mock).
func newBrainToolServer(t *testing.T, brain *mockBrainForMCP) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(mcp.NewMcpServer(&mockOrch{}, brain))
	t.Cleanup(srv.Close)
	return srv
}

// newNilBrainToolServer creates a test HTTP server with brain=nil.
func newNilBrainToolServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(mcp.NewMcpServer(&mockOrch{}, nil))
	t.Cleanup(srv.Close)
	return srv
}

// --- Tests ---

func TestMCP_GetBrainStatus_OK(t *testing.T) {
	brain := &mockBrainForMCP{
		status: domain.BrainStatus{
			ProjectPath: "/repo",
			Initialized: true,
			EntryCount:  3,
		},
	}
	srv := newBrainToolServer(t, brain)

	r := postRPC(t, srv, map[string]any{
		"jsonrpc": "2.0",
		"id":      100,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "get_brain_status",
			"arguments": map[string]any{"projectPath": "/repo"},
		},
	})
	if r.Error != nil {
		t.Fatalf("unexpected error: %+v", r.Error)
	}
	var payload domain.BrainStatus
	decodeToolText(t, r.Result, &payload)
	if payload.ProjectPath != "/repo" {
		t.Fatalf("expected projectPath=/repo, got %q", payload.ProjectPath)
	}
	if !payload.Initialized {
		t.Fatal("expected initialized=true")
	}
	if payload.EntryCount != 3 {
		t.Fatalf("expected entryCount=3, got %d", payload.EntryCount)
	}
}

func TestMCP_GetBrainStatus_NilBrain(t *testing.T) {
	srv := newNilBrainToolServer(t)

	r := postRPC(t, srv, map[string]any{
		"jsonrpc": "2.0",
		"id":      101,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "get_brain_status",
			"arguments": map[string]any{"projectPath": "/repo"},
		},
	})
	if r.Error == nil {
		t.Fatal("expected error when brain is nil")
	}
}

func TestMCP_IngestKnowledge_OK(t *testing.T) {
	brain := &mockBrainForMCP{
		ingestFileCount: 7,
	}
	srv := newBrainToolServer(t, brain)

	r := postRPC(t, srv, map[string]any{
		"jsonrpc": "2.0",
		"id":      102,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "ingest_knowledge",
			"arguments": map[string]any{
				"projectPath": "/repo",
				"filePath":    "/repo/CLAUDE.md",
			},
		},
	})
	if r.Error != nil {
		t.Fatalf("unexpected error: %+v", r.Error)
	}
	var payload map[string]any
	decodeToolText(t, r.Result, &payload)
	count, ok := payload["ingestedSections"]
	if !ok {
		t.Fatal("expected ingestedSections key in result")
	}
	// JSON numbers unmarshal as float64
	if count.(float64) != 7 {
		t.Fatalf("expected ingestedSections=7, got %v", count)
	}
}

func TestMCP_GetBrainStatus_ServiceError(t *testing.T) {
	brain := &mockBrainForMCP{
		statusErr: errors.New("db unavailable"),
	}
	srv := newBrainToolServer(t, brain)

	r := postRPC(t, srv, map[string]any{
		"jsonrpc": "2.0",
		"id":      110,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "get_brain_status",
			"arguments": map[string]any{"projectPath": "/repo"},
		},
	})
	if r.Error == nil {
		t.Fatal("expected error when service returns error")
	}
}

func TestMCP_BrainTools_NilBrain(t *testing.T) {
	srv := newNilBrainToolServer(t)
	toolCalls := []string{
		"get_project_context",
		"get_focused_context",
		"search_knowledge",
		"ingest_knowledge",
		"init_project",
		"list_knowledge",
		"delete_knowledge",
		"get_file_map",
		"get_onboarding_context",
	}

	for id, tool := range toolCalls {
		r := postRPC(t, srv, map[string]any{
			"jsonrpc": "2.0",
			"id":      200 + id,
			"method":  "tools/call",
			"params": map[string]any{
				"name": tool,
				"arguments": map[string]any{
					"projectPath": "/repo",
					"filePath":    "/repo/file.md",
					"question":    "why",
					"query":       "why",
					"id":          "123",
				},
			},
		})
		if r.Error == nil {
			t.Errorf("expected error for nil brain on tool %s, got nil", tool)
		}
	}
}

func TestMCP_BrainTools_ServiceErrors(t *testing.T) {
	brain := &mockBrainForMCP{
		contextErr:    errors.New("err context"),
		focusedErr:    errors.New("err focused"),
		searchErr:     errors.New("err search"),
		ingestFileErr: errors.New("err ingest"),
		initErr:       errors.New("err init"),
		listErr:       errors.New("err list"),
		deleteErr:     errors.New("err delete"),
		fileMapErr:    errors.New("err filemap"),
		onboardingErr: errors.New("err onboarding"),
	}
	srv := newBrainToolServer(t, brain)

	tools := []string{
		"get_project_context",
		"get_focused_context",
		"search_knowledge",
		"ingest_knowledge",
		"init_project",
		"list_knowledge",
		"delete_knowledge",
		"get_file_map",
		"get_onboarding_context",
	}

	for id, tool := range tools {
		r := postRPC(t, srv, map[string]any{
			"jsonrpc": "2.0",
			"id":      300 + id,
			"method":  "tools/call",
			"params": map[string]any{
				"name": tool,
				"arguments": map[string]any{
					"projectPath": "/repo",
					"filePath":    "/repo/file.md",
					"question":    "why",
					"query":       "why",
					"id":          "123",
				},
			},
		})
		if r.Error == nil {
			t.Errorf("expected error for service error on tool %s, got nil", tool)
		}
	}
}

func extractResultText(t *testing.T, raw []byte) string {
	t.Helper()
	var result struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatalf("unmarshal tool result envelope: %v", err)
	}
	if len(result.Content) == 0 {
		t.Fatal("expected tool result content")
	}
	return result.Content[0].Text
}

func TestMCP_ToolCall_GetOnboardingContext(t *testing.T) {
	brain := &mockBrainForMCP{
		onboardingContext: "# Project Onboarding: sample\n**Stack:** Go\n",
	}
	ts := newBrainToolServer(t, brain)
	defer ts.Close()

	r := postRPC(t, ts, map[string]any{
		"jsonrpc": "2.0",
		"id":      100,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "get_onboarding_context",
			"arguments": map[string]any{
				"projectPath": "/path/to/project",
				"maxTokens":   500,
			},
		},
	})
	if r.Error != nil {
		t.Fatalf("unexpected error: %+v", r.Error)
	}

	text := extractResultText(t, r.Result)
	if text != "# Project Onboarding: sample\n**Stack:** Go\n" {
		t.Errorf("unexpected content: %q", text)
	}
}

func TestMCP_ToolCall_GetOnboardingContext_MissingProjectPath(t *testing.T) {
	brain := &mockBrainForMCP{}
	ts := newBrainToolServer(t, brain)
	defer ts.Close()

	r := postRPC(t, ts, map[string]any{
		"jsonrpc": "2.0",
		"id":      101,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "get_onboarding_context",
			"arguments": map[string]any{},
		},
	})
	if r.Error == nil {
		t.Fatal("expected error for missing projectPath, got nil")
	}
	if r.Error.Code != -32602 {
		t.Errorf("expected code -32602, got %d", r.Error.Code)
	}
}

func TestMCP_IngestKnowledge_StructuredEntry_OK(t *testing.T) {
	brain := &mockBrainForMCP{
		ingestResult: domain.ProjectKnowledge{
			ID:          "k-123",
			ProjectPath: "/repo",
			Kind:        domain.KnowledgeLearning,
			Topic:       "Auth",
			Content:     "Always verify bearer tokens",
		},
	}
	srv := newBrainToolServer(t, brain)
	r := postRPC(t, srv, map[string]any{
		"jsonrpc": "2.0",
		"id":      201,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "ingest_knowledge",
			"arguments": map[string]any{
				"projectPath": "/repo",
				"kind":        "learning",
				"topic":       "Auth",
				"content":     "Always verify bearer tokens",
			},
		},
	})
	if r.Error != nil {
		t.Fatalf("unexpected error: %+v", r.Error)
	}
	var got domain.ProjectKnowledge
	decodeToolText(t, r.Result, &got)
	if got.ID != "k-123" || got.Kind != domain.KnowledgeLearning || got.Topic != "Auth" {
		t.Errorf("got %+v, want k-123 learning Auth", got)
	}
}

func TestMCP_UpdateTask_TargetFileHintAndStatus(t *testing.T) {
	orch := &mockOrch{
		updateResult: domain.Task{
			ID:           "t-1",
			TargetFile:   "cmd/main.go",
			ProviderHint: "Ollama",
			Status:       domain.StatusBacklog,
		},
	}
	srv := httptest.NewServer(mcp.NewMcpServer(orch, nil))
	t.Cleanup(srv.Close)

	r := postRPC(t, srv, map[string]any{
		"jsonrpc": "2.0",
		"id":      202,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "update_task",
			"arguments": map[string]any{
				"id":           "t-1",
				"targetFile":   "cmd/main.go",
				"providerHint": "Ollama",
				"status":       "BACKLOG",
			},
		},
	})
	if r.Error != nil {
		t.Fatalf("unexpected error: %+v", r.Error)
	}
	if orch.updateArg.TargetFile != "cmd/main.go" || orch.updateArg.ProviderHint != "Ollama" || orch.updateArg.Status != domain.StatusBacklog {
		t.Errorf("updateArg = %+v, want targetFile=cmd/main.go providerHint=Ollama status=BACKLOG", orch.updateArg)
	}
}

func TestLifecycleToolsNeedABrainThatHasThem(t *testing.T) {
	t.Setenv("NEXUS_MCP_TOKEN", "")
	srv := httptest.NewServer(mcp.NewMcpServer(newFailOrch(), struct{ ports.BrainService }{newFailBrain()}))
	defer srv.Close()
	for _, tool := range []string{"export_knowledge", "purge_knowledge", "refresh_knowledge"} {
		r := callTool(t, srv, 1, tool, map[string]any{"projectPath": "/p", "all": true})
		if r.Error == nil || !strings.Contains(r.Error.Message, "no knowledge lifecycle") {
			t.Errorf("%s: %+v", tool, r.Error)
		}
	}
}

package httpapi_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"nexus-orchestrator/internal/adapters/inbound/httpapi"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
	"nexus-orchestrator/internal/testutil/fakes"
)

func lifecycleHandler(t *testing.T, brain *fakes.Brain) http.Handler {
	t.Helper()
	t.Setenv("NEXUS_API_TOKEN", "")
	return httpapi.NewServer(&mockOrchestrator{}, brain, nil).Handler()
}

func TestKnowledgeLifecycleEndpointsAnswer(t *testing.T) {
	h := lifecycleHandler(t, fakes.NewBrain())
	for name, tc := range map[string]struct {
		method, path, body, want string
	}{
		"export":  {"GET", "/api/brain/export?projectPath=/p", "", `"version":1`},
		"purge":   {"POST", "/api/brain/knowledge/purge", `{"projectPath":"/p","all":true}`, `"deleted":3`},
		"refresh": {"POST", "/api/brain/refresh", `{"projectPath":"/p","dryRun":true}`, `"dryRun":true`},
	} {
		rec := do(h, tc.method, tc.path, tc.body)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), tc.want) {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body.String())
		}
	}
}

func TestKnowledgeLifecycleEndpointsMapErrors(t *testing.T) {
	bad := errors.New("x")
	for name, tc := range map[string]struct {
		op, method, path, body string
		err                    error
		want                   int
	}{
		"export invalid":   {"ExportKnowledge", "GET", "/api/brain/export?projectPath=/p", "", domain.ErrInvalidRequest, 400},
		"export failure":   {"ExportKnowledge", "GET", "/api/brain/export?projectPath=/p", "", bad, 500},
		"purge invalid":    {"PurgeKnowledge", "POST", "/api/brain/knowledge/purge", `{}`, domain.ErrInvalidRequest, 400},
		"purge failure":    {"PurgeKnowledge", "POST", "/api/brain/knowledge/purge", `{}`, bad, 500},
		"purge bad json":   {"", "POST", "/api/brain/knowledge/purge", `{`, nil, 400},
		"refresh invalid":  {"RefreshKnowledge", "POST", "/api/brain/refresh", `{}`, domain.ErrInvalidRequest, 400},
		"refresh failure":  {"RefreshKnowledge", "POST", "/api/brain/refresh", `{}`, bad, 500},
		"refresh bad json": {"", "POST", "/api/brain/refresh", `{`, nil, 400},
	} {
		brain := fakes.NewBrain()
		if tc.op != "" {
			brain.FailWith(tc.op, tc.err)
		}
		if rec := do(lifecycleHandler(t, brain), tc.method, tc.path, tc.body); rec.Code != tc.want {
			t.Errorf("%s: HTTP %d, want %d (%s)", name, rec.Code, tc.want, rec.Body.String())
		}
	}
}

func TestKnowledgeLifecycleNeedsABrainThatHasIt(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	none := httpapi.NewServer(&mockOrchestrator{}, nil, nil).Handler()
	plain := httpapi.NewServer(&mockOrchestrator{}, struct{ ports.BrainService }{fakes.NewBrain()}, nil).Handler()
	for _, call := range []struct{ method, path, body string }{
		{"GET", "/api/brain/export?projectPath=/p", ""},
		{"POST", "/api/brain/knowledge/purge", `{"projectPath":"/p","all":true}`},
		{"POST", "/api/brain/refresh", `{"projectPath":"/p"}`},
	} {
		if rec := do(none, call.method, call.path, call.body); rec.Code != http.StatusServiceUnavailable {
			t.Errorf("%s without a brain: HTTP %d", call.path, rec.Code)
		}
		if rec := do(plain, call.method, call.path, call.body); rec.Code != http.StatusNotImplemented {
			t.Errorf("%s with a brain without lifecycle: HTTP %d", call.path, rec.Code)
		}
	}
}

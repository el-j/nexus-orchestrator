package contract

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"nexus-orchestrator/internal/contract/consumer"
)

// The consumer fixtures may only call what the published contract lists, so a fixture cannot depend on an
// undocumented route or tool, and removing an operation from the contract shows up here first.
func TestConsumerFixturesUseOnlyTheContract(t *testing.T) {
	root := repoRoot(t)
	fixtures, err := consumer.Load(filepath.Join(root, Dir, "consumers"))
	if err != nil {
		t.Fatal(err)
	}
	if len(fixtures) < 2 {
		t.Fatalf("the contract needs Virtual Agency and an independent consumer, found %d fixtures", len(fixtures))
	}

	var openapi struct {
		Paths map[string]map[string]any `json:"paths"`
	}
	readJSON(t, filepath.Join(root, Dir, "openapi.json"), &openapi)
	var mcp struct {
		Tools []struct {
			Name string `json:"name"`
		} `json:"tools"`
	}
	readJSON(t, filepath.Join(root, Dir, "mcp-tools.json"), &mcp)
	tools := map[string]bool{}
	for _, tool := range mcp.Tools {
		tools[tool.Name] = true
	}

	placeholder := regexp.MustCompile(`\{\{[a-zA-Z]+\}\}`)
	for _, f := range fixtures {
		for _, in := range f.Interactions {
			for i, s := range in.Steps {
				where := f.Consumer + " / " + in.Name + " / step " + strconv.Itoa(i+1)
				if s.MCP != nil {
					if !tools[s.MCP.Tool] {
						t.Errorf("%s calls MCP tool %q, which is not in the contract", where, s.MCP.Tool)
					}
					continue
				}
				method, path, _ := strings.Cut(s.Call, " ")
				path, _, _ = strings.Cut(path, "?")
				if !operationExists(openapi.Paths, strings.ToLower(method), placeholder.ReplaceAllString(path, "X")) {
					t.Errorf("%s calls %s %s, which is not an operation of the contract", where, method, path)
				}
			}
		}
	}
}

// operationExists matches a concrete path against the templates of the contract.
func operationExists(paths map[string]map[string]any, method, path string) bool {
	for template, ops := range paths {
		if _, ok := ops[method]; !ok {
			continue
		}
		pattern := "^" + regexp.MustCompile(`\\\{[^}]+\\\}`).ReplaceAllString(regexp.QuoteMeta(template), `[^/]+`) + "$"
		if regexp.MustCompile(pattern).MatchString(path) {
			return true
		}
	}
	return false
}

func readJSON(t *testing.T, path string, into any) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, into); err != nil {
		t.Fatal(err)
	}
}

func TestOperationExists(t *testing.T) {
	paths := map[string]map[string]any{"/api/tasks/{id}": {"get": 1}, "/api/tasks/by-key/{key}": {"get": 1}, "/api/health": {"get": 1}}
	for _, c := range []struct {
		method, path string
		want         bool
	}{
		{"get", "/api/tasks/X", true},
		{"get", "/api/tasks/by-key/X", true},
		{"get", "/api/health", true},
		{"post", "/api/health", false},
		{"get", "/api/tasks/X/extra", false},
		{"get", "/api/unknown", false},
	} {
		if got := operationExists(paths, c.method, c.path); got != c.want {
			t.Errorf("%s %s = %v, want %v", c.method, c.path, got, c.want)
		}
	}
}

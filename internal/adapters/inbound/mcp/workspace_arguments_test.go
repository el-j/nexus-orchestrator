package mcp_test

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"nexus-orchestrator/internal/adapters/inbound/mcp"
	"nexus-orchestrator/internal/adapters/outbound/fs_workspace"
)

func TestWorkspaceArgumentValidation(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	if real, err := filepath.EvalSymlinks(root); err == nil {
		root = real
	}
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("package a"), 0o600); err != nil {
		t.Fatal(err)
	}
	manager, err := fs_workspace.New([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(mcp.NewMcpServer(&mockOrch{}, nil).WithWorkspaces(manager))
	defer srv.Close()
	base := func(extra map[string]any) map[string]any {
		args := map[string]any{"projectPath": root, "targetFile": "a.go", "instruction": "i"}
		for k, v := range extra {
			args[k] = v
		}
		return args
	}
	cases := []struct {
		name    string
		args    map[string]any
		allowed bool
	}{
		{"valid task", base(nil), true},
		{"project path is not a string", base(map[string]any{"projectPath": 5}), false},
		{"project outside the workspace", base(map[string]any{"projectPath": outside}), false},
		{"workspace ID is not a string", base(map[string]any{"workspaceId": 5}), false},
		{"unknown workspace ID", base(map[string]any{"workspaceId": "nope"}), false},
		{"target file is not a string", base(map[string]any{"targetFile": 5}), false},
		{"target file escapes", base(map[string]any{"targetFile": "../x.go"}), false},
		{"empty target file is skipped", base(map[string]any{"targetFile": ""}), true},
		{"file without a project", map[string]any{"targetFile": "a.go", "instruction": "i"}, false},
		{"wildcard project with a file", base(map[string]any{"projectPath": "*"}), false},
		{"absolute claude file inside", base(map[string]any{"claudeMDPath": filepath.Join(root, "a.go")}), true},
		{"absolute claude file outside", base(map[string]any{"claudeMDPath": filepath.Join(outside, "a.md")}), false},
		{"context files inside", base(map[string]any{"contextFiles": []string{"a.go"}}), true},
		{"context files escape", base(map[string]any{"contextFiles": []string{"../x.go"}}), false},
		{"context files of the wrong type", base(map[string]any{"contextFiles": "a.go"}), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := callTool(t, srv, 1, "submit_task", tc.args)
			if (r.Error == nil) != tc.allowed {
				t.Fatalf("allowed = %t, error = %+v", tc.allowed, r.Error)
			}
		})
	}
	t.Run("arguments that are not an object", func(t *testing.T) {
		r := postRPC(t, srv, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call",
			"params": map[string]any{"name": "submit_task", "arguments": "text"}})
		if r.Error == nil {
			t.Fatal("string arguments accepted")
		}
	})
	t.Run("update may carry a target file without a project", func(t *testing.T) {
		r := callTool(t, srv, 1, "update_task", map[string]any{"id": "t", "targetFile": "a.go"})
		if r.Error != nil {
			t.Fatalf("update rejected: %+v", r.Error)
		}
	})
}

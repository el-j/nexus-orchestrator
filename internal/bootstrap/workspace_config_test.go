package bootstrap_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nexus-orchestrator/internal/adapters/outbound/fs_writer"
	"nexus-orchestrator/internal/bootstrap"
)

func TestWorkspaceRootsConfigFromEnvironment(t *testing.T) {
	first, second := t.TempDir(), t.TempDir()
	t.Setenv("NEXUS_WORKSPACE_ROOTS", strings.Join([]string{first, second}, string(os.PathListSeparator)))
	cfg := bootstrap.ConfigFromEnv()
	if len(cfg.WorkspaceRoots) != 2 || cfg.WorkspaceRoots[0] != first || cfg.WorkspaceRoots[1] != second {
		t.Fatalf("workspace roots: %+v", cfg.WorkspaceRoots)
	}
}

func workspaceConfig(t *testing.T, roots ...string) bootstrap.Config {
	t.Helper()
	isolate(t)
	return bootstrap.Config{
		DBPath: filepath.Join(t.TempDir(), "ws.db"), ListenAddr: freeAddr(t), MCPAddr: freeAddr(t),
		ScanInterval: time.Hour, WorkspaceRoots: roots,
	}
}

func TestStart_ConfinesTheDaemonToItsWorkspaceRoots(t *testing.T) {
	root := t.TempDir()
	cfg := workspaceConfig(t, root)
	rt, err := bootstrap.Start(context.Background(), cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	deadline := time.Now().Add(10 * time.Second)
	for {
		resp, err := http.Get("http://" + cfg.ListenAddr + "/api/workspaces")
		if err == nil {
			body, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK && strings.Contains(string(body), root) {
				return
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("workspace list never served the root: %v", err)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestStart_RejectsUnusableWorkspaceRoots(t *testing.T) {
	cfg := workspaceConfig(t, "relative/root")
	if rt, err := bootstrap.Start(context.Background(), cfg, nil); err == nil || rt != nil || !strings.Contains(err.Error(), "configure workspaces") {
		t.Fatalf("relative root: %v %v", rt, err)
	}
	restore := bootstrap.SetNewConfinedWriter(func([]string) (*fs_writer.Writer, error) { return nil, errors.New("no writer") })
	defer restore()
	cfg = workspaceConfig(t, t.TempDir())
	if rt, err := bootstrap.Start(context.Background(), cfg, nil); err == nil || rt != nil || !strings.Contains(err.Error(), "configure workspace writer") {
		t.Fatalf("writer failure: %v %v", rt, err)
	}
}

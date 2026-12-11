//go:build e2e

package e2e_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// Secrets of docs/provider-security.md. The fake gateway is hostile on purpose: when it refuses a key it
// puts the whole Authorization header into its error body, the way careless proxies do.

type hostileGateway struct {
	*httptest.Server
	valid atomic.Value // the bearer token it accepts
}

func newHostileGateway(t *testing.T, key string) *hostileGateway {
	t.Helper()
	g := &hostileGateway{}
	g.valid.Store(key)
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"data":[{"id":"gw-model"}]}`)
	})
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth != "Bearer "+g.valid.Load().(string) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = fmt.Fprintf(w, `{"error":{"message":"invalid credentials %s from %s"}}`, auth, r.RemoteAddr)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": "answered through the gateway"}, "finish_reason": "stop"}},
			"usage":   map[string]int{"prompt_tokens": 5, "completion_tokens": 3, "total_tokens": 8},
		})
	})
	g.Server = httptest.NewServer(mux)
	t.Cleanup(g.Close)
	return g
}

type secretProvider struct {
	ID string `json:"id"`
}

func gatewayTask(d *daemon, t *testing.T, want string) apiTask {
	t.Helper()
	var created struct {
		TaskID string `json:"task_id"`
	}
	if code := d.do(http.MethodPost, "/api/tasks", map[string]any{
		"projectPath": t.TempDir(), "instruction": "answer", "providerName": "Gateway", "maxRetries": 0,
	}, &created); code != http.StatusCreated {
		t.Fatalf("submit: HTTP %d\n%s", code, d.logs())
	}
	return d.waitStatus(created.TaskID, want)
}

// everythingTheDaemonSays gathers what an operator, an agent or a log collector can read.
func everythingTheDaemonSays(d *daemon, t *testing.T) string {
	t.Helper()
	var sb strings.Builder
	for _, path := range []string{
		"/api/providers", "/api/providers/config", "/api/providers/discovered", "/api/tasks/all", "/api/usage",
		"/api/routing?projectPath=" + t.TempDir() + "&role=coder", "/api/health",
	} {
		var raw rawJSON
		d.do(http.MethodGet, path, nil, &raw)
		sb.WriteString(string(raw))
	}
	for _, tool := range []string{"list_provider_configs", "get_providers", "get_all_tasks", "get_usage"} {
		_, resp := d.rpc("tools/call", map[string]any{"name": tool, "arguments": map[string]any{}})
		b, _ := json.Marshal(resp)
		sb.Write(b)
	}
	sb.WriteString(d.logs())
	return sb.String()
}

// guarantee: SEC1
// A credential never appears in any read, any task log, any error or the daemon log, even when the upstream
// echoes it back, and a masked value sent back unchanged keeps the stored credential.
func TestSecretsNeverAppearInReadsLogsOrErrors(t *testing.T) {
	const keyA, keyB, bad = "sk-live-AAAA1111secretA", "sk-live-BBBB2222secretB", "sk-live-CCCC3333wrong"
	gw := newHostileGateway(t, keyA)
	d := startDaemon(t, nil, daemonOpts{})
	d.waitHealthy()

	var cfg secretProvider
	if code := d.do(http.MethodPost, "/api/providers/config", map[string]any{
		"name": "Gateway", "kind": "openaicompat", "baseUrl": gw.URL + "/v1", "apiKey": keyA, "model": "gw-model", "enabled": true,
	}, &cfg); code != http.StatusCreated {
		t.Fatalf("add config: HTTP %d\n%s", code, d.logs())
	}
	if task := gatewayTask(d, t, "COMPLETED"); !strings.Contains(task.Logs, "Gateway") {
		t.Logf("logs: %s", task.Logs)
	}

	// A refused key whose value the upstream echoes in its error.
	if code := d.do(http.MethodPut, "/api/providers/config/"+cfg.ID, map[string]any{
		"name": "Gateway", "kind": "openaicompat", "baseUrl": gw.URL + "/v1", "apiKey": bad, "model": "gw-model", "enabled": true,
	}, nil); code != http.StatusOK {
		t.Fatalf("update: HTTP %d", code)
	}
	failed := gatewayTask(d, t, "FAILED")
	if strings.Contains(failed.Logs, bad) || strings.Contains(failed.Logs, "CCCC3333") {
		t.Errorf("the task log shows the credential the upstream echoed: %s", failed.Logs)
	}

	// Sending the masked placeholder back keeps what is stored: rotate to B, then edit something else.
	gw.valid.Store(keyB)
	d.do(http.MethodPut, "/api/providers/config/"+cfg.ID, map[string]any{
		"name": "Gateway", "kind": "openaicompat", "baseUrl": gw.URL + "/v1", "apiKey": keyB, "model": "gw-model", "enabled": true,
	}, nil)
	var listed []map[string]any
	d.do(http.MethodGet, "/api/providers/config", nil, &listed)
	masked, _ := listed[0]["apiKey"].(string)
	if !strings.HasPrefix(masked, "****") || strings.Contains(masked, "BBBB") {
		t.Errorf("listed key = %q", masked)
	}
	d.do(http.MethodPut, "/api/providers/config/"+cfg.ID, map[string]any{
		"name": "Gateway", "kind": "openaicompat", "baseUrl": gw.URL + "/v1", "apiKey": masked, "model": "gw-model", "enabled": true,
	}, nil)
	gatewayTask(d, t, "COMPLETED")

	all := everythingTheDaemonSays(d, t)
	for _, secret := range []string{keyA, keyB, bad, "secretA", "secretB", "wrong"} {
		if strings.Contains(all, secret) {
			i := strings.Index(all, secret)
			t.Errorf("%q appears in what the daemon says: …%s…", secret, all[max(0, i-80):min(len(all), i+80)])
		}
	}
}

// guarantee: SEC2
// An update that leaves the key out keeps the stored credential, and a rotation to a bad key can be rolled
// back by sending the previous one.
func TestSecretsAnUpdateWithoutAKeyKeepsItAndRotationCanBeRolledBack(t *testing.T) {
	const keyA, bad = "sk-live-AAAA1111secretA", "sk-live-CCCC3333wrong"
	gw := newHostileGateway(t, keyA)
	d := startDaemon(t, nil, daemonOpts{})
	d.waitHealthy()
	var cfg secretProvider
	d.do(http.MethodPost, "/api/providers/config", map[string]any{
		"name": "Gateway", "kind": "openaicompat", "baseUrl": gw.URL + "/v1", "apiKey": keyA, "model": "gw-model", "enabled": true,
	}, &cfg)
	put := func(body map[string]any) {
		t.Helper()
		body["name"], body["kind"], body["baseUrl"], body["enabled"] = "Gateway", "openaicompat", gw.URL+"/v1", true
		if code := d.do(http.MethodPut, "/api/providers/config/"+cfg.ID, body, nil); code != http.StatusOK {
			t.Fatalf("update: HTTP %d", code)
		}
	}
	put(map[string]any{"model": "gw-model-2"}) // no apiKey at all
	gatewayTask(d, t, "COMPLETED")
	put(map[string]any{"model": "gw-model", "apiKey": bad}) // a bad rotation
	gatewayTask(d, t, "FAILED")
	put(map[string]any{"model": "gw-model", "apiKey": keyA}) // rollback
	gatewayTask(d, t, "COMPLETED")
}

// guarantee: SEC3
// With NEXUS_API_TOKEN and NEXUS_MCP_TOKEN set, every provider configuration operation on REST and MCP
// refuses a caller without its token, and a caller with it still never receives the key.
func TestSecretsProviderAdminOperationsNeedTheToken(t *testing.T) {
	const token, mcpToken, key = "admin-test-token", "mcp-test-token", "sk-live-DDDD4444secretD"
	d := startDaemon(t, nil, daemonOpts{env: []string{"NEXUS_API_TOKEN=" + token, "NEXUS_MCP_TOKEN=" + mcpToken}})
	d.waitHealthy()
	body := `{"name":"Gateway","kind":"openaicompat","baseUrl":"http://127.0.0.1:1/v1","apiKey":"` + key + `","enabled":true}`
	call := func(method, path, auth string) (int, string) {
		t.Helper()
		req, err := http.NewRequest(method, d.http+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(raw)
	}
	for _, c := range []struct{ method, path string }{
		{http.MethodPost, "/api/providers/config"}, {http.MethodGet, "/api/providers/config"},
		{http.MethodPut, "/api/providers/config/x"}, {http.MethodDelete, "/api/providers/config/x"},
		{http.MethodPost, "/api/providers/promote/x"}, {http.MethodPost, "/api/providers"},
	} {
		if code, _ := call(c.method, c.path, ""); code != http.StatusUnauthorized {
			t.Errorf("%s %s without the token: HTTP %d", c.method, c.path, code)
		}
		if code, _ := call(c.method, c.path, "Bearer wrong"); code != http.StatusUnauthorized {
			t.Errorf("%s %s with a wrong token: HTTP %d", c.method, c.path, code)
		}
	}
	code, created := call(http.MethodPost, "/api/providers/config", "Bearer "+token)
	if code != http.StatusCreated || strings.Contains(created, key) {
		t.Errorf("create with the token: HTTP %d, key in the answer: %v\n%s", code, strings.Contains(created, key), created)
	}
	_, listed := call(http.MethodGet, "/api/providers/config", "Bearer "+token)
	if strings.Contains(listed, key) {
		t.Errorf("the list shows the key: %s", listed)
	}
	// The MCP endpoint is on its own port with its own token: anonymous calls are refused, and a caller with
	// the token administers providers but still never receives the key.
	if code, _ := d.rpc("tools/call", map[string]any{"name": "add_provider_config", "arguments": map[string]any{"name": "Other", "kind": "openaicompat", "apiKey": key}}); code != http.StatusUnauthorized {
		t.Errorf("anonymous MCP add_provider_config: HTTP %d", code)
	}
	rpc, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": "add_provider_config", "arguments": map[string]any{"name": "Other", "kind": "openaicompat", "apiKey": key}}})
	req, _ := http.NewRequest(http.MethodPost, d.mcp+"/mcp", strings.NewReader(string(rpc)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+mcpToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || strings.Contains(string(raw), key) {
		t.Errorf("MCP with the token: HTTP %d, key in the answer: %v", resp.StatusCode, strings.Contains(string(raw), key))
	}
}

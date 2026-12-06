package sys_scanner

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"nexus-orchestrator/internal/core/domain"
	"os"
	"strconv"
	"strings"
	"time"
)

// probePort checks one local port and, when something listens, asks it for its models.
func (s *Scanner) probePort(ctx context.Context, t portTarget) ([]domain.DiscoveredProvider, error) {
	addr := fmt.Sprintf("127.0.0.1:%d", t.port)
	dialCtx, dialCancel := context.WithTimeout(ctx, 2*time.Second)
	defer dialCancel()
	conn, err := (&net.Dialer{}).DialContext(dialCtx, "tcp", addr)
	if err != nil {
		return nil, nil
	}
	conn.Close()
	url := fmt.Sprintf("http://127.0.0.1:%d%s", t.port, t.endpoint)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody) // the URL is built from a port number: it always parses
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, nil // something listens there, but it does not speak HTTP
	}
	defer resp.Body.Close()
	// Ports such as 5000, 8000 and 8080 are shared with AirPlay, dev servers and
	// proxies. Only a 2xx answer carrying a model-list shaped body counts as an
	// LLM server; anything else is not reported as a provider.
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, nil
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	models, ok := parseModelList(body)
	if !ok {
		return nil, nil
	}

	// For Ollama, also probe /api/ps to detect actively loaded / generating models.
	var activeModels []string
	generating := false
	if t.kind == domain.ProviderKindOllama {
		activeModels, generating = s.probeOllamaPS(ctx, t.port)
	}

	return []domain.DiscoveredProvider{makePortProvider(t, models, activeModels, generating)}, nil
}

// probeOllamaPS calls the Ollama /api/ps endpoint to discover models currently
// loaded in memory and whether any generation is actively in progress.
func (s *Scanner) probeOllamaPS(ctx context.Context, port int) (activeModels []string, generating bool) {
	url := fmt.Sprintf("http://127.0.0.1:%d/api/ps", port)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody) // the URL is built from a port number: it always parses
	resp, err := s.httpClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			resp.Body.Close()
		}
		return nil, false
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))

	var ps struct {
		Models []struct {
			Name  string `json:"name"`
			Model string `json:"model"`
		} `json:"models"`
	}
	if err := json.Unmarshal(body, &ps); err != nil {
		return nil, false
	}
	for _, m := range ps.Models {
		name := m.Name
		if name == "" {
			name = m.Model
		}
		if name != "" {
			activeModels = append(activeModels, name)
			generating = true // at least one model is loaded/active
		}
	}
	return activeModels, generating
}

// makePortProvider describes a provider found on a local port.
func makePortProvider(t portTarget, models []string, activeModels []string, generating bool) domain.DiscoveredProvider {
	return domain.DiscoveredProvider{
		ID: fmt.Sprintf("port-%d", t.port), Name: t.name, Kind: t.kind,
		Method: domain.DiscoveryMethodPort, Status: domain.DiscoveryStatusReachable,
		BaseURL:      fmt.Sprintf("http://127.0.0.1:%d", t.port),
		Models:       models,
		ActiveModels: activeModels,
		Generating:   generating,
		LastSeen:     time.Now().UTC(),
	}
}

// parseModelList returns the model names advertised in an OpenAI-style
// ({"data":[{"id":...}]}) or Ollama-style ({"models":[{"name":...}]}) listing, plus a flag
// telling whether body has the shape of a model listing at all (a "data" or "models" array,
// possibly empty). An idle server with no model loaded is still a valid listing.
func parseModelList(body []byte) (models []string, ok bool) {
	var shape struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.Unmarshal(body, &shape); err != nil {
		return nil, false
	}
	var raw map[string]json.RawMessage
	_ = json.Unmarshal(body, &raw) // the struct decode above succeeded, so the body is a JSON object (or null)
	_, hasData := raw["data"]
	_, hasModels := raw["models"]
	if !hasData && !hasModels {
		return nil, false
	}
	for _, d := range shape.Data {
		if d.ID != "" {
			models = append(models, d.ID)
		}
	}
	if len(models) > 0 {
		return models, true
	}
	for _, m := range shape.Models {
		if m.Name != "" {
			models = append(models, m.Name)
		}
	}
	return models, true
}

// probeCLI looks for a client program on the search path and reports it.
func (*Scanner) probeCLI(ctx context.Context, t cliTarget) ([]domain.DiscoveredProvider, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	path, err := lookPathReal(t.binary)
	if err != nil {
		return nil, nil
	}
	return []domain.DiscoveredProvider{{
		ID: fmt.Sprintf("cli-%s", t.binary), Name: t.name, Kind: t.kind,
		Method: domain.DiscoveryMethodCLI, Status: domain.DiscoveryStatusInstalled,
		CLIPath: path, LastSeen: time.Now().UTC(),
	}}, nil
}

// probeProcess reports a provider whose process is running.
func (*Scanner) probeProcess(ctx context.Context, p processPattern) ([]domain.DiscoveredProvider, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	found, matched, _, err := detectProcess(ctx, p.pattern)
	if err != nil || !found {
		return nil, nil
	}
	return []domain.DiscoveredProvider{{
		ID:   fmt.Sprintf("proc-%s", strings.ToLower(p.pattern)),
		Name: p.name, Kind: p.kind,
		Method: domain.DiscoveryMethodProcess, Status: domain.DiscoveryStatusRunning,
		ProcessName: matched, LastSeen: time.Now().UTC(),
	}}, nil
}

// userHome returns the current user's home directory, or "" when it cannot be
// determined. Callers must skip home-relative probes on "": filepath.Join("", x)
// is a path relative to the working directory, which would make a project's own
// .claude/ folder look like the user's configuration.
func userHome() string {
	h, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return h
}

// detectProcess looks for a running process by name with the tool of the operating system.
func detectProcess(ctx context.Context, pattern string) (bool, string, int, error) {
	if goos == "windows" {
		return detectProcessWindows(ctx, pattern)
	}
	return detectProcessPgrep(ctx, pattern)
}

// detectProcessPgrep looks for a process with pgrep; no match is not an error.
func detectProcessPgrep(ctx context.Context, pattern string) (bool, string, int, error) {
	out, err := runPgrep(ctx, pattern)
	if err != nil {
		return false, "", 0, nil
	}
	found, name, pid := parsePgrep(string(out), pattern)
	return found, name, pid, nil
}

// parsePgrep interprets `pgrep -lf` output ("<pid> <command line>" per line).
// Only the first match is used; when no command column is present the pattern
// itself is returned as the name.
func parsePgrep(out, pattern string) (found bool, name string, pid int) {
	line, _, _ := strings.Cut(strings.TrimSpace(out), "\n")
	line = strings.TrimSpace(line)
	if line == "" {
		return false, "", 0
	}
	parts := strings.SplitN(line, " ", 2)
	name = pattern
	if len(parts) == 2 {
		pid, _ = strconv.Atoi(parts[0])
		name = strings.TrimSpace(parts[1])
		if idx := strings.Index(name, " "); idx > 0 {
			name = name[:idx]
		}
	}
	return true, name, pid
}

// detectProcessWindows looks for a process in the output of tasklist.
func detectProcessWindows(ctx context.Context, pattern string) (bool, string, int, error) {
	out, err := runTasklist(ctx)
	if err != nil {
		return false, "", 0, fmt.Errorf("sys_scanner: tasklist: %w", err)
	}
	found, name, pid := parseTasklist(string(out), pattern)
	return found, name, pid, nil
}

// parseTasklist interprets `tasklist /fo csv /nh` output and returns the first
// process whose line contains pattern (case-insensitive), with its image name
// and PID.
func parseTasklist(out, pattern string) (found bool, name string, pid int) {
	lower := strings.ToLower(pattern)
	for _, line := range strings.Split(out, "\n") {
		if !strings.Contains(strings.ToLower(line), lower) {
			continue
		}
		line = strings.TrimSpace(line)
		parts := strings.Split(line, ",")
		if len(parts) > 1 {
			pid, _ = strconv.Atoi(strings.Trim(parts[1], `"`))
		}
		if len(line) > 0 && line[0] == '"' {
			if end := strings.Index(line[1:], "\""); end >= 0 {
				return true, line[1 : end+1], pid
			}
		}
		return true, pattern, pid
	}
	return false, "", 0
}

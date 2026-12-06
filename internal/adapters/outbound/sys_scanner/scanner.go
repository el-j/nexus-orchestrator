// Package sys_scanner implements the ports.SystemScanner interface.
package sys_scanner

import (
	"context"
	"net/http"
	"os/exec"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

var _ ports.SystemScanner = (*Scanner)(nil)

// Scanner finds LLM providers installed or running on the local machine.
type Scanner struct {
	httpClient *http.Client
	workspaces ports.WorkspacePolicy
}

// New returns a Scanner that probes endpoints with a short-timeout HTTP client.
func New() *Scanner {
	return &Scanner{httpClient: &http.Client{Timeout: 2 * time.Second}}
}

// SetWorkspaces confines project plan discovery to configured workspace roots.
func (s *Scanner) SetWorkspaces(workspaces ports.WorkspacePolicy) {
	s.workspaces = workspaces
}

type portTarget struct {
	name, endpoint string
	port           int
	kind           domain.ProviderKind
}

type cliTarget struct {
	binary, name string
	kind         domain.ProviderKind
}

type processPattern struct {
	pattern, name string
	kind          domain.ProviderKind
}

var portTargets = []portTarget{
	{"LM Studio", "/v1/models", 1234, domain.ProviderKindLMStudio},
	{"Ollama", "/api/tags", 11434, domain.ProviderKindOllama},
	{"LocalAI", "/v1/models", 8080, domain.ProviderKindLocalAI},
	{"vLLM", "/v1/models", 8000, domain.ProviderKindVLLM},
	{"text-generation-webui", "/v1/models", 5000, domain.ProviderKindTextGenUI},
	{"Antigravity", "/v1/models", 4315, domain.ProviderKindDesktopApp},
}

var cliTargets = []cliTarget{
	{"claude", "Claude CLI", domain.ProviderKindCLI},
	{"copilot", "GitHub Copilot CLI", domain.ProviderKindCLI},
	{"agy", "Google Antigravity CLI", domain.ProviderKindCLI},
	{"ollama", "Ollama CLI", domain.ProviderKindOllama},
	{"lms", "LM Studio CLI", domain.ProviderKindLMStudio},
	{"aichat", "aichat", domain.ProviderKindCLI},
	{"llm", "llm (Python)", domain.ProviderKindCLI},
}

var processPatterns = []processPattern{
	{"Claude", "Claude", domain.ProviderKindDesktopApp},
	{"Antigravity", "Antigravity", domain.ProviderKindDesktopApp},
	{"ChatGPT", "ChatGPT", domain.ProviderKindDesktopApp},
	{"Copilot", "Copilot", domain.ProviderKindDesktopApp},
}

// Scan probes the known ports, CLIs and processes and returns every provider found.
func (s *Scanner) Scan(ctx context.Context) ([]domain.DiscoveredProvider, error) {
	deadline := time.Now().Add(5 * time.Second)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	ctx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()
	type probeFn func() ([]domain.DiscoveredProvider, error)
	var probes []probeFn
	for _, t := range portTargets {
		t := t
		probes = append(probes, func() ([]domain.DiscoveredProvider, error) { return s.probePort(ctx, t) })
	}
	for _, t := range cliTargets {
		t := t
		probes = append(probes, func() ([]domain.DiscoveredProvider, error) { return s.probeCLI(ctx, t) })
	}
	for _, p := range processPatterns {
		p := p
		probes = append(probes, func() ([]domain.DiscoveredProvider, error) { return s.probeProcess(ctx, p) })
	}
	const concurrency = 8
	sem := make(chan struct{}, concurrency)
	type result struct {
		providers []domain.DiscoveredProvider
		err       error
	}
	resultCh := make(chan result, len(probes))
	var wg sync.WaitGroup
	for _, probe := range probes {
		probe := probe
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				resultCh <- result{err: ctx.Err()}
				return
			}
			provs, err := probe()
			resultCh <- result{providers: provs, err: err}
		}()
	}
	go func() { wg.Wait(); close(resultCh) }()
	var found [][]domain.DiscoveredProvider
	for r := range resultCh {
		if r.err != nil {
			continue // a probe that failed (or was cancelled) reports nothing: the others still count
		}
		found = append(found, r.providers)
	}
	return mergeByName(found), nil
}

// mergeByName joins what the probes found: one entry per provider name, the entries of a name merged
// (see mergeProviders), sorted by name.
func mergeByName(found [][]domain.DiscoveredProvider) []domain.DiscoveredProvider {
	rawByName := make(map[string]domain.DiscoveredProvider)
	for _, list := range found {
		for _, p := range list {
			if ex, ok := rawByName[p.Name]; ok {
				rawByName[p.Name] = mergeProviders(ex, p)
			} else {
				rawByName[p.Name] = p
			}
		}
	}
	providers := make([]domain.DiscoveredProvider, 0, len(rawByName))
	for _, p := range rawByName {
		providers = append(providers, p)
	}
	sort.Slice(providers, func(i, j int) bool { return providers[i].Name < providers[j].Name })
	return providers
}

// mergeProviders joins two sightings of one provider, keeping the better status and filling in what the
// first lacks.
func mergeProviders(a, b domain.DiscoveredProvider) domain.DiscoveredProvider {
	out := a
	if statusRank(b.Status) > statusRank(out.Status) {
		out.Status = b.Status
	}
	if strings.HasPrefix(b.ID, "port-") && !strings.HasPrefix(out.ID, "port-") {
		out.ID = b.ID
	}
	if out.BaseURL == "" {
		out.BaseURL = b.BaseURL
	}
	if out.CLIPath == "" {
		out.CLIPath = b.CLIPath
	}
	if out.ProcessName == "" {
		out.ProcessName = b.ProcessName
	}
	if len(out.Models) == 0 {
		out.Models = b.Models
	}
	return out
}

// statusRank orders discovery statuses so the most certain one wins when sightings are merged.
func statusRank(s domain.DiscoveryStatus) int {
	switch s {
	case domain.DiscoveryStatusReachable:
		return 3
	case domain.DiscoveryStatusRunning:
		return 2
	case domain.DiscoveryStatusInstalled:
		return 1
	}
	return 0
}

// Seams replaced by tests; production code never reassigns them.
var (
	goos = runtime.GOOS
	// runPgrep returns the output of `pgrep -lf pattern`.
	runPgrep = func(ctx context.Context, pattern string) ([]byte, error) {
		return exec.CommandContext(ctx, "pgrep", "-lf", pattern).Output()
	}
	// runTasklist returns the output of `tasklist /fo csv /nh`.
	runTasklist = func(ctx context.Context) ([]byte, error) {
		return exec.CommandContext(ctx, "tasklist", "/fo", "csv", "/nh").Output()
	}
)

package cli

import (
	"bytes"
	"net"
	"strings"
	"testing"

	"nexus-orchestrator/internal/adapters/inbound/gateway"
	"nexus-orchestrator/internal/core/services"
)

func TestExposureWarning_OnlyForAnOpenProxyBeyondThisMachine(t *testing.T) {
	for host, want := range map[string]bool{"127.0.0.1": false, "localhost": false, "::1": false, "0.0.0.0": true, "": true, "192.168.1.5": true} {
		got := exposureWarning(host, false)
		if (got != "") != want {
			t.Errorf("host %q without a key: warning %q, want one: %v", host, got, want)
		}
		if exposureWarning(host, true) != "" {
			t.Errorf("host %q with a key must not warn", host)
		}
	}
	if w := exposureWarning("0.0.0.0", false); !strings.Contains(w, "--api-key") || !strings.Contains(w, "TLS") {
		t.Errorf("the warning must say what to do: %q", w)
	}
}

func TestRouterCLI_Serve_WarnsOnStderrWhenOpenBeyondThisMachine(t *testing.T) {
	oldNetListen := netListen
	defer func() { netListen = oldNetListen }()
	netListen = func(string, string) (net.Listener, error) { return &failingListener{}, nil }

	c := &routerTestClient{name: "Ollama", model: "codellama", alive: true}
	disc := services.NewDiscoveryService(c)
	cmd := NewRouterStandaloneCmd(gateway.NewGateway(gateway.Config{}, disc), disc, nil)
	var errOut bytes.Buffer
	cmd.SetErr(&errOut)
	cmd.SetArgs([]string{"serve", "--host", "0.0.0.0"})
	_ = cmd.Execute() // the fake listener fails at once; only the start-up output matters here
	if !strings.Contains(errOut.String(), "WARNING") || !strings.Contains(errOut.String(), "--api-key") {
		t.Errorf("stderr = %q", errOut.String())
	}
}

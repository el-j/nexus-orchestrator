package httpapi

import (
	"bytes"
	"context"
	"errors"
	"log"
	"strings"
	"testing"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// tokenOrch answers GetRuntimeConfig with a fixed token or error.
type tokenOrch struct {
	ports.Orchestrator // nil: only GetRuntimeConfig is ever called
	token              string
	err                error
}

func (o tokenOrch) GetRuntimeConfig(context.Context) (domain.RuntimeConfig, error) {
	return domain.RuntimeConfig{APIToken: o.token}, o.err
}

func TestExposureWarning(t *testing.T) {
	if exposureWarning(false, "127.0.0.1:63987") != "" || exposureWarning(true, "0.0.0.0:63987") != "" {
		t.Error("loopback, or a token, means no warning")
	}
	if w := exposureWarning(false, "0.0.0.0:63987"); !strings.Contains(w, "NEXUS_API_TOKEN") || !strings.Contains(w, "TLS") {
		t.Errorf("warning = %q", w)
	}
}

func TestWarnIfExposed_LogsOnlyWhenTheDaemonIsOpenBeyondThisMachine(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(log.Writer()) })
	for _, c := range []struct {
		name string
		o    tokenOrch
		addr string
		warn bool
	}{
		{"open on all interfaces", tokenOrch{}, "0.0.0.0:1", true},
		{"token set", tokenOrch{token: "t"}, "0.0.0.0:1", false},
		{"loopback", tokenOrch{}, "127.0.0.1:1", false},
		{"config unreadable counts as no token", tokenOrch{err: errors.New("x")}, "0.0.0.0:1", true},
	} {
		buf.Reset()
		warnIfExposed(context.Background(), c.o, c.addr)
		if got := strings.Contains(buf.String(), "WARNING"); got != c.warn {
			t.Errorf("%s: warned = %v, want %v (%q)", c.name, got, c.warn, buf.String())
		}
	}
}

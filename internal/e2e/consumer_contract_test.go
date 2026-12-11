//go:build e2e

package e2e_test

import (
	"fmt"
	"path/filepath"
	"testing"

	"nexus-orchestrator/internal/contract"
	"nexus-orchestrator/internal/contract/consumer"
)

// Every consumer of the published contract (docs/contract/consumers/) is played against the real daemon
// binary built from this checkout: the requests it really sends and the reply fields it really reads. A
// release that breaks Virtual Agency or an independent CLI/MCP script fails here, with the consumer, the
// scenario and the step named.
func TestConsumersOfThePublishedContractPassAgainstTheRealDaemon(t *testing.T) {
	fixtures, err := consumer.Load(filepath.Join(repoRoot(t), contract.Dir, "consumers"))
	if err != nil {
		t.Fatal(err)
	}
	for i, f := range fixtures {
		t.Run(f.Consumer, func(t *testing.T) {
			d := startDaemon(t, nil, daemonOpts{})
			d.waitHealthy()
			env := consumer.Env{
				HTTP: d.http,
				MCP:  d.mcp,
				Vars: map[string]string{"project": t.TempDir(), "key": fmt.Sprintf("%s-%d", t.Name()[len(t.Name())-4:], i)},
			}
			for _, problem := range consumer.Run(f, env) {
				t.Error(problem)
			}
			if t.Failed() {
				t.Logf("daemon log:\n%s", d.logs())
			}
		})
	}
}

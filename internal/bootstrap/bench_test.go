package bootstrap_test

import (
	"bytes"
	"context"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"nexus-orchestrator/internal/adapters/inbound/httpapi"
	"nexus-orchestrator/internal/bootstrap"
)

// startBench starts a full runtime (database, services, REST and MCP servers) on free ports and waits until
// the REST API answers.
func startBench(b *testing.B) (rt *bootstrap.Runtime, base string) {
	b.Helper()
	// The daemon logs every request; that would interleave with the benchmark's result lines.
	log.SetOutput(io.Discard)
	b.Cleanup(func() { log.SetOutput(os.Stderr) })
	b.Setenv("HOME", b.TempDir())
	b.Setenv("USERPROFILE", b.TempDir())
	cfg := bootstrap.Config{
		DBPath: filepath.Join(b.TempDir(), "bench.db"), ListenAddr: benchAddr(b), MCPAddr: benchAddr(b),
		ScanInterval: time.Hour,
	}
	rt, err := bootstrap.Start(context.Background(), cfg, httpapi.NewLogHubWithWriter(io.Discard))
	if err != nil {
		b.Fatal(err)
	}
	base = "http://" + cfg.ListenAddr
	for deadline := time.Now().Add(10 * time.Second); ; {
		resp, err := http.Get(base + "/api/health")
		if err == nil {
			resp.Body.Close()
			break
		}
		if time.Now().After(deadline) {
			b.Fatalf("the REST API never answered: %v", err)
		}
		time.Sleep(5 * time.Millisecond)
	}
	return rt, base
}

// benchAddr reserves a free local address by listening and closing at once.
func benchAddr(b *testing.B) string {
	b.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		b.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}

// BenchmarkDaemonStartup measures the time from Start to a REST API that answers, with a fresh database.
func BenchmarkDaemonStartup(b *testing.B) {
	for i := 0; i < b.N; i++ {
		rt, _ := startBench(b)
		b.StopTimer()
		rt.Close()
		b.StartTimer()
	}
}

// BenchmarkHealthRoundTrip measures one request through the full REST middleware stack.
func BenchmarkHealthRoundTrip(b *testing.B) {
	rt, base := startBench(b)
	defer rt.Close()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		resp, err := http.Get(base + "/api/health")
		if err != nil {
			b.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}
}

// BenchmarkDraftThroughput measures storing a task draft over REST: request, validation and one database write.
func BenchmarkDraftThroughput(b *testing.B) {
	rt, base := startBench(b)
	defer rt.Close()
	project := b.TempDir()
	body := []byte(`{"projectPath":"` + filepath.ToSlash(project) + `","instruction":"benchmark","role":"coder"}`)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		resp, err := http.Post(base+"/api/tasks/draft", "application/json", bytes.NewReader(body))
		if err != nil {
			b.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusCreated {
			b.Fatalf("HTTP %d", resp.StatusCode)
		}
	}
}

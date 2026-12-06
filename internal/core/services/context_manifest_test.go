package services_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"

	"nexus-orchestrator/internal/core/domain"
)

// manifestOf reads the "context manifest:" line the engine writes into a task's log.
func manifestOf(t *testing.T, logs string) []domain.ContextDelivery {
	t.Helper()
	for _, line := range strings.Split(logs, "\n") {
		if rest, ok := strings.CutPrefix(line, domain.ContextManifestPrefix); ok {
			var out []domain.ContextDelivery
			if err := json.Unmarshal([]byte(rest), &out); err != nil {
				t.Fatalf("manifest %q: %v", rest, err)
			}
			return out
		}
	}
	t.Fatalf("no manifest line in the log:\n%s", logs)
	return nil
}

func hashOf(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func TestContextManifest_ListsEveryFileInOrderWithItsExactBytesAndHash(t *testing.T) {
	a, b := goFile("a", 2), "plain text, not code\n"
	fs := &headerFS{files: map[string]string{"a.go": a, "docs/b.txt": b}}
	llm := &scriptLLM{name: "p", alive: true}
	e := newEngine(t, fs, nil, nil, llm)
	got := e.runOne(e.queue(domain.Task{Instruction: "use them", ContextFiles: []string{"docs/b.txt", "a.go"}, ProjectPath: t.TempDir()}), domain.StatusCompleted)
	m := manifestOf(t, got.Logs)
	if len(m) != 2 || m[0].Path != "docs/b.txt" || m[1].Path != "a.go" {
		t.Fatalf("the manifest keeps the order of contextFiles: %+v", m)
	}
	if m[0].Bytes != len(b) || m[0].SHA256 != hashOf(b) || m[0].Delivery != domain.DeliveryFull {
		t.Errorf("b = %+v", m[0])
	}
	if m[1].Bytes != len(a) || m[1].SHA256 != hashOf(a) || m[1].Delivery != domain.DeliveryFull {
		t.Errorf("a = %+v", m[1])
	}
}

func TestContextManifest_SaysWhenAFileWasOutlinedOrShortenedAndStillHashesTheWholeFile(t *testing.T) {
	big, huge := goFile("big", 60), goFile("huge", 200)
	fs := &headerFS{files: map[string]string{"big.go": big, "huge.go": huge, "small.go": goFile("s", 1)}}
	llm := &scriptLLM{name: "p", alive: true}
	e := newEngine(t, fs, nil, nil, llm)
	dir := budgetProject(t, `{"contextBudget":300}`)
	got := e.runOne(e.queue(domain.Task{Instruction: "use them", ContextFiles: []string{"big.go", "small.go", "huge.go"}, ProjectPath: dir}), domain.StatusCompleted)
	m := manifestOf(t, got.Logs)
	deliveries := map[string]string{}
	for _, d := range m {
		deliveries[d.Path] = d.Delivery
		if d.Path == "big.go" && (d.SHA256 != hashOf(big) || d.Bytes != len(big)) {
			t.Errorf("a trimmed file is still described by the whole file: %+v", d)
		}
	}
	if deliveries["big.go"] == domain.DeliveryFull && deliveries["huge.go"] == domain.DeliveryFull {
		t.Errorf("nothing was trimmed although the budget is tiny: %v", deliveries)
	}
	for path, d := range deliveries {
		if d != domain.DeliveryFull && d != domain.DeliveryOutline && d != domain.DeliveryShortened {
			t.Errorf("%s: delivery %q", path, d)
		}
	}
}

func TestContextStrict_AFileThatDoesNotFitFailsTheTaskBeforeTheModelIsCalled(t *testing.T) {
	fs := &headerFS{files: map[string]string{"x.go": goFile("x", 200)}}
	llm := &scriptLLM{name: "p", alive: true}
	e := newEngine(t, fs, nil, nil, llm)
	dir := budgetProject(t, `{"contextBudget":150,"contextStrict":true}`)
	got := e.runOne(e.queue(domain.Task{Instruction: "needs all of it", ContextFiles: []string{"x.go"}, ProjectPath: dir}), domain.StatusFailed)
	if !strings.Contains(got.Logs, "context does not fit") || !strings.Contains(got.Logs, "contextStrict") {
		t.Errorf("the failure must say why: %s", got.Logs)
	}
	if len(llm.prompts) != 0 {
		t.Error("the model must not be called with a context that was not delivered exactly")
	}
}

func TestContextStrict_ADeliveryThatFitsIsExactAndAnUnbudgetedProjectIsUnaffected(t *testing.T) {
	x := goFile("x", 2)
	fs := &headerFS{files: map[string]string{"x.go": x}}
	for name, policy := range map[string]string{
		"strict with room":   `{"contextBudget":50000,"contextStrict":true}`,
		"strict, no budget":  `{"contextStrict":true}`,
		"budget, not strict": `{"contextBudget":50000}`,
	} {
		llm := &scriptLLM{name: "p", alive: true}
		e := newEngine(t, fs, nil, nil, llm)
		got := e.runOne(e.queue(domain.Task{Instruction: "go", ContextFiles: []string{"x.go"}, ProjectPath: budgetProject(t, policy)}), domain.StatusCompleted)
		if m := manifestOf(t, got.Logs); len(m) != 1 || m[0].Delivery != domain.DeliveryFull || m[0].SHA256 != hashOf(x) {
			t.Errorf("%s: manifest = %+v", name, m)
		}
		if !strings.Contains(llm.prompts[0], x) {
			t.Errorf("%s: the file must be in the prompt whole", name)
		}
	}
}

func TestContextManifest_NoContextFilesMeansNoManifest(t *testing.T) {
	llm := &scriptLLM{name: "p", alive: true}
	e := newEngine(t, &headerFS{files: map[string]string{}}, nil, nil, llm)
	got := e.runOne(e.queue(domain.Task{Instruction: "no files", ProjectPath: t.TempDir()}), domain.StatusCompleted)
	if strings.Contains(got.Logs, domain.ContextManifestPrefix) {
		t.Errorf("logs: %s", got.Logs)
	}
}

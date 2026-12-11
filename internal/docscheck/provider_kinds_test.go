package docscheck

import (
	"regexp"
	"strings"
	"testing"

	"nexus-orchestrator/internal/bootstrap"
	"nexus-orchestrator/internal/core/domain"
)

// Every provider kind the docs name for POST /api/providers is one the daemon can build. The API reference
// once listed "openai-compat", which the daemon rejects as an unknown kind (the real kind is "openaicompat").
func TestDocumentedProviderKindsAreAccepted(t *testing.T) {
	ref := read(t, "docs/api-reference.md")
	start := strings.Index(ref, "### Register Provider")
	if start < 0 {
		t.Fatal("docs/api-reference.md has no 'Register Provider' section")
	}
	section := ref[start:]
	if end := strings.Index(section[3:], "\n### "); end > 0 {
		section = section[:end+3]
	}
	row := regexp.MustCompile("(?m)^\\| `kind`.*$").FindString(section)
	kinds := regexp.MustCompile("`([a-z-]+)`").FindAllStringSubmatch(strings.TrimPrefix(row, "| `kind`"), -1)
	if len(kinds) == 0 {
		t.Fatalf("no kinds found in the kind row: %q", row)
	}
	for _, m := range kinds {
		cfg := domain.ProviderConfig{Name: "x", Kind: domain.ProviderKind(m[1]), BaseURL: "http://127.0.0.1:9/v1", APIKey: "k", Model: "m"}
		if _, err := bootstrap.BuildProviderFromConfig(cfg); err != nil && strings.Contains(err.Error(), "unknown provider kind") {
			t.Errorf("docs/api-reference.md documents kind %q, which the daemon rejects: %v", m[1], err)
		}
	}
}

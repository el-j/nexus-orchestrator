package services_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
	"nexus-orchestrator/internal/core/services"
)

func TestRedactSecrets_RemovesCredentialsFromUpstreamText(t *testing.T) {
	cases := map[string]string{
		"bearer header":   "unexpected status 401: invalid credentials " + "Bearer " + "sk-live-" + "AAAA1111secretA from 1.2.3.4",
		"basic header":    `Authorization: Basic dXNlcjpwYXNzd29yZA== rejected`,
		"key in a URL":    `Get "https://gen.example/v1/models?alt=json&key=AIzaSyD-1234567890abcdef": EOF`,
		"json field":      `{"error":{"api_key":"abcd1234efgh5678","message":"no"}}`,
		"x-api-key":       `x-api-key: ant-1234567890abcdef`,
		"sk prefix alone": `the key sk-proj-ABCDEFGH12345678 is not valid`,
	}
	for name, in := range cases {
		out := services.RedactSecrets(in)
		if out == in || strings.Contains(out, "AAAA1111") || strings.Contains(out, "dXNlcjpwYXNz") || strings.Contains(out, "AIzaSy") ||
			strings.Contains(out, "abcd1234efgh") || strings.Contains(out, "ant-123456") || strings.Contains(out, "ABCDEFGH1234") {
			t.Errorf("%s: %q -> %q", name, in, out)
		}
	}
	plain := "provider Gateway failed: connection refused (retry 1/3)"
	if services.RedactSecrets(plain) != plain {
		t.Error("text without a credential must not change")
	}
}

func TestScrubError_KeepsTheTypeOfTheErrorAndHidesTheSecret(t *testing.T) {
	pe := &domain.ProviderError{Provider: "p", Kind: domain.ErrKindRateLimited, Msg: "limit for Bearer sk-live-ZZZZ9999leak"}
	got := services.ScrubError(pe)
	if strings.Contains(got.Error(), "ZZZZ9999") {
		t.Errorf("error = %q", got)
	}
	if _, ok := domain.AsProviderError(got); !ok {
		t.Error("a scrubbed error must still be a ProviderError, or cooldowns stop working")
	}
	plain := errors.New("boom")
	if !errors.Is(services.ScrubError(plain), plain) || services.ScrubError(nil) != nil {
		t.Error("an error without a secret is returned as it is")
	}
}

func TestRedactSecrets_AlsoRemovesKnownKeysThatLookLikeNothing(t *testing.T) {
	out := services.RedactSecrets("denied: hunter2hunter2 is wrong", "hunter2hunter2", "short")
	if strings.Contains(out, "hunter2") {
		t.Errorf("out = %q", out)
	}
	if got := services.RedactSecrets("a short word", "short"); got != "a short word" {
		t.Errorf("a known value under 8 characters is too likely to be plain text to be replaced: %q", got)
	}
}

// failingConfigRepo is a provider config store whose listing fails.
type failingConfigRepo struct{ ports.ProviderConfigRepository }

func (failingConfigRepo) ListProviderConfigs(context.Context) ([]domain.ProviderConfig, error) {
	return nil, errors.New("store down")
}

func TestProviderErrorsInTheTaskLogHideStoredKeysThatHaveNoRecognisableShape(t *testing.T) {
	const key = "plainwordkey123"
	repo := newMemProviderConfigRepo()
	for _, c := range []domain.ProviderConfig{{ID: "1", Name: "with-key", APIKey: key}, {ID: "2", Name: "local", APIKey: ""}} {
		if err := repo.SaveProviderConfig(context.Background(), c); err != nil {
			t.Fatal(err)
		}
	}
	llm := &scriptLLM{name: "p", alive: true, errs: []error{errors.New("denied: " + key + " is not valid"), errors.New("denied: " + key + " is not valid"), errors.New("denied: " + key + " is not valid"), errors.New("denied: " + key)}}
	e := newEngine(t, &noopWriter{}, nil, nil, llm)
	e.orch.WithProviderConfigRepo(repo)
	got := e.runOne(e.queue(domain.Task{Instruction: "needs the provider"}), domain.StatusQueued)
	if strings.Contains(got.Logs, key) || !strings.Contains(got.Logs, "denied") {
		t.Errorf("logs: %q", got.Logs)
	}

	// A store that cannot be read leaves the shape-based redaction in place and does not stop the task.
	llm2 := &scriptLLM{name: "q", alive: true, errs: []error{errors.New("denied: Bearer abcdefgh12345678")}}
	e2 := newEngine(t, &noopWriter{}, nil, nil, llm2)
	e2.orch.WithProviderConfigRepo(failingConfigRepo{})
	got2 := e2.runOne(e2.queue(domain.Task{Instruction: "store down"}), domain.StatusQueued)
	if strings.Contains(got2.Logs, "abcdefgh12345678") {
		t.Errorf("logs: %q", got2.Logs)
	}
}

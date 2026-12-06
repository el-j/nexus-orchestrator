package cmd_runner

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type recordingRunner struct{ ran []string }

func (r *recordingRunner) Run(_ context.Context, _ string, command string) (string, error) {
	r.ran = append(r.ran, command)
	return "ok", nil
}

func TestScopedRunsOnlyAllowedPrograms(t *testing.T) {
	inner := &recordingRunner{}
	s := NewScoped(inner, []string{"go", " npm ", ""})
	for _, cmd := range []string{"go test ./...", "  npm run lint", "go", "go\ttest"} {
		if _, err := s.Run(context.Background(), "/p", cmd); err != nil {
			t.Errorf("%q should run: %v", cmd, err)
		}
	}
	if len(inner.ran) != 4 {
		t.Errorf("ran = %v", inner.ran)
	}
}

func TestScopedRefusesEverythingElse(t *testing.T) {
	for _, cmd := range []string{
		"rm -rf /", "sh -c 'go test'", "./go test", "/usr/bin/go test", "GO=1 go test",
		"go test; rm x", "go test && rm x", "go test || rm x", "go test | tee x", "go test > out",
		"go test < in", "go test `id`", "go test $(id)", "go test\nrm x", "go test & rm x", "go test ${HOME}",
		"go test $HOME", "go test 'a' \\\n rm x",
	} {
		inner := &recordingRunner{}
		out, err := NewScoped(inner, []string{"go"}).Run(context.Background(), "/p", cmd)
		if !errors.Is(err, ErrCommandNotAllowed) {
			t.Errorf("%q: err = %v, want ErrCommandNotAllowed", cmd, err)
		}
		if len(inner.ran) != 0 {
			t.Errorf("%q reached the shell", cmd)
		}
		if !strings.Contains(out, "not allowed") {
			t.Errorf("%q: the output must say why, got %q", cmd, out)
		}
	}
}

func TestScopedEmptyCommandPassesThroughAndEmptyAllowListRefusesAll(t *testing.T) {
	inner := &recordingRunner{}
	if _, err := NewScoped(inner, []string{"go"}).Run(context.Background(), "/p", "  "); err != nil || len(inner.ran) != 1 {
		t.Errorf("an empty command is the inner runner's concern: %v %v", err, inner.ran)
	}
	if _, err := NewScoped(&recordingRunner{}, nil).Run(context.Background(), "/p", "go test"); !errors.Is(err, ErrCommandNotAllowed) {
		t.Errorf("an empty allow-list allows nothing, got %v", err)
	}
}

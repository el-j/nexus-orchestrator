package cli

import (
	"bytes"
	"errors"
	"testing"

	"github.com/spf13/cobra"
)

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("closed") }

func TestPrintJSON(t *testing.T) {
	var out bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&out)
	if err := printJSON(cmd, map[string]int{"n": 1}); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "{\n  \"n\": 1\n}\n"; got != want {
		t.Fatalf("got %q, want indented JSON %q", got, want)
	}
	cmd.SetOut(failingWriter{})
	if err := printJSON(cmd, 1); err == nil {
		t.Fatal("a failing writer must surface its error")
	}
}

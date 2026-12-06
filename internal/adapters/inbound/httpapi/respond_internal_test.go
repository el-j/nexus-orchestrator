package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nexus-orchestrator/internal/core/domain"
)

func TestWriteNoContentOrError(t *testing.T) {
	cases := []struct {
		name     string
		err      error
		wantCode int
		wantBody string
	}{
		{"success is a bare 204", nil, http.StatusNoContent, ""},
		{"not found is a 404 with the given message", fmt.Errorf("lookup: %w", domain.ErrNotFound), http.StatusNotFound, "thing not found"},
		{"anything else is a generic 500 that hides the cause", errors.New("disk exploded"), http.StatusInternalServerError, "internal server error"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			writeNoContentOrError(rec, c.err, "thing not found", "do thing 1")
			if rec.Code != c.wantCode {
				t.Fatalf("status = %d, want %d", rec.Code, c.wantCode)
			}
			body := rec.Body.String()
			if c.wantBody == "" && body != "" {
				t.Fatalf("a 204 must have no body, got %q", body)
			}
			if !strings.Contains(body, c.wantBody) {
				t.Fatalf("body = %q, want it to contain %q", body, c.wantBody)
			}
			if strings.Contains(body, "disk exploded") {
				t.Fatalf("the cause must not reach the client: %q", body)
			}
		})
	}
}

package llm_lmstudio

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nexus-orchestrator/internal/core/domain"
)

func TestGenerationReportsLMStudioModelLoadFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/models" {
			fmt.Fprint(w, `{"models":[{"type":"llm","key":"model","loaded_instances":[]}]}`)
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error":{"message":"Failed to load model"}}`)
	}))
	defer srv.Close()
	a := NewLMStudioAdapter(srv.URL + "/v1")
	for name, call := range map[string]func() error{
		"generate": func() error {
			_, err := a.GenerateCode(context.Background(), "prompt")
			return err
		},
		"chat": func() error {
			_, err := a.Chat(context.Background(), nil)
			return err
		},
		"stream": func() error {
			_, err := a.ChatStream(context.Background(), []domain.Message{}, func(string) {})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			if err := call(); err == nil || !strings.Contains(err.Error(), "Failed to load model") {
				t.Fatalf("error = %v, want model load failure", err)
			}
		})
	}
}

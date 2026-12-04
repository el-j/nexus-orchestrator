package llm_lmstudio

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLMStudioBaseURLNormalizesServerRoot(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			t.Errorf("unexpected model endpoint: %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}

		fmt.Fprint(w, `{"data":[]}`)
	}))
	defer srv.Close()
	for _, base := range []string{srv.URL, srv.URL + "/", srv.URL + "/v1/"} {
		t.Run(base, func(t *testing.T) {
			a := NewLMStudioAdapter(base)
			if !a.Ping(context.Background()) {
				t.Fatal("LM Studio model endpoint unavailable")
			}
		})
	}
}

func TestLMStudioRejectsModelListErrorBodyWithHTTP200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"error":"unexpected endpoint"}`)
	}))
	defer srv.Close()
	if _, err := NewLMStudioAdapter(srv.URL).GetAvailableModels(context.Background()); err == nil {
		t.Fatal("expected an error for a model list without a data array")
	}
}

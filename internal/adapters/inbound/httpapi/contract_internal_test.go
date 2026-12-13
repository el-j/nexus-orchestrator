package httpapi

import (
	"encoding/json"
	"strings"
	"testing"
)

// Every route the server registers is either described in the contract or one of the few routes that
// are documented elsewhere. A new route without a description fails here.
func TestContract_EveryRouteIsDescribed(t *testing.T) {
	served := map[string]bool{}
	for _, rt := range Routes() {
		if !described(rt) {
			continue
		}
		key := rt.Method + " " + rt.Path
		served[key] = true
		if m, ok := operationMeta[key]; !ok || m.summary == "" || m.tag == "" {
			t.Errorf("route %s is served but has no summary and tag in operationMeta (internal/adapters/inbound/httpapi/contract_ops.go)", key)
		}
	}
	for key := range operationMeta {
		if !served[key] {
			t.Errorf("operationMeta describes %q, which is not a served route", key)
		}
	}
}

func TestContract_UIAndGatewayAreNotOperations(t *testing.T) {
	var gateway, ui bool
	for _, rt := range Routes() {
		switch {
		case rt.Method == "ANY" && rt.Path == "/v1/":
			gateway = true
		case rt.Method == "ANY" && rt.Path == "/app/":
			ui = true
		}
		if rt.Method == "ANY" && described(rt) {
			t.Errorf("%v must not be an operation", rt)
		}
	}
	if !gateway || !ui {
		t.Fatalf("the gateway and the UI are served once each, got gateway=%v ui=%v", gateway, ui)
	}
}

func TestContract_OpenAPIDescribesEveryOperation(t *testing.T) {
	doc := OpenAPI()
	if doc["openapi"] != "3.1.0" {
		t.Fatalf("openapi = %v", doc["openapi"])
	}
	if _, err := json.Marshal(doc); err != nil {
		t.Fatalf("the document must be JSON: %v", err)
	}
	paths := doc["paths"].(map[string]any)
	count := 0
	for _, rt := range Routes() {
		if !described(rt) {
			continue
		}
		count++
		op := paths[rt.Path].(map[string]any)[strings.ToLower(rt.Method)].(map[string]any)
		if op["operationId"] == "" || op["summary"] == "" {
			t.Errorf("%v lacks an id or summary", rt)
		}
		if _, ok := op["responses"].(map[string]any)["default"]; !ok {
			t.Errorf("%v lacks the error response", rt)
		}
	}
	if count < 60 {
		t.Fatalf("expected the whole REST surface, got %d operations", count)
	}
}

// The shape of a few operations that clients depend on.
func TestContract_OperationShapes(t *testing.T) {
	paths := OpenAPI()["paths"].(map[string]any)
	op := func(method, path string) map[string]any {
		return paths[path].(map[string]any)[method].(map[string]any)
	}

	submit := op("post", "/api/tasks")
	if _, ok := submit["responses"].(map[string]any)["201"]; !ok {
		t.Error("submit answers 201")
	}
	if submit["requestBody"] == nil {
		t.Error("submit has a request body")
	}
	if sec := submit["security"].([]any); len(sec) != 1 {
		t.Errorf("submit needs the bearer token, got %v", sec)
	}
	health := op("get", "/api/health")
	if sec := health["security"].([]any); len(sec) != 0 {
		t.Errorf("health is public, got security %v", sec)
	}
	events := op("get", "/api/events")
	if events["x-stream"] != true {
		t.Error("events is a stream")
	}
	if _, ok := op("delete", "/api/tasks/{id}")["responses"].(map[string]any)["204"]; !ok {
		t.Error("cancel answers 204")
	}
	if got := op("delete", "/api/tasks/{id}")["responses"].(map[string]any)["204"].(map[string]any); got["content"] != nil {
		t.Error("a 204 has no body")
	}
	params := op("get", "/api/tasks/{id}")["parameters"].([]any)
	if len(params) != 1 || params[0].(map[string]any)["in"] != "path" {
		t.Errorf("task id is a path parameter, got %v", params)
	}
	if q := op("get", "/api/tasks/backlog")["parameters"].([]any); q[0].(map[string]any)["name"] != "project" {
		t.Errorf("backlog filters by ?project=, got %v", q)
	}
}

func TestRequiresToken(t *testing.T) {
	cases := map[string]bool{
		"/api/tasks":              true,
		"/v1/chat/completions":    true,
		"/api/health":             false,
		"/api/howto":              false,
		"/api/capabilities":       false,
		"/.well-known/nexus.json": false,
		"/app/index.html":         false,
		"/ui":                     false,
		"/":                       false,
	}
	for path, want := range cases {
		if got := requiresToken(path); got != want {
			t.Errorf("requiresToken(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestOperationID(t *testing.T) {
	cases := map[Route]string{
		{Method: "GET", Path: "/api/tasks/{id}/output"}:     "get_api_tasks_by_id_output",
		{Method: "GET", Path: "/.well-known/nexus.json"}:    "get__well_known_nexus_json",
		{Method: "POST", Path: "/api/brain/ingest-content"}: "post_api_brain_ingest_content",
	}
	for rt, want := range cases {
		if got := operationID(rt); got != want {
			t.Errorf("operationID(%v) = %q, want %q", rt, got, want)
		}
	}
}

// Every successful reply with a body names its shape: a handler without a reply type in contract_ops.go leaves
// the published contract saying nothing about what a consumer receives.
func TestContract_EverySuccessfulReplyIsDescribed(t *testing.T) {
	for path, item := range OpenAPI()["paths"].(map[string]any) {
		for method, op := range item.(map[string]any) {
			for code, r := range op.(map[string]any)["responses"].(map[string]any) {
				if code[0] != '2' || code == "204" {
					continue
				}
				content, _ := r.(map[string]any)["content"].(map[string]any)
				if len(content) == 0 {
					t.Errorf("%s %s answers %s without describing the reply: give it a reply type (resp: in contract_ops.go)", method, path, code)
				}
			}
		}
	}
}

func TestContract_ProviderRegistrationReplyIsDescribed(t *testing.T) {
	post := OpenAPI()["paths"].(map[string]any)["/api/providers"].(map[string]any)["post"].(map[string]any)
	body := post["responses"].(map[string]any)["201"].(map[string]any)["content"].(map[string]any)["application/json"].(map[string]any)
	ref, _ := body["schema"].(map[string]any)["$ref"].(string)
	name := strings.TrimPrefix(ref, "#/components/schemas/")
	def := OpenAPI()["components"].(map[string]any)["schemas"].(map[string]any)[name]
	if ref == "" || def == nil {
		t.Fatalf("POST /api/providers answers 201 with %v, want a named schema", body["schema"])
	}
	raw, _ := json.Marshal(def)
	for _, field := range []string{`"name"`, `"kind"`} {
		if !strings.Contains(string(raw), field) {
			t.Errorf("the registration reply schema lacks %s: %s", field, raw)
		}
	}
}

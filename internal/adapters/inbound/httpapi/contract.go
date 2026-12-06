package httpapi

import (
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/go-chi/chi/v5"

	"nexus-orchestrator/internal/contract/schema"
	"nexus-orchestrator/internal/core/domain"
)

// ContractVersion is the version of the REST contract published in docs/contract/openapi.json. It
// follows the compatibility policy in docs/contract/README.md: a breaking change raises the major
// number, an addition the minor number.
const ContractVersion = domain.APIVersion

// Route is one served method and path.
type Route struct {
	Method string
	Path   string
}

// Routes lists every route the REST server registers, sorted by path and then method. The whole
// gateway under /v1/ and the UI under /app/ are reported once each, with the method "ANY".
func Routes() []Route {
	stub := http.NotFoundHandler()
	s := NewServer(nil, nil, nil).WithUI(stub).WithGateway(stub)
	r := chi.NewRouter()
	s.mount(r)
	seen := map[string]bool{}
	var out []Route
	// Walk only fails when a callback returns an error, and this one never does.
	_ = chi.Walk(r, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if strings.HasSuffix(route, "/*") {
			method, route = "ANY", strings.TrimSuffix(route, "*")
		}
		if key := method + " " + route; !seen[key] {
			seen[key] = true
			out = append(out, Route{Method: method, Path: route})
		}
		return nil
	})
	sort.Slice(out, func(i, j int) bool {
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		return out[i].Method < out[j].Method
	})
	return out
}

// described reports whether a route is part of the API contract: the UI routes and the gateway are
// documented elsewhere (docs/api-reference.md), not in the OpenAPI document.
func described(rt Route) bool {
	return rt.Method != "ANY" && rt.Path != "/ui" && rt.Path != "/" && rt.Path != "/app"
}

// OpenAPI returns the OpenAPI 3.1 document of the REST API, built from the route table, the operation
// descriptions and the request and response types. Every field of every payload comes from the Go
// type that the handler reads or writes.
func OpenAPI() map[string]any {
	reg := schema.NewRegistry()
	errRef := reg.Of(errorBody{})
	paths := map[string]any{}
	for _, rt := range Routes() {
		if !described(rt) {
			continue
		}
		item, _ := paths[rt.Path].(map[string]any)
		if item == nil {
			item = map[string]any{}
			paths[rt.Path] = item
		}
		item[strings.ToLower(rt.Method)] = operationOf(reg, rt, errRef)
	}
	comps := map[string]any{"securitySchemes": map[string]any{"bearer": map[string]any{
		"type": "http", "scheme": "bearer",
		"description": "Required on /api/* and /v1/* when the daemon has an API token (NEXUS_API_TOKEN or the setting). Without a token the API is open on the loopback.",
	}}}
	schemas := map[string]any{}
	for name, def := range reg.Components() {
		schemas[name] = def
	}
	comps["schemas"] = schemas
	return map[string]any{
		"openapi": "3.1.0",
		"info": map[string]any{
			"title":       "Nexus Orchestrator REST API",
			"version":     ContractVersion,
			"description": "Generated from the daemon's route table and types; do not edit. See docs/contract/README.md.",
		},
		"paths":      paths,
		"components": comps,
	}
}

// errorBody is the body of every error reply.
type errorBody struct {
	Error string `json:"error"`
}

// operationOf builds the OpenAPI operation for a route from its description.
func operationOf(reg *schema.Registry, rt Route, errRef map[string]any) map[string]any {
	m := operationMeta[rt.Method+" "+rt.Path]
	op := map[string]any{
		"operationId": operationID(rt),
		"summary":     m.summary,
		"tags":        []string{m.tag},
	}
	if m.note != "" {
		op["description"] = m.note
	}
	var params []any
	for _, name := range pathParams(rt.Path) {
		params = append(params, map[string]any{"name": name, "in": "path", "required": true, "schema": map[string]any{"type": "string"}})
	}
	for _, q := range m.query {
		params = append(params, map[string]any{"name": q, "in": "query", "schema": map[string]any{"type": "string"}})
	}
	if params != nil {
		op["parameters"] = params
	}
	if m.req != nil {
		op["requestBody"] = map[string]any{"required": true, "content": map[string]any{"application/json": map[string]any{"schema": reg.Of(m.req)}}}
	}
	if !requiresToken(rt.Path) {
		op["security"] = []any{}
	} else {
		op["security"] = []any{map[string]any{"bearer": []any{}}}
	}
	status := m.status
	if status == 0 {
		status = http.StatusOK
	}
	ok := map[string]any{"description": http.StatusText(status)}
	switch {
	case m.stream:
		ok["content"] = map[string]any{"text/event-stream": map[string]any{"schema": map[string]any{"type": "string"}}}
		op["x-stream"] = true
	case m.resp != nil:
		ok["content"] = map[string]any{"application/json": map[string]any{"schema": reg.Of(m.resp)}}
	case status != http.StatusNoContent:
		ok["content"] = map[string]any{"application/json": map[string]any{"schema": map[string]any{"type": "object"}}}
	}
	op["responses"] = map[string]any{
		fmt.Sprint(status): ok,
		"default":          map[string]any{"description": "Error: a JSON body {\"error\": message} with the matching HTTP status.", "content": map[string]any{"application/json": map[string]any{"schema": errRef}}},
	}
	return op
}

// operationID names an operation after its method and path, e.g. get_api_tasks_by_id.
func operationID(rt Route) string {
	var parts []string
	for _, seg := range strings.Split(strings.Trim(rt.Path, "/"), "/") {
		seg = strings.NewReplacer(".", "_", "-", "_").Replace(seg)
		if strings.HasPrefix(seg, "{") {
			seg = "by_" + strings.Trim(seg, "{}")
		}
		parts = append(parts, seg)
	}
	return strings.ToLower(rt.Method) + "_" + strings.Join(parts, "_")
}

// pathParams returns the {name} segments of a path in order.
func pathParams(path string) []string {
	var out []string
	for _, seg := range strings.Split(path, "/") {
		if strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}") {
			out = append(out, strings.Trim(seg, "{}"))
		}
	}
	return out
}

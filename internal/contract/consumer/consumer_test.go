package consumer

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), "no fixtures") {
		t.Errorf("empty dir: %v", err)
	}
	if _, err := Load("["); err == nil {
		t.Error("a bad glob pattern must fail")
	}
	good := `{"consumer":"c","source":"s","interactions":[{"name":"i","steps":[{"call":"GET /x","expect":{"status":200}}]}]}`
	writeFile(t, dir, "b.json", good)
	writeFile(t, dir, "a.json", strings.Replace(good, `"c"`, `"first"`, 1))
	got, err := Load(dir)
	if err != nil || len(got) != 2 || got[0].Consumer != "first" {
		t.Fatalf("fixtures are loaded in file order: %v %+v", err, got)
	}
	writeFile(t, dir, "c.json", "{nope")
	if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), "c.json") {
		t.Errorf("broken json names the file: %v", err)
	}
	if err := os.Remove(filepath.Join(dir, "c.json")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "d.json"), 0o750); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil {
		t.Error("an unreadable fixture must fail")
	}
}

func TestValidateRejectsFixturesThatCheckNothing(t *testing.T) {
	cases := map[string]string{
		"no consumer":          `{"source":"s","interactions":[{"name":"i","steps":[{"call":"GET /x","expect":{"status":200}}]}]}`,
		"no interactions":      `{"consumer":"c","source":"s","interactions":[]}`,
		"no steps":             `{"consumer":"c","source":"s","interactions":[{"name":"i","steps":[]}]}`,
		"no name":              `{"consumer":"c","source":"s","interactions":[{"steps":[{"call":"GET /x","expect":{"status":200}}]}]}`,
		"neither call nor mcp": `{"consumer":"c","source":"s","interactions":[{"name":"i","steps":[{"expect":{"status":200}}]}]}`,
		"both call and mcp":    `{"consumer":"c","source":"s","interactions":[{"name":"i","steps":[{"call":"GET /x","mcp":{"tool":"t"},"expect":{"status":200}}]}]}`,
		"no status":            `{"consumer":"c","source":"s","interactions":[{"name":"i","steps":[{"call":"GET /x","expect":{}}]}]}`,
	}
	for name, doc := range cases {
		dir := t.TempDir()
		writeFile(t, dir, "f.json", doc)
		if _, err := Load(dir); err == nil {
			t.Errorf("%s must be rejected", name)
		}
	}
}

func TestCheck(t *testing.T) {
	var v any
	_ = json.Unmarshal([]byte(`{"s":"x","n":1.5,"i":3,"b":true,"z":null,"a":[{"k":"v"},{"k":2}],"o":{"p":1},"e":"","l":[]}`), &v)
	ok := func(path string, m Matcher) {
		t.Helper()
		got, found := lookup(v, path)
		if p := check(path, got, found, m); len(p) != 0 {
			t.Errorf("%s should match: %v", path, p)
		}
	}
	bad := func(path string, m Matcher, want string) {
		t.Helper()
		got, found := lookup(v, path)
		p := check(path, got, found, m)
		if len(p) == 0 || !strings.Contains(strings.Join(p, "|"), want) {
			t.Errorf("%s should fail with %q, got %v", path, want, p)
		}
	}
	ok("s", Matcher{Type: "string", Equals: "x", OneOf: []any{"x", "y"}, NonEmpty: true})
	ok("n", Matcher{Type: "number"})
	ok("i", Matcher{Type: "integer"})
	ok("i", Matcher{Type: "number", Equals: 3})
	ok("b", Matcher{Type: "boolean"})
	ok("z", Matcher{Types: []string{"array", "null"}})
	ok("o.p", Matcher{Type: "integer"})
	ok("$", Matcher{Type: "object"})
	ok("missing", Matcher{Optional: true})
	ok("a", Matcher{Type: "array", NonEmpty: true, Items: map[string]Matcher{"k": {Types: []string{"string", "integer"}}}})

	bad("s", Matcher{Type: "integer"}, "the consumer reads integer")
	bad("n", Matcher{Type: "integer"}, "is number")
	bad("s", Matcher{Equals: "y"}, "expects y")
	bad("s", Matcher{OneOf: []any{"a", "b"}}, "accepts only")
	bad("e", Matcher{NonEmpty: true}, "is empty")
	bad("l", Matcher{NonEmpty: true}, "is empty")
	bad("missing", Matcher{Type: "string"}, "missing")
	bad("o", Matcher{Items: map[string]Matcher{"p": {}}}, "not an array")
	bad("a", Matcher{Items: map[string]Matcher{"k": {Type: "string"}}}, "a[1].k")
	bad("a", Matcher{Items: map[string]Matcher{"nope": {Type: "string"}}}, "a[0].nope: missing")

	if _, found := lookup(v, "s.deeper"); found {
		t.Error("a path through a string finds nothing")
	}
	if typeOf(make(chan int)) == "" {
		t.Error("an unknown type still has a name")
	}
	if isEmpty(5) {
		t.Error("only strings and arrays can be empty")
	}
}

// daemonStub answers like a small daemon: REST under /api and MCP under /mcp.
func daemonStub(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/echo", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		body["header"] = r.Header.Get("X-Key")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(body)
	})
	mux.HandleFunc("/api/plain", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("not json")) })
	mux.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		var rpc struct {
			Params struct {
				Name string         `json:"name"`
				Args map[string]any `json:"arguments"`
			} `json:"params"`
		}
		_ = json.NewDecoder(r.Body).Decode(&rpc)
		switch rpc.Params.Name {
		case "broken":
			_, _ = w.Write([]byte(`{"error":{"message":"nope"}}`))
		case "garbage":
			_, _ = w.Write([]byte(`<<<`))
		case "empty":
			_, _ = w.Write([]byte(`{"result":{"content":[]}}`))
		case "fail":
			_, _ = w.Write([]byte(`{"result":{"isError":true,"content":[{"text":"plain failure"}]}}`))
		default:
			text, _ := json.Marshal(rpc.Params.Args)
			_ = json.NewEncoder(w).Encode(map[string]any{"result": map[string]any{"content": []any{map[string]any{"text": string(text)}}}})
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestRun_PassesWhenTheDaemonServesWhatTheConsumerReads(t *testing.T) {
	srv := daemonStub(t)
	f := Fixture{Consumer: "c", Source: "s", Interactions: []Interaction{{Name: "i", Steps: []Step{
		{Call: "POST /api/echo", Headers: map[string]string{"X-Key": "k-{{key}}"}, Body: map[string]any{"path": "{{project}}", "list": []any{"{{key}}", 1}},
			Expect:  Expect{Status: 201, JSON: map[string]Matcher{"header": {Equals: "k-{{key}}"}, "path": {OneOf: []any{"{{project}}", "other"}}}},
			Capture: map[string]string{"echoed": "path"}},
		{MCP: &MCPCall{Tool: "echo", Arguments: map[string]any{"v": "{{echoed}}"}}, Expect: Expect{JSON: map[string]Matcher{"v": {Equals: "/p"}}}},
		{MCP: &MCPCall{Tool: "noargs"}, Expect: Expect{JSON: map[string]Matcher{"$": {Type: "object"}}}},
		{MCP: &MCPCall{Tool: "fail"}, Expect: Expect{ToolError: true}},
		{MCP: &MCPCall{Tool: "empty"}, Expect: Expect{}},
	}}}}
	if p := Run(f, Env{HTTP: srv.URL, MCP: srv.URL, Vars: map[string]string{"project": "/p", "key": "42"}}); len(p) != 0 {
		t.Fatalf("unexpected problems: %v", p)
	}
}

func TestRun_ReportsEveryMismatchWithItsPlace(t *testing.T) {
	srv := daemonStub(t)
	f := Fixture{Consumer: "va", Source: "s", Interactions: []Interaction{{Name: "scenario", Steps: []Step{
		{Call: "POST /api/echo", Body: map[string]any{"a": 1}, Expect: Expect{Status: 200, JSON: map[string]Matcher{"a": {Equals: 2}}},
			Capture: map[string]string{"x": "missing"}},
		{MCP: &MCPCall{Tool: "echo"}, Expect: Expect{ToolError: true}},
		{Call: "GET /api/plain", Expect: Expect{Status: 200, JSON: map[string]Matcher{"id": {Type: "string"}}}},
	}}}}
	p := strings.Join(Run(f, Env{HTTP: srv.URL, MCP: srv.URL}), "\n")
	for _, want := range []string{
		"va / scenario / step 1: status is 201, the consumer expects 200",
		"va / scenario / step 1: a: is 1, the consumer expects 2",
		"va / scenario / step 1: cannot capture x: missing is missing",
		"va / scenario / step 2: tool error is false, the consumer expects true",
		"va / scenario / step 3: id: missing",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("missing %q in:\n%s", want, p)
		}
	}
}

func TestRun_TransportProblems(t *testing.T) {
	srv := daemonStub(t)
	run := func(s Step) string {
		return strings.Join(Run(Fixture{Consumer: "c", Source: "s", Interactions: []Interaction{{Name: "i", Steps: []Step{s}}}}, Env{HTTP: srv.URL, MCP: srv.URL}), "|")
	}
	if p := run(Step{Call: "nospace", Expect: Expect{Status: 200}}); !strings.Contains(p, "METHOD /path") {
		t.Errorf("bad call: %s", p)
	}
	if p := run(Step{Call: "BAD METHOD /x", Expect: Expect{Status: 200}}); !strings.Contains(p, "build request") {
		t.Errorf("bad method: %s", p)
	}
	if p := run(Step{MCP: &MCPCall{Tool: "garbage"}}); !strings.Contains(p, "undecodable reply") {
		t.Errorf("garbage: %s", p)
	}
	if p := run(Step{MCP: &MCPCall{Tool: "broken"}}); !strings.Contains(p, `protocol error is "nope"`) {
		t.Errorf("an unexpected protocol error is a mismatch: %s", p)
	}
	if p := run(Step{MCP: &MCPCall{Tool: "broken"}, Expect: Expect{RPCError: "nop"}}); p != "" {
		t.Errorf("an expected protocol error matches: %s", p)
	}
	if p := run(Step{MCP: &MCPCall{Tool: "echo"}, Expect: Expect{RPCError: "nop"}}); !strings.Contains(p, "expects one containing") {
		t.Errorf("a missing protocol error is a mismatch: %s", p)
	}
	down := Env{HTTP: "http://127.0.0.1:1", MCP: "http://127.0.0.1:1"}
	f := Fixture{Consumer: "c", Source: "s", Interactions: []Interaction{{Name: "i", Steps: []Step{
		{Call: "GET /x", Expect: Expect{Status: 200}}, {MCP: &MCPCall{Tool: "t"}},
	}}}}
	if p := strings.Join(Run(f, down), "|"); !strings.Contains(p, "GET /x") || !strings.Contains(p, "mcp t") {
		t.Errorf("a daemon that is down is reported for each step: %s", p)
	}
	if p := Run(Fixture{Consumer: "c", Source: "s", Interactions: []Interaction{{Name: "i", Steps: []Step{{MCP: &MCPCall{Tool: "t"}}}}}}, Env{MCP: "http://[::1"}); len(p) == 0 || !strings.Contains(p[0], "build request") {
		t.Errorf("a bad MCP address: %v", p)
	}
}

func TestRun_PollsUntilTheReplySettles(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		status := "QUEUED"
		if calls >= 3 {
			status = "DONE"
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"status": status})
	}))
	defer srv.Close()
	step := Step{Call: "GET /t", PollSeconds: 5, Expect: Expect{Status: 200, JSON: map[string]Matcher{"status": {Equals: "DONE"}}}}
	f := Fixture{Consumer: "c", Source: "s", Interactions: []Interaction{{Name: "i", Steps: []Step{step}}}}
	if p := Run(f, Env{HTTP: srv.URL}); len(p) != 0 || calls < 3 {
		t.Fatalf("polling must wait for the settled reply: %v after %d calls", p, calls)
	}
	// Without polling the first reply decides.
	calls = 0
	step.PollSeconds = 0
	f.Interactions[0].Steps[0] = step
	if p := Run(f, Env{HTTP: srv.URL}); len(p) == 0 {
		t.Error("an unsettled reply fails without polling")
	}
}

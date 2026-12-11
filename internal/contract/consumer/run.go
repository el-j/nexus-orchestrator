package consumer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Env says where the daemon is and which values the fixtures may use as {{name}}.
type Env struct {
	// HTTP is the base URL of the REST API, MCP the base URL of the MCP server.
	HTTP, MCP string
	// Vars are the starting variables of every interaction (for example the project directory).
	Vars map[string]string
	// Client sends the requests; nil uses a client with a timeout.
	Client *http.Client
}

// Run plays every interaction of the fixture against the daemon and returns what did not match, each
// problem prefixed with the consumer, the interaction and the step. An empty result means the daemon
// serves what the consumer depends on.
func Run(f Fixture, env Env) []string {
	if env.Client == nil {
		env.Client = &http.Client{Timeout: 20 * time.Second}
	}
	var problems []string
	for _, in := range f.Interactions {
		vars := map[string]string{}
		for k, v := range env.Vars {
			vars[k] = v
		}
		for i, step := range in.Steps {
			for _, p := range runPolled(step, env, vars) {
				problems = append(problems, fmt.Sprintf("%s / %s / step %d: %s", f.Consumer, in.Name, i+1, p))
			}
		}
	}
	return problems
}

// runPolled runs a step, repeating it while it does not match when the step asks for polling.
func runPolled(s Step, env Env, vars map[string]string) []string {
	deadline := time.Now().Add(time.Duration(s.PollSeconds) * time.Second)
	for {
		problems := runStep(s, env, vars)
		if len(problems) == 0 || !time.Now().Before(deadline) {
			return problems
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// runStep sends one request, checks the reply and stores the captured values.
func runStep(s Step, env Env, vars map[string]string) []string {
	var status int
	var body any
	var toolErr bool
	var rpcErr string
	var err error
	if s.MCP != nil {
		body, toolErr, rpcErr, err = callMCP(env, *s.MCP, vars)
	} else {
		status, body, err = callREST(env, s, vars)
	}
	if err != nil {
		return []string{err.Error()}
	}
	var problems []string
	switch {
	case s.MCP == nil && status != s.Expect.Status:
		problems = append(problems, fmt.Sprintf("status is %d, the consumer expects %d", status, s.Expect.Status))
	case s.MCP != nil && !rpcErrorMatches(rpcErr, s.Expect.RPCError):
		problems = append(problems, fmt.Sprintf("protocol error is %q, the consumer expects one containing %q", rpcErr, s.Expect.RPCError))
	case s.MCP != nil && rpcErr == "" && toolErr != s.Expect.ToolError:
		problems = append(problems, fmt.Sprintf("tool error is %v, the consumer expects %v", toolErr, s.Expect.ToolError))
	}
	for path, m := range s.Expect.JSON {
		v, found := lookup(body, path)
		problems = append(problems, check(path, v, found, expandMatcher(m, vars))...)
	}
	for name, path := range s.Capture {
		v, found := lookup(body, path)
		if !found {
			problems = append(problems, fmt.Sprintf("cannot capture %s: %s is missing", name, path))
			continue
		}
		vars[name] = fmt.Sprint(v)
	}
	return problems
}

// rpcErrorMatches reports whether the protocol error got is what the step expects: none when want is
// empty, otherwise one containing want.
func rpcErrorMatches(got, want string) bool {
	if want == "" {
		return got == ""
	}
	return strings.Contains(got, want)
}

// expandMatcher replaces {{name}} in the exact and allowed values of a matcher.
func expandMatcher(m Matcher, vars map[string]string) Matcher {
	m.Equals = expand(m.Equals, vars)
	if len(m.OneOf) > 0 {
		m.OneOf = expand(m.OneOf, vars).([]any)
	}
	return m
}

// callREST sends a REST step and decodes a JSON reply (an empty or non-JSON reply decodes to nil).
func callREST(env Env, s Step, vars map[string]string) (int, any, error) {
	method, path, ok := strings.Cut(substitute(s.Call, vars), " ")
	if !ok {
		return 0, nil, fmt.Errorf("call %q must be \"METHOD /path\"", s.Call)
	}
	var reader io.Reader = http.NoBody
	if s.Body != nil {
		payload, _ := json.Marshal(expand(s.Body, vars)) // a decoded fixture always encodes
		reader = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(context.Background(), method, env.HTTP+path, reader)
	if err != nil {
		return 0, nil, fmt.Errorf("build request: %w", err)
	}
	if s.Body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range s.Headers {
		req.Header.Set(k, substitute(v, vars))
	}
	resp, err := env.Client.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("%s %s: %w", method, path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var out any
	_ = json.Unmarshal(raw, &out)
	return resp.StatusCode, out, nil
}

// callMCP calls a tool and decodes the JSON text it answers with. A JSON-RPC error is returned as rpcErr,
// because a consumer may expect one.
func callMCP(env Env, c MCPCall, vars map[string]string) (body any, toolErr bool, rpcErr string, err error) {
	args := expand(c.Arguments, vars)
	if args == nil {
		args = map[string]any{}
	}
	rpc := map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": c.Tool, "arguments": args}}
	payload, _ := json.Marshal(rpc) // plain maps always encode
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, env.MCP+"/mcp", bytes.NewReader(payload))
	if err != nil {
		return nil, false, "", fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := env.Client.Do(req)
	if err != nil {
		return nil, false, "", fmt.Errorf("mcp %s: %w", c.Tool, err)
	}
	defer resp.Body.Close()
	var reply struct {
		Result struct {
			IsError bool `json:"isError"`
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&reply); err != nil {
		return nil, false, "", fmt.Errorf("mcp %s: undecodable reply: %w", c.Tool, err)
	}
	if reply.Error != nil {
		return nil, false, reply.Error.Message, nil
	}
	var out any
	if len(reply.Result.Content) > 0 {
		_ = json.Unmarshal([]byte(reply.Result.Content[0].Text), &out) // plain-text answers decode to nil
	}
	return out, reply.Result.IsError, "", nil
}

// substitute replaces {{name}} with the variable's value.
func substitute(s string, vars map[string]string) string {
	for k, v := range vars {
		s = strings.ReplaceAll(s, "{{"+k+"}}", v)
	}
	return s
}

// expand replaces {{name}} in every string of a decoded JSON value.
func expand(v any, vars map[string]string) any {
	switch x := v.(type) {
	case string:
		return substitute(x, vars)
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = expand(e, vars)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[k] = expand(e, vars)
		}
		return out
	}
	return v
}

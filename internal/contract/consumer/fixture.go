// Package consumer runs consumer-driven contract fixtures. A fixture is written from the point of view of
// one client of the daemon (Virtual Agency, a CLI or MCP script): the requests it really sends and the
// parts of the replies it really reads. Running the fixtures against a daemon proves that the release
// still serves what that client depends on, including the serialized shape of requests and replies, not
// just that a route exists.
package consumer

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Fixture is the contract of one consumer.
type Fixture struct {
	// Consumer names the client the fixture speaks for.
	Consumer string `json:"consumer"`
	// Source says where the expectations come from, so a reader can check them against the client.
	Source string `json:"source"`
	// Interactions are independent scenarios; each starts with its own variables.
	Interactions []Interaction `json:"interactions"`
}

// Interaction is one scenario: a sequence of steps that may pass values to each other.
type Interaction struct {
	Name  string `json:"name"`
	Steps []Step `json:"steps"`
}

// Step is one request and what the consumer expects of the reply.
type Step struct {
	// Call is "METHOD /path" for a REST request; {{name}} is replaced by a variable.
	Call string `json:"call,omitempty"`
	// MCP calls a tool over the MCP endpoint instead.
	MCP *MCPCall `json:"mcp,omitempty"`
	// Headers are sent with a REST request.
	Headers map[string]string `json:"headers,omitempty"`
	// Body is the JSON body of a REST request; strings in it may use {{name}}.
	Body any `json:"body,omitempty"`
	// Expect is what the consumer relies on in the reply.
	Expect Expect `json:"expect"`
	// PollSeconds repeats the step every 100 ms until it matches, for at most that many seconds; it is for
	// replies that settle asynchronously, such as a task leaving the queue.
	PollSeconds int `json:"pollSeconds,omitempty"`
	// Capture stores values of the reply in variables for later steps: variable name to path.
	Capture map[string]string `json:"capture,omitempty"`
}

// MCPCall is a tools/call request.
type MCPCall struct {
	Tool      string `json:"tool"`
	Arguments any    `json:"arguments,omitempty"`
}

// Expect lists what a step requires of the reply.
type Expect struct {
	// Status is the HTTP status of a REST reply.
	Status int `json:"status,omitempty"`
	// ToolError is true when an MCP tool is expected to answer with isError.
	ToolError bool `json:"toolError,omitempty"`
	// RPCError, when set, expects the MCP call to fail at protocol level with a message containing it.
	RPCError string `json:"rpcError,omitempty"`
	// JSON maps a path in the reply ("$" is the whole reply, "a.b" a nested field) to what must be there.
	JSON map[string]Matcher `json:"json,omitempty"`
}

// Matcher describes one value of a reply. Only what the consumer reads is listed; other fields are free
// to appear, so adding a field is never a break.
type Matcher struct {
	// Type is one of string, number, integer, boolean, array, object, null.
	Type string `json:"type,omitempty"`
	// Types allows several of them (for example array or null).
	Types []string `json:"types,omitempty"`
	// Equals is the exact value.
	Equals any `json:"equals,omitempty"`
	// OneOf lists the allowed values.
	OneOf []any `json:"oneOf,omitempty"`
	// Optional lets the value be absent; when present it must still match.
	Optional bool `json:"optional,omitempty"`
	// NonEmpty requires a non-empty string or a non-empty array.
	NonEmpty bool `json:"nonEmpty,omitempty"`
	// Items are matchers applied to the fields of every element of an array.
	Items map[string]Matcher `json:"items,omitempty"`
}

// Load reads every *.json fixture in dir, ordered by file name.
func Load(dir string) ([]Fixture, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil || len(paths) == 0 {
		return nil, fmt.Errorf("consumer: no fixtures in %s", dir)
	}
	sort.Strings(paths)
	out := make([]Fixture, 0, len(paths))
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, fmt.Errorf("consumer: %w", err)
		}
		var f Fixture
		if err := json.Unmarshal(b, &f); err != nil {
			return nil, fmt.Errorf("consumer: %s: %w", filepath.Base(p), err)
		}
		if err := f.validate(); err != nil {
			return nil, fmt.Errorf("consumer: %s: %w", filepath.Base(p), err)
		}
		out = append(out, f)
	}
	return out, nil
}

// validate rejects a fixture that cannot be run, so a typo fails loudly instead of checking nothing.
func (f Fixture) validate() error {
	if f.Consumer == "" || f.Source == "" || len(f.Interactions) == 0 {
		return fmt.Errorf("a fixture needs a consumer, a source and interactions")
	}
	for _, in := range f.Interactions {
		if in.Name == "" || len(in.Steps) == 0 {
			return fmt.Errorf("interaction %q needs a name and steps", in.Name)
		}
		for i, s := range in.Steps {
			if (s.Call == "") == (s.MCP == nil) {
				return fmt.Errorf("%s step %d: give exactly one of call and mcp", in.Name, i+1)
			}
			if s.Call != "" && s.Expect.Status == 0 {
				return fmt.Errorf("%s step %d: a REST step must expect a status", in.Name, i+1)
			}
		}
	}
	return nil
}

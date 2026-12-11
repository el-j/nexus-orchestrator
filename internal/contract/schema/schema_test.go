package schema

import (
	"reflect"
	"testing"
	"time"
)

type inner struct {
	N int `json:"n"`
}

type counter int

type base struct {
	ID string `json:"id"`
}

type sample struct {
	base
	counter                   // an embedded unexported non-struct has no JSON name and is left out
	Name     string           `json:"name"`
	Opt      *string          `json:"opt,omitempty"`
	When     time.Time        `json:"when"`
	Wait     time.Duration    `json:"wait"`
	Tags     []string         `json:"tags"`
	Raw      []byte           `json:"raw"`
	Labels   map[string]int   `json:"labels"`
	Child    inner            `json:"child"`
	Anon     struct{ A bool } `json:"anon"`
	Any      any              `json:"any"`
	Ratio    float64          `json:"ratio"`
	Skipped  string           `json:"-"`
	hidden   string           //nolint:unused // proves unexported fields are left out
	Untagged string
	Self     *sample            `json:"self,omitempty"`
	Fixed    [2]inner           `json:"fixed"`
	Nested   map[string][]inner `json:"nested"`
}

func TestOf_MapsGoTypesToSchema(t *testing.T) {
	r := NewRegistry()
	got := r.Of(&sample{counter: 3})
	if got["$ref"] != "#/components/schemas/sample" {
		t.Fatalf("a named struct is referenced, got %v", got)
	}
	def := r.Components()["sample"]
	props := def["properties"].(map[string]any)
	cases := map[string]map[string]any{
		"id":       {"type": "string"},
		"name":     {"type": "string"},
		"opt":      {"type": "string"},
		"when":     {"type": "string", "format": "date-time"},
		"wait":     {"type": "integer", "description": "nanoseconds"},
		"raw":      {"type": "string", "format": "byte"},
		"ratio":    {"type": "number"},
		"any":      {},
		"child":    {"$ref": "#/components/schemas/inner"},
		"Untagged": {"type": "string"},
		"self":     {"$ref": "#/components/schemas/sample"},
	}
	for name, want := range cases {
		if !reflect.DeepEqual(props[name], want) {
			t.Errorf("property %q = %v, want %v", name, props[name], want)
		}
	}
	for _, name := range []string{"Skipped", "hidden", "base", "counter"} {
		if _, ok := props[name]; ok {
			t.Errorf("property %q must not be listed", name)
		}
	}
	if props["tags"].(map[string]any)["type"] != "array" || props["labels"].(map[string]any)["type"] != "object" {
		t.Errorf("slice and map shapes wrong: %v %v", props["tags"], props["labels"])
	}
	if props["anon"].(map[string]any)["type"] != "object" {
		t.Errorf("an anonymous struct is inlined, got %v", props["anon"])
	}
	if _, has := def["required"]; has {
		t.Error("no field is marked required: the same type is a request and a reply")
	}
}

func TestOf_NilIsAnyValue(t *testing.T) {
	if got := NewRegistry().Of(nil); len(got) != 0 {
		t.Fatalf("nil should give the empty (any) schema, got %v", got)
	}
}

type clashA struct{ X int }

func TestRegistry_TwoTypesWithOneNamePanic(t *testing.T) {
	type clashA2 = clashA
	r := NewRegistry()
	r.Of(clashA2{})
	r.Of(clashA{}) // the same type again is fine
	defer func() {
		if recover() == nil {
			t.Fatal("two different types with the same name must panic")
		}
	}()
	r.Of(otherPkgClash())
}

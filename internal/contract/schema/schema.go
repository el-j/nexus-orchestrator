// Package schema builds JSON Schema (as used by OpenAPI 3.1) from Go types, so the published contract
// is derived from the types the daemon really sends and receives and cannot drift from them.
package schema

import (
	"fmt"
	"reflect"
	"strings"
	"time"
)

// Registry collects the named struct types met while building schemas. Each becomes one entry under
// components/schemas and is referenced with $ref everywhere else.
type Registry struct {
	defs  map[string]map[string]any
	types map[string]reflect.Type
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	return &Registry{defs: map[string]map[string]any{}, types: map[string]reflect.Type{}}
}

// Of returns the schema of the value's type.
func (r *Registry) Of(v any) map[string]any { return r.typeSchema(reflect.TypeOf(v)) }

// Components returns every named schema collected so far, keyed by name.
func (r *Registry) Components() map[string]map[string]any { return r.defs }

var (
	timeType     = reflect.TypeOf(time.Time{})
	durationType = reflect.TypeOf(time.Duration(0))
)

// typeSchema maps one Go type to its schema. Named structs are registered and referenced.
func (r *Registry) typeSchema(t reflect.Type) map[string]any {
	if t == nil {
		return map[string]any{}
	}
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t {
	case timeType:
		return map[string]any{"type": "string", "format": "date-time"}
	case durationType:
		return map[string]any{"type": "integer", "description": "nanoseconds"}
	}
	switch t.Kind() {
	case reflect.String:
		return map[string]any{"type": "string"}
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return map[string]any{"type": "integer"}
	case reflect.Float32, reflect.Float64:
		return map[string]any{"type": "number"}
	case reflect.Slice, reflect.Array:
		if t.Elem().Kind() == reflect.Uint8 {
			return map[string]any{"type": "string", "format": "byte"}
		}
		return map[string]any{"type": "array", "items": r.typeSchema(t.Elem())}
	case reflect.Map:
		return map[string]any{"type": "object", "additionalProperties": r.typeSchema(t.Elem())}
	case reflect.Struct:
		return r.structSchema(t)
	default: // interfaces and anything else: any JSON value
		return map[string]any{}
	}
}

// structSchema registers a struct and returns a reference to it; an anonymous struct is inlined.
func (r *Registry) structSchema(t reflect.Type) map[string]any {
	if t.Name() == "" {
		return r.objectSchema(t)
	}
	name := t.Name()
	if prev, seen := r.types[name]; seen {
		if prev != t {
			panic(fmt.Sprintf("schema: two different types are named %q (%v and %v)", name, prev, t))
		}
		return map[string]any{"$ref": "#/components/schemas/" + name}
	}
	r.types[name] = t
	r.defs[name] = map[string]any{} // placeholder so a recursive type finds itself
	r.defs[name] = r.objectSchema(t)
	return map[string]any{"$ref": "#/components/schemas/" + name}
}

// objectSchema lists the exported fields of a struct by their JSON names. No field is marked required:
// the same type serves as a request, where the caller sends only some fields, and as a reply, where the
// server sends them all, so what a handler insists on is said in the operation, not guessed from tags.
// Embedded structs without a name of their own are flattened.
func (r *Registry) objectSchema(t reflect.Type) map[string]any {
	props := map[string]any{}
	r.collect(t, props)
	return map[string]any{"type": "object", "properties": props}
}

// collect adds the fields of t to props.
func (r *Registry) collect(t reflect.Type, props map[string]any) {
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag := f.Tag.Get("json")
		if tag == "-" || (!f.IsExported() && !f.Anonymous) {
			continue
		}
		name, _, _ := strings.Cut(tag, ",")
		if f.Anonymous && name == "" && f.Type.Kind() == reflect.Struct {
			r.collect(f.Type, props)
			continue
		}
		if !f.IsExported() {
			continue
		}
		if name == "" {
			name = f.Name
		}
		props[name] = r.typeSchema(f.Type)
	}
}

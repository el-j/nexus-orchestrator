package consumer

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strings"
)

// lookup finds the value at a dotted path; "$" is the whole value. The second result is false when a
// field on the way is missing.
func lookup(v any, path string) (any, bool) {
	if path == "$" {
		return v, true
	}
	for _, part := range strings.Split(path, ".") {
		obj, ok := v.(map[string]any)
		if !ok {
			return nil, false
		}
		if v, ok = obj[part]; !ok {
			return nil, false
		}
	}
	return v, true
}

// typeOf names the JSON type of a decoded value.
func typeOf(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case string:
		return "string"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	case float64:
		if x == math.Trunc(x) {
			return "integer"
		}
		return "number"
	}
	return fmt.Sprintf("%T", v)
}

// typeAllowed reports whether the value's type is one of want; an integer is also a number.
func typeAllowed(got string, want []string) bool {
	for _, w := range want {
		if got == w || (got == "integer" && w == "number") {
			return true
		}
	}
	return false
}

// check compares a value with what the consumer expects and returns the problems found.
func check(where string, v any, found bool, m Matcher) []string {
	if !found {
		if m.Optional {
			return nil
		}
		return []string{where + ": missing"}
	}
	var problems []string
	want := m.Types
	if m.Type != "" {
		want = append([]string{m.Type}, want...)
	}
	if len(want) > 0 && !typeAllowed(typeOf(v), want) {
		return []string{fmt.Sprintf("%s: is %s, the consumer reads %s", where, typeOf(v), strings.Join(want, " or "))}
	}
	if m.Equals != nil && !sameJSON(v, m.Equals) {
		problems = append(problems, fmt.Sprintf("%s: is %v, the consumer expects %v", where, v, m.Equals))
	}
	if len(m.OneOf) > 0 && !containsJSON(m.OneOf, v) {
		problems = append(problems, fmt.Sprintf("%s: is %v, the consumer accepts only %v", where, v, m.OneOf))
	}
	if m.NonEmpty && isEmpty(v) {
		problems = append(problems, where+": is empty")
	}
	if len(m.Items) > 0 {
		problems = append(problems, checkItems(where, v, m.Items)...)
	}
	return problems
}

// checkItems applies matchers to the fields of every element of an array.
func checkItems(where string, v any, items map[string]Matcher) []string {
	list, ok := v.([]any)
	if !ok {
		return []string{where + ": the consumer reads its elements, but it is not an array"}
	}
	var problems []string
	for i, el := range list {
		for field, fm := range items {
			fv, found := lookup(el, field)
			problems = append(problems, check(fmt.Sprintf("%s[%d].%s", where, i, field), fv, found, fm)...)
		}
	}
	return problems
}

// isEmpty reports an empty string or array.
func isEmpty(v any) bool {
	switch x := v.(type) {
	case string:
		return x == ""
	case []any:
		return len(x) == 0
	}
	return false
}

// sameJSON compares two values as JSON, so 1 and 1.0 are the same.
func sameJSON(a, b any) bool {
	ab, _ := json.Marshal(a) // values come from JSON
	bb, _ := json.Marshal(b)
	var x, y any
	_ = json.Unmarshal(ab, &x)
	_ = json.Unmarshal(bb, &y)
	return reflect.DeepEqual(x, y)
}

// containsJSON reports whether list holds v.
func containsJSON(list []any, v any) bool {
	for _, e := range list {
		if sameJSON(e, v) {
			return true
		}
	}
	return false
}

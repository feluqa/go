package schemas

import (
	"encoding/json"
	"math"
	"reflect"
	"slices"
	"unicode/utf16"
)

// Match evaluates a condition against form values in JSON format. The caller
// resolves relative field paths. Missing values are treated like JSON null.
func (c Cond) Match(value func(string) any) bool { return matchCondition(c.data, value) }

func matchCondition(c map[string]any, read func(string) any) bool {
	op, _ := c["op"].(string)
	if op == "" || op == "server" {
		return false
	}
	field, _ := c["field"].(string)
	switch op {
	case "not":
		nested, ok := c["cond"].(map[string]any)
		return ok && !matchCondition(nested, read)
	case "all", "any":
		for _, item := range anyList(c["conds"]) {
			child, _ := item.(map[string]any)
			if matchCondition(child, read) == (op == "any") {
				return op == "any"
			}
		}
		return op == "all"
	}

	value, target := read(field), c["value"]
	switch op {
	case "eq", "neq":
		return conditionEqual(value, target) == (op == "eq")
	case "in", "notIn":
		for _, option := range anyList(target) {
			if conditionEqual(value, option) {
				return op == "in"
			}
		}
		return op == "notIn"
	case "empty", "notEmpty":
		list := anyList(value)
		empty := value == nil || value == "" || (list != nil && len(list) == 0)
		return empty == (op == "empty")
	case "truthy":
		switch v := value.(type) {
		case nil:
			return false
		case string:
			return v != ""
		case bool:
			return v
		default:
			n, ok := conditionNumber(v)
			return !ok || (n != 0 && !math.IsNaN(n))
		}
	case "gt", "gte", "lt", "lte":
		var comparison int
		a, aOK := conditionNumber(value)
		b, bOK := conditionNumber(target)
		if aOK && bOK && !math.IsNaN(a) && !math.IsNaN(b) {
			if a < b {
				comparison = -1
			} else if a > b {
				comparison = 1
			}
		} else if a, ok := value.(string); ok {
			b, ok := target.(string)
			if !ok {
				return false
			}
			comparison = slices.Compare(utf16.Encode([]rune(a)), utf16.Encode([]rune(b)))
		} else {
			return false
		}
		return (op == "gt" && comparison > 0) || (op == "gte" && comparison >= 0) ||
			(op == "lt" && comparison < 0) || (op == "lte" && comparison <= 0)
	}
	return false
}

func conditionEqual(a, b any) bool {
	if x, ok := conditionNumber(a); ok {
		y, ok := conditionNumber(b)
		return ok && x == y
	}
	if list := anyList(a); list != nil {
		other := anyList(b)
		if other == nil || len(list) != len(other) {
			return false
		}
		for i, v := range list {
			if !conditionEqual(v, other[i]) {
				return false
			}
		}
		return true
	}
	if object, ok := a.(map[string]any); ok {
		other, ok := b.(map[string]any)
		if !ok || len(object) != len(other) {
			return false
		}
		for k, v := range object {
			w, ok := other[k]
			if !ok || !conditionEqual(v, w) {
				return false
			}
		}
		return true
	}
	return reflect.DeepEqual(a, b)
}

func conditionNumber(value any) (float64, bool) {
	if n, ok := value.(json.Number); ok {
		f, err := n.Float64()
		return f, err == nil
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Float32, reflect.Float64:
		return v.Float(), true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return float64(v.Int()), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return float64(v.Uint()), true
	}
	return 0, false
}

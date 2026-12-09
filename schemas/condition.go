package schemas

import (
	"fmt"
	"reflect"
)

// Cond is a serializable condition: the client evaluates it against form data
// for hiddenIf/disabledIf/requiredIf. Its JSON is the locked wire shape.
type Cond struct {
	data map[string]any
}

// SchemaValue returns the JSON-ready condition representation.
func (c Cond) SchemaValue() any { return c.data }

// Data returns a copy of the condition representation.
func (c Cond) Data() map[string]any {
	out := make(map[string]any, len(c.data))
	for key, value := range c.data {
		out[key] = value
	}
	return out
}

// Operator returns the condition operator.
func (c Cond) Operator() string { s, _ := c.data["op"].(string); return s }

// Field returns the field referenced by the condition.
func (c Cond) Field() string { s, _ := c.data["field"].(string); return s }

// CondEq holds when field equals value.
func CondEq(field string, value any) Cond {
	return Cond{map[string]any{"op": "eq", "field": field, "value": value}}
}

// CondNeq holds when field does not equal value.
func CondNeq(field string, value any) Cond {
	return Cond{map[string]any{"op": "neq", "field": field, "value": value}}
}

// CondIn holds when field equals one of values.
func CondIn(field string, values ...any) Cond {
	return Cond{map[string]any{"op": "in", "field": field, "value": nonNilList(values)}}
}

// CondNotIn holds when field equals none of values.
func CondNotIn(field string, values ...any) Cond {
	return Cond{map[string]any{"op": "notIn", "field": field, "value": nonNilList(values)}}
}

// CondEmpty holds when field is null, missing, "" or an empty list.
func CondEmpty(field string) Cond { return Cond{map[string]any{"op": "empty", "field": field}} }

// CondNotEmpty is the negation of CondEmpty.
func CondNotEmpty(field string) Cond { return Cond{map[string]any{"op": "notEmpty", "field": field}} }

// CondTruthy holds when field is truthy in the JavaScript sense.
func CondTruthy(field string) Cond { return Cond{map[string]any{"op": "truthy", "field": field}} }

// CondGt holds when field is greater than value.
func CondGt(field string, value any) Cond {
	return Cond{map[string]any{"op": "gt", "field": field, "value": value}}
}

// CondGte holds when field is greater than or equal to value.
func CondGte(field string, value any) Cond {
	return Cond{map[string]any{"op": "gte", "field": field, "value": value}}
}

// CondLt holds when field is less than value.
func CondLt(field string, value any) Cond {
	return Cond{map[string]any{"op": "lt", "field": field, "value": value}}
}

// CondLte holds when field is less than or equal to value.
func CondLte(field string, value any) Cond {
	return Cond{map[string]any{"op": "lte", "field": field, "value": value}}
}

// CondAll holds when every cond holds.
func CondAll(conds ...Cond) Cond {
	return Cond{map[string]any{"op": "all", "conds": conditionValues(conds)}}
}

// CondAny holds when at least one cond holds.
func CondAny(conds ...Cond) Cond {
	return Cond{map[string]any{"op": "any", "conds": conditionValues(conds)}}
}

// CondNot holds when cond does not.
func CondNot(cond Cond) Cond { return Cond{map[string]any{"op": "not", "cond": cond.SchemaValue()}} }

// CondServer is reserved for a condition only the server can decide. The
// client does not evaluate it: it reads as false (not hidden, not disabled).
func CondServer() Cond { return Cond{map[string]any{"op": "server"}} }

// If builds a Cond from the shorthand every *If() method accepts:
// =, !=, >, >=, <, <=, in, not in, empty, not empty, truthy.
func If(field, op string, value ...any) Cond {
	var v any
	if len(value) > 0 {
		v = value[0]
	}
	switch op {
	case "=":
		return CondEq(field, v)
	case "!=":
		return CondNeq(field, v)
	case ">":
		return CondGt(field, v)
	case ">=":
		return CondGte(field, v)
	case "<":
		return CondLt(field, v)
	case "<=":
		return CondLte(field, v)
	case "in":
		return CondIn(field, listOf(value)...)
	case "not in":
		return CondNotIn(field, listOf(value)...)
	case "empty":
		return CondEmpty(field)
	case "not empty":
		return CondNotEmpty(field)
	case "truthy":
		return CondTruthy(field)
	}
	panic(fmt.Sprintf("panel: unknown condition operator %q", op))
}

func listOf(values []any) []any {
	if len(values) == 1 {
		if list := anyList(values[0]); list != nil {
			return list
		}
	}

	return values
}

func nonNilList(values []any) []any {
	if values == nil {
		return []any{}
	}

	return values
}

func anyList(value any) []any {
	if items, ok := value.([]any); ok {
		return items
	}
	rv := reflect.ValueOf(value)
	if !rv.IsValid() || (rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array) {
		return nil
	}
	out := make([]any, rv.Len())
	for i := range out {
		out[i] = rv.Index(i).Interface()
	}
	return out
}

func conditionValues(conditions []Cond) []any {
	values := make([]any, len(conditions))
	for i, condition := range conditions {
		values[i] = condition.SchemaValue()
	}
	return values
}

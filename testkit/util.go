package testkit

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"testing"

	supportformat "go.feluqa.numerimondes.com/support/format"
)

func itoa(i int) string { return strconv.Itoa(i) }

func text(v any) string { return supportformat.ToString(v) }

func show(v any) string {
	raw, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	if len(raw) > 600 {
		return string(raw[:600]) + "…"
	}

	return string(raw)
}

// looseEqual compares as JSON would: 1 and 1.0, a []string and a []any.
func looseEqual(a, b any) bool {
	var x, y any
	ra, _ := json.Marshal(a)
	rb, _ := json.Marshal(b)
	_ = json.Unmarshal(ra, &x)
	_ = json.Unmarshal(rb, &y)

	return reflect.DeepEqual(x, y)
}

// key is a record's key: a row's _key or id, or the value itself.
func key(t testing.TB, record any) any {
	t.Helper()
	if m, ok := record.(map[string]any); ok {
		if k, ok := m["_key"]; ok && k != nil {
			return k
		}
		record = m["id"]
	}
	switch v := record.(type) {
	case string, int, int64, int32, uint, uint64, float64:
		return v
	}
	t.Fatalf("testkit: a record is a row with _key or id, or a key; got %s", show(record))

	return nil
}

func keyText(t testing.TB, record any) string {
	t.Helper()

	return text(key(t, record))
}

// rowOf is the row an action is sent: a projected row as-is, a key as {_key}.
func rowOf(t testing.TB, record any) Bag {
	t.Helper()
	if record == nil {
		return Bag{}
	}
	if m, ok := record.(map[string]any); ok {
		if _, has := m["_key"]; has {
			return clone(m)
		}
	}

	return Bag{"_key": key(t, record)}
}

func keysOf(t testing.TB, records []any) []any {
	t.Helper()
	out := make([]any, len(records))
	for i, r := range records {
		out[i] = key(t, r)
	}

	return out
}

func clone(b Bag) Bag {
	out := Bag{}
	raw, _ := json.Marshal(b)
	_ = json.Unmarshal(raw, &out)

	return out
}

func bag(v any) Bag {
	b, _ := v.(map[string]any)
	if b == nil {
		return Bag{}
	}

	return b
}

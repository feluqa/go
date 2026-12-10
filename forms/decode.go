package forms

import (
	"encoding"
	"encoding/json"
	"fmt"
	supportformat "go.feluqa.numerimondes.com/support/format"
	"math"
	"reflect"
	"strconv"
	"strings"
	"time"
)

/* Typed decoding of validated data into the host's Go types. The client's
formats live here, not in every app: a select or relation id as 3 or "3", a
date or datetime string (wall clock in APP_TIMEZONE), "" / null as the zero
or nil, translations as a map per locale, uploads as stored paths. A value
that does not fit answers 422 on its own dotted path (sections.0.heading). */

// decodeAs is value as V; any V takes the value as it is.
func DecodeAs[V any](ctx Context, value any, path string) (V, error) {
	var out V
	if typed, ok := value.(V); ok {
		return typed, nil
	}
	errs := ValidationErrors{}
	decodeInto(ctx, reflect.ValueOf(&out).Elem(), value, path, errs)
	if len(errs) > 0 {
		return out, Invalid(errs)
	}
	return out, nil
}

// decodeData is the validated form data as F: a struct (or map) whose fields
// are the form's fields by json name. F's own Rules() run on the decoded value,
// failing with the same 422 shape as the fields' rules.
func DecodeData[F any](ctx Context, data Data) (F, error) {
	var out F
	errs := ValidationErrors{}
	decodeInto(ctx, reflect.ValueOf(&out).Elem(), map[string]any(data), "", errs)
	if len(errs) > 0 {
		return out, Invalid(errs)
	}
	failed, err := StructRules(ctx, &out, data)
	if err != nil {
		return out, err
	}
	if len(failed) > 0 {
		return out, Invalid(failed)
	}

	return out, nil
}

var (
	timeType      = reflect.TypeFor[time.Time]()
	unmarshalerT  = reflect.TypeFor[json.Unmarshaler]()
	textUnmarshal = reflect.TypeFor[encoding.TextUnmarshaler]()
)

func Join(path, key string) string {
	if path == "" {
		return key
	}

	return path + "." + key
}

// decodeInto sets dst from value, adding a message at path when it can't.
func decodeInto(ctx Context, dst reflect.Value, value any, path string, errs ValidationErrors) {
	fail := func(want string) {
		errs[path] = append(errs[path], fmt.Sprintf("The %s field must be %s.", fieldLabel(path), want))
	}
	t := dst.Type()
	if t.Kind() == reflect.Pointer {
		if blank(value) {
			dst.SetZero()

			return
		}
		elem := reflect.New(t.Elem())
		decodeInto(ctx, elem.Elem(), value, path, errs)
		dst.Set(elem)

		return
	}
	if t.Kind() == reflect.Interface {
		if value != nil {
			v := reflect.ValueOf(value)
			if !v.Type().AssignableTo(t) {
				fail("of type " + t.String())

				return
			}
			dst.Set(v)
		}

		return
	}
	if t == timeType {
		if blank(value) {
			dst.SetZero()

			return
		}
		moment, ok := parseInput(ctx, value)
		if !ok {
			fail("a valid date")

			return
		}
		dst.Set(reflect.ValueOf(moment))

		return
	}
	if reflect.PointerTo(t).Implements(unmarshalerT) && t.Kind() == reflect.Struct {
		raw, _ := json.Marshal(value)
		if err := dst.Addr().Interface().(json.Unmarshaler).UnmarshalJSON(raw); err != nil {
			fail("valid " + t.String())
		}

		return
	}
	if text, ok := value.(string); ok && t.Kind() != reflect.String && reflect.PointerTo(t).Implements(textUnmarshal) {
		if err := dst.Addr().Interface().(encoding.TextUnmarshaler).UnmarshalText([]byte(text)); err != nil {
			fail("valid " + t.String())
		}

		return
	}
	if blank(value) && t.Kind() != reflect.String {
		dst.SetZero()

		return
	}
	switch t.Kind() {
	case reflect.String:
		text, ok := supportformat.ScalarString(value)
		if !ok && value != nil {
			fail("a string")

			return
		}
		dst.SetString(text)
	case reflect.Bool:
		b, ok := inputBool(value)
		if !ok {
			fail("true or false")

			return
		}
		dst.SetBool(b)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, ok := inputInt(value)
		if !ok || dst.OverflowInt(n) {
			fail("an integer")

			return
		}
		dst.SetInt(n)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, ok := inputInt(value)
		if !ok || n < 0 || dst.OverflowUint(uint64(n)) {
			fail("a positive integer")

			return
		}
		dst.SetUint(uint64(n))
	case reflect.Float32, reflect.Float64:
		f, ok := inputFloat(value)
		if !ok {
			fail("a number")

			return
		}
		dst.SetFloat(f)
	case reflect.Slice:
		decodeSlice(ctx, dst, value, path, errs, fail)
	case reflect.Map:
		decodeMap(ctx, dst, value, path, errs, fail)
	case reflect.Struct:
		decodeStruct(ctx, dst, value, path, errs, fail)
	default:
		fail("of type " + t.String())
	}
}

func decodeSlice(ctx Context, dst reflect.Value, value any, path string, errs ValidationErrors, fail func(string)) {
	list, ok := value.([]any)
	if !ok {
		// A map of numeric keys (a repeater PHP-style) reads as a list in key order.
		if m, isMap := value.(map[string]any); isMap {
			list, ok = orderedList(m)
		}
	}
	if !ok {
		fail("a list")

		return
	}
	out := reflect.MakeSlice(dst.Type(), len(list), len(list))
	for i, entry := range list {
		decodeInto(ctx, out.Index(i), entry, Join(path, strconv.Itoa(i)), errs)
	}
	dst.Set(out)
}

func orderedList(m map[string]any) ([]any, bool) {
	out := make([]any, len(m))
	for key, v := range m {
		i, err := strconv.Atoi(key)
		if err != nil || i < 0 || i >= len(m) {
			return nil, false
		}
		out[i] = v
	}

	return out, true
}

func decodeMap(ctx Context, dst reflect.Value, value any, path string, errs ValidationErrors, fail func(string)) {
	m, ok := value.(map[string]any)
	if !ok || dst.Type().Key().Kind() != reflect.String {
		fail("an object")

		return
	}
	out := reflect.MakeMapWithSize(dst.Type(), len(m))
	for key, entry := range m {
		elem := reflect.New(dst.Type().Elem()).Elem()
		decodeInto(ctx, elem, entry, Join(path, key), errs)
		out.SetMapIndex(reflect.ValueOf(key).Convert(dst.Type().Key()), elem)
	}
	dst.Set(out)
}

func decodeStruct(ctx Context, dst reflect.Value, value any, path string, errs ValidationErrors, fail func(string)) {
	m, ok := value.(map[string]any)
	if !ok {
		fail("an object")

		return
	}
	for _, f := range StructFields(dst.Type()) {
		entry, present := m[f.Name]
		if !present {
			continue
		}
		decodeInto(ctx, dst.FieldByIndex(f.Index), entry, Join(path, f.Name), errs)
	}
}

// InputField is a struct field as decoding names it: its json name.
type InputField struct {
	Name  string
	Index []int
	Type  reflect.Type
}

// StructFields are t's exported fields by json name, embedded structs
// flattened; json:"-" fields are left out.
func StructFields(t reflect.Type) []InputField {
	out := []InputField{}
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		tag, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if tag == "-" {
			continue
		}
		if f.Anonymous && tag == "" && f.Type.Kind() == reflect.Struct {
			for _, inner := range StructFields(f.Type) {
				inner.Index = append([]int{i}, inner.Index...)
				out = append(out, inner)
			}

			continue
		}
		name := tag
		if name == "" {
			name = f.Name
		}
		out = append(out, InputField{Name: name, Index: []int{i}, Type: f.Type})
	}

	return out
}

func blank(value any) bool { return value == nil || value == "" }

func fieldLabel(path string) string {
	if path == "" {
		return "input"
	}

	return strings.ReplaceAll(path, "_", " ")
}

func inputBool(value any) (bool, bool) {
	switch v := value.(type) {
	case bool:
		return v, true
	case float64:
		return v != 0, v == 0 || v == 1
	case int:
		return v != 0, v == 0 || v == 1
	case int64:
		return v != 0, v == 0 || v == 1
	case string:
		switch strings.ToLower(v) {
		case "1", "true", "on", "yes":
			return true, true
		case "0", "false", "off", "no":
			return false, true
		}
	}

	return false, false
}

func inputInt(value any) (int64, bool) {
	switch v := value.(type) {
	case float64:
		if v != math.Trunc(v) || math.IsInf(v, 0) {
			return 0, false
		}

		return int64(v), true
	case int:
		return int64(v), true
	case int64:
		return v, true
	case json.Number:
		n, err := v.Int64()

		return n, err == nil
	case string:
		n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)

		return n, err == nil
	}

	return 0, false
}

func inputFloat(value any) (float64, bool) {
	switch v := value.(type) {
	case float64:
		return v, true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case json.Number:
		f, err := v.Float64()

		return f, err == nil
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)

		return f, err == nil
	}

	return 0, false
}

// inputLayouts are the date and datetime shapes the client and
// normalizeDatetimeInput send.
var inputLayouts = []string{time.DateTime, "2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02 15:04", time.DateOnly, time.TimeOnly, "15:04"}

// parseInput is a submitted date / datetime / time: an instant keeps its
// offset, a wall clock is read in the panel's timezone.
func parseInput(ctx Context, value any) (time.Time, bool) {
	text, ok := value.(string)
	if !ok {
		return time.Time{}, false
	}
	text = strings.TrimSpace(text)
	if t, err := time.Parse(time.RFC3339Nano, text); err == nil {
		return t, true
	}
	for _, layout := range inputLayouts {
		if t, err := time.ParseInLocation(layout, text, location(ctx)); err == nil {
			return t, true
		}
	}

	return time.Time{}, false
}

// Package enum describes Go enums the way an admin reads them, without
// depending on the admin: a named type whose Cases method lists its values,
// with optional Label, Color and Description methods.
//
//	type PostStatus string
//
//	const (
//		Draft     PostStatus = "draft"
//		Published PostStatus = "published"
//	)
//
//	func (PostStatus) Cases() []PostStatus { return []PostStatus{Draft, Published} }
//	func (s PostStatus) Label() string     { return strings.ToUpper(string(s[:1])) + string(s[1:]) }
//	func (s PostStatus) Color() string     { return map[PostStatus]string{Draft: "gray", Published: "success"}[s] }
package enum

import (
	"fmt"
	"reflect"
	"slices"
	"strconv"
)

// Enum is a comparable type whose zero value lists every case.
type Enum[E any] interface {
	comparable
	Cases() []E
}

// Labeled is a case with a display label.
type Labeled interface{ Label() string }

// Colored is a case with a badge color (primary, success, danger, …).
type Colored interface{ Color() string }

// Described is a case with a description.
type Described interface{ Description() string }

// Cases are E's cases, in declaration order.
func Cases[E Enum[E]]() []E {
	var zero E

	return zero.Cases()
}

// Valid reports whether value is one of E's cases.
func Valid[E Enum[E]](value E) bool { return slices.Contains(Cases[E](), value) }

// Parse is the case whose Value is text.
func Parse[E Enum[E]](text string) (E, bool) {
	for _, c := range Cases[E]() {
		if Value(c) == text {
			return c, true
		}
	}
	var zero E

	return zero, false
}

// Value is the case as it is stored: its underlying string or number, as text.
func Value(value any) string {
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.String:
		return v.String()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(v.Uint(), 10)
	case reflect.Bool:
		if v.Bool() {
			return "1"
		}

		return "0"
	}

	return fmt.Sprint(value)
}

// Label is the case's Label, else its Value.
func Label(value any) string {
	if l, ok := value.(Labeled); ok {
		return l.Label()
	}

	return Value(value)
}

// Color is the case's Color, else "".
func Color(value any) string {
	if c, ok := value.(Colored); ok {
		return c.Color()
	}

	return ""
}

// Description is the case's Description, else "".
func Description(value any) string {
	if d, ok := value.(Described); ok {
		return d.Description()
	}

	return ""
}

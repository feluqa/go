package panel

import (
	"encoding/json"
	"fmt"
	"go.feluqa.numerimondes.com/support"
	supporttext "go.feluqa.numerimondes.com/support/text"
	"reflect"
)

// Node is anything that sits in a page tree: every field, layout, block,
// widget, table, form and action builder, and a RawNode of a custom kind.
type Node interface {
	Wire(ctx *Ctx) (any, error)
}

// includer is a builder that a when() gate or an authorize() check can drop.
type includer interface {
	included(ctx *Ctx) bool
}

// RawNode is an immutable wire node: kind, options, meta and an optional name.
// Options may still contain builders; they serialize parent first.
type RawNode struct {
	Kind    string
	Options map[string]any
	Name    string
	Meta    map[string]any
	gate    gate
}

// NewNode builds a node of a custom kind, for blocks the host registers on the client.
func NewNode(kind string, options map[string]any) *RawNode {
	return newNode(kind, options, "", nil)
}

func newNode(kind string, options map[string]any, name string, meta map[string]any) *RawNode {
	if options == nil {
		options = map[string]any{}
	}
	if meta == nil {
		meta = map[string]any{}
	}

	return &RawNode{Kind: kind, Options: options, Name: name, Meta: meta}
}

// When is the server-side existence gate: false drops the node from the wire.
func (n *RawNode) When(condition bool) *RawNode {
	clone := *n
	clone.gate.set(condition)

	return &clone
}

func (n *RawNode) included(ctx *Ctx) bool { return n.gate.open() }

// Wire implements Node.
func (n *RawNode) Wire(ctx *Ctx) (any, error) {
	options, err := materializeMap(ctx, filterChildLists(ctx, n.Options))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", n.Kind, err)
	}
	supporttext.TranslateOptions(options, ctx.Text)
	meta, err := materializeMap(ctx, n.Meta)
	if err != nil {
		return nil, err
	}

	out := map[string]any{"kind": n.Kind, "options": options, "meta": meta}
	if n.Name != "" {
		out["name"] = n.Name
	}

	return out, nil
}

var (
	childListKeys = []string{"children", "fields"}
	childKeys     = []string{"prefix", "suffix"}
)

func filterChildLists(ctx *Ctx, options map[string]any) map[string]any {
	out := make(map[string]any, len(options))
	for key, value := range options {
		out[key] = value
	}
	for _, key := range childListKeys {
		if list, ok := out[key]; ok {
			out[key] = includedList(ctx, list)
		}
	}
	for _, key := range childKeys {
		if child, ok := out[key]; ok && !includes(ctx, child) {
			delete(out, key)
		}
	}

	return out
}

// includes reports whether a child survives its when() gate and authorize() check.
func includes(ctx *Ctx, child any) bool {
	if child == nil {
		return false
	}
	if gated, ok := child.(includer); ok {
		return gated.included(ctx)
	}

	return true
}

// includedList keeps the included entries of any slice, as []any.
func includedList(ctx *Ctx, list any) []any {
	out := []any{}
	for _, item := range asList(list) {
		if includes(ctx, item) {
			out = append(out, item)
		}
	}

	return out
}

// asList turns any slice into []any; a nil or non-slice value is an empty list.
func asList(list any) []any {
	if items, ok := list.([]any); ok {
		return items
	}
	rv := reflect.ValueOf(list)
	if !rv.IsValid() || (rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array) {
		return nil
	}
	out := make([]any, rv.Len())
	for i := range out {
		out[i] = rv.Index(i).Interface()
	}

	return out
}

// Materialize turns a tree of builders into plain JSON data, as the client receives it.
func Materialize(ctx *Ctx, value any) (any, error) {
	if ctx == nil {
		ctx = NewCtx(nil)
	}

	return materialize(ctx, value)
}

func materialize(ctx *Ctx, value any) (any, error) {
	switch v := value.(type) {
	case nil:
		return nil, nil
	case Node:
		wired, err := v.Wire(ctx)
		if err != nil {
			return nil, err
		}

		return materialize(ctx, wired)
	case map[string]any:
		return materializeMap(ctx, v)
	case Entries:
		out := make(Entries, len(v))
		for i, entry := range v {
			value, err := materialize(ctx, entry.Value)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", entry.Key, err)
			}
			out[i] = Entry{Key: entry.Key, Value: value}
		}

		return out, nil
	case []any:
		return materializeList(ctx, v)
	case interface{ SchemaValue() any }:
		return materialize(ctx, v.SchemaValue())
	case string, bool, int, int64, float64, json.Number:
		return v, nil
	}

	return materializeReflect(ctx, value)
}

func materializeMap(ctx *Ctx, in map[string]any) (map[string]any, error) {
	out := make(map[string]any, len(in))
	for key, item := range in {
		value, err := materialize(ctx, item)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		out[key] = value
	}

	return out, nil
}

func materializeList(ctx *Ctx, in []any) ([]any, error) {
	out := make([]any, 0, len(in))
	for i, item := range in {
		value, err := materialize(ctx, item)
		if err != nil {
			return nil, fmt.Errorf("[%d]: %w", i, err)
		}
		out = append(out, value)
	}

	return out, nil
}

// materializeReflect walks typed slices and maps (a []*ActionBuilder, a map[string]string),
// and passes any other value through for encoding/json.
func materializeReflect(ctx *Ctx, value any) (any, error) {
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		if rv.Kind() == reflect.Slice && rv.IsNil() {
			return []any{}, nil
		}

		return materializeList(ctx, asList(value))
	case reflect.Map:
		if rv.Type().Key().Kind() != reflect.String {
			return value, nil
		}
		in := make(map[string]any, rv.Len())
		iter := rv.MapRange()
		for iter.Next() {
			in[iter.Key().String()] = iter.Value().Interface()
		}

		return materializeMap(ctx, in)
	case reflect.Pointer:
		if rv.IsNil() {
			return nil, nil
		}
	}

	return value, nil
}

// gate is the when() state a builder holds; the zero value is open.
type gate struct {
	closed bool
}

func (g *gate) set(condition bool) { g.closed = !condition }

func (g gate) open() bool { return !g.closed }

// nodeList is a stored child list back as nodes; anything else is dropped.
func nodeList(list any) []Node {
	out := []Node{}
	for _, item := range asList(list) {
		if node, ok := item.(Node); ok {
			out = append(out, node)
		}
	}

	return out
}

// toAnyList is the panel boundary adapter for the shared support conversion.
func toAnyList[T any](items []T) []any { return support.AnyList(items) }

package wire

import (
	"encoding/json"
	"fmt"
	"go.feluqa.numerimondes.com/panel/dsl/node"
	"go.feluqa.numerimondes.com/panel/request"
	"go.feluqa.numerimondes.com/schemas"
	"go.feluqa.numerimondes.com/support"
	supporttext "go.feluqa.numerimondes.com/support/text"
	"reflect"
)

// Node is anything that sits in a page tree: every field, layout, block,
// widget, table, form and action builder, and a RawNode of a custom kind.
type Node interface {
	Wire(ctx *request.Ctx) (any, error)
}

// includer is a builder that a when() gate or an authorize() check can drop.
type Includer interface {
	Included(ctx *request.Ctx) bool
}

// RawNode is an immutable wire node: kind, options, meta and an optional name.
// Options may still contain builders; they serialize parent first.
type RawNode struct {
	Kind    string
	Options map[string]any
	Name    string
	Meta    map[string]any
	gate    node.Visibility
}

// NewNode builds a node of a custom kind, for blocks the host registers on the client.
func NewNode(kind string, options map[string]any) *RawNode {
	return NewNamedNode(kind, options, "", nil)
}

// NewNamedNode creates a wire node with a name and metadata.
func NewNamedNode(kind string, options map[string]any, name string, meta map[string]any) *RawNode {
	if options == nil {
		options = map[string]any{}
	}
	if meta == nil {
		meta = map[string]any{}
	}

	return &RawNode{Kind: kind, Options: options, Name: name, Meta: meta}
}

// RenderNode materializes a node with its request services.
func RenderNode(ctx *request.Ctx, kind string, options map[string]any, name string, meta map[string]any) (any, error) {
	return NewNamedNode(kind, options, name, meta).Wire(ctx)
}

// When is the server-side existence gate: false drops the node from the wire.
func (n *RawNode) When(condition bool) *RawNode {
	clone := *n
	clone.gate.Set(condition)

	return &clone
}

// Included reports whether the node participates in the current request.
func (n *RawNode) Included(ctx *request.Ctx) bool { return n.gate.Open() }

// Wire implements Node.
func (n *RawNode) Wire(ctx *request.Ctx) (any, error) {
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

// ChildKeys names the wire options containing individual affix nodes.
var ChildKeys = []string{"prefix", "suffix"}

func filterChildLists(ctx *request.Ctx, options map[string]any) map[string]any {
	out := make(map[string]any, len(options))
	for key, value := range options {
		out[key] = value
	}
	for _, key := range schemas.ChildListKeys() {
		if list, ok := out[key]; ok {
			out[key] = IncludedList(ctx, list)
		}
	}
	for _, key := range ChildKeys {
		if child, ok := out[key]; ok && !Includes(ctx, child) {
			delete(out, key)
		}
	}

	return out
}

// includes reports whether a child survives its when() gate and authorize() check.
func Includes(ctx *request.Ctx, child any) bool {
	if child == nil {
		return false
	}
	if gated, ok := child.(Includer); ok {
		return gated.Included(ctx)
	}

	return true
}

// includedList keeps the included entries of any slice, as []any.
func IncludedList(ctx *request.Ctx, list any) []any {
	return node.IncludedList(ctx, list, Includes)
}

// asList turns any slice into []any; a nil or non-slice value is an empty list.
func AsList(list any) []any {
	return support.AsList(list)
}

// Materialize turns a tree of builders into plain JSON data, as the client receives it.
func Materialize(ctx *request.Ctx, value any) (any, error) {
	if ctx == nil {
		ctx = request.NewCtx(nil)
	}
	switch v := value.(type) {
	case nil:
		return nil, nil
	case Node:
		wired, err := v.Wire(ctx)
		if err != nil {
			return nil, err
		}

		return Materialize(ctx, wired)
	case map[string]any:
		return materializeMap(ctx, v)
	case schemas.Entries:
		out := make(schemas.Entries, len(v))
		for i, entry := range v {
			value, err := Materialize(ctx, entry.Value)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", entry.Key, err)
			}
			out[i] = schemas.Entry{Key: entry.Key, Value: value}
		}

		return out, nil
	case []any:
		return MaterializeList(ctx, v)
	case interface{ SchemaValue() any }:
		return Materialize(ctx, v.SchemaValue())
	case string, bool, int, int64, float64, json.Number:
		return v, nil
	}

	return materializeReflect(ctx, value)
}

func materializeMap(ctx *request.Ctx, in map[string]any) (map[string]any, error) {
	out := make(map[string]any, len(in))
	for key, item := range in {
		value, err := Materialize(ctx, item)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		out[key] = value
	}

	return out, nil
}

// MaterializeList serializes each node or value in the supplied list.
func MaterializeList(ctx *request.Ctx, in []any) ([]any, error) {
	out := make([]any, 0, len(in))
	for i, item := range in {
		value, err := Materialize(ctx, item)
		if err != nil {
			return nil, fmt.Errorf("[%d]: %w", i, err)
		}
		out = append(out, value)
	}

	return out, nil
}

// materializeReflect walks typed slices and maps (a []*ActionBuilder, a map[string]string),
// and passes any other value through for encoding/json.
func materializeReflect(ctx *request.Ctx, value any) (any, error) {
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		if rv.Kind() == reflect.Slice && rv.IsNil() {
			return []any{}, nil
		}

		return MaterializeList(ctx, AsList(value))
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

// nodeList is a stored child list back as nodes; anything else is dropped.
func NodeList(list any) []Node {
	out := []Node{}
	for _, item := range AsList(list) {
		if node, ok := item.(Node); ok {
			out = append(out, node)
		}
	}

	return out
}

// toAnyList is the panel boundary adapter for the shared support conversion.
func ToAnyList[T any](items []T) []any { return support.AnyList(items) }

// CopyMap returns a shallow copy of the supplied map.
func CopyMap(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for key, value := range in {
		out[key] = value
	}

	return out
}

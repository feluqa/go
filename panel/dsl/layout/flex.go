package layout

import (
	"go.feluqa.numerimondes.com/panel/dsl/node"
	"go.feluqa.numerimondes.com/schemas"
	"maps"
)

// Flex is a flex container with explicit direction and alignment.
type Flex[C any] struct {
	renderer Renderer[C]
	node.Meta[C, *Flex[C]]
	node.Gate[C, *Flex[C]]
	children []any
	opts     map[string]any
}

// NewFlex lays children out in a row (default) or a column.
func NewFlex[C any](renderer Renderer[C], children []any) *Flex[C] {
	f := &Flex[C]{renderer: renderer, children: children, opts: map[string]any{"direction": "row"}}
	f.Meta.Bind(f)
	f.Gate.Bind(f)

	return f
}

// Direction is "row" or "col".
func (f *Flex[C]) Direction(direction string) *Flex[C] {
	f.opts["direction"] = schemas.OneOf(direction, []string{"row", "col"}, "flex direction")

	return f
}

// Justify is start, center, end, between, around or evenly.
func (f *Flex[C]) Justify(justify string) *Flex[C] {
	f.opts["justify"] = schemas.OneOf(justify, []string{"start", "center", "end", "between", "around", "evenly"}, "flex justify")

	return f
}

// Align is start, center, end, stretch or baseline.
func (f *Flex[C]) Align(align string) *Flex[C] {
	f.opts["align"] = schemas.OneOf(align, []string{"start", "center", "end", "stretch", "baseline"}, "flex align")

	return f
}

// Gap is the 0-12 gap scale.
func (f *Flex[C]) Gap(gap int) *Flex[C] {
	f.opts["gap"] = schemas.ValidateGap(gap, "flex gap")

	return f
}

// Wrap lets the children wrap onto more lines.
func (f *Flex[C]) Wrap() *Flex[C] {
	f.opts["wrap"] = true

	return f
}

// Card renders the flex inside a card.
func (f *Flex[C]) Card() *Flex[C] {
	f.opts["variant"] = "card"

	return f
}

// Class adds CSS classes.
func (f *Flex[C]) Class(class string) *Flex[C] {
	f.opts["class"] = class

	return f
}

// ChildList returns the content children for page traversal.
func (f *Flex[C]) ChildList() []any { return f.children }

// Wire implements Node.
func (f *Flex[C]) Wire(ctx C) (any, error) {
	options := maps.Clone(f.opts)
	options["children"] = f.children

	return f.renderer.Render(ctx, "flex", options, "", f.ResolvedMeta(ctx))
}

// EditLists applies an edit to each mutable node list in traversal order.
func (f *Flex[C]) EditLists(fn func([]any) []any) { f.children = fn(f.children) }

// EditChildren applies an edit to the content children.
func (f *Flex[C]) EditChildren(fn func([]any) []any) { f.children = fn(f.children) }

// ReplaceChildren replaces each content child in place.
func (f *Flex[C]) ReplaceChildren(fn func(any) any) { node.ReplaceList(f.children, fn) }

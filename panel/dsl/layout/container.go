package layout

import (
	"fmt"
	"go.feluqa.numerimondes.com/panel/dsl/node"
	"go.feluqa.numerimondes.com/schemas"
	"maps"
)

// Container is a layout node: stack, row, grid, aside or collapsible.
type Container[C any] struct {
	renderer Renderer[C]
	node.Meta[C, *Container[C]]
	node.Gate[C, *Container[C]]
	kind     string
	children []any
	opts     map[string]any
}

// NewContainer creates a container with the given layout kind.
func NewContainer[C any](renderer Renderer[C], kind string, children []any) *Container[C] {
	c := &Container[C]{renderer: renderer, kind: kind, children: children, opts: map[string]any{}}
	c.Meta.Bind(c)
	c.Gate.Bind(c)

	return c
}

// NewGrid lays children out in columns.
func NewGrid[C any](renderer Renderer[C], cols schemas.Columns, children []any) *Container[C] {
	c := NewContainer(renderer, "grid", children)
	if cols != nil {
		c.opts["cols"] = schemas.ValidateColumns(cols, "grid cols")
	}
	return c
}

// NewCollapsible builds a collapsible container with a title.
func NewCollapsible[C any](renderer Renderer[C], label string, children []any) *Container[C] {
	c := NewContainer(renderer, "collapsible", children)
	c.opts["label"], c.opts["collapsed"] = label, false
	return c
}

// Collapsed starts a collapsible closed.
func (c *Container[C]) Collapsed(collapsed ...bool) *Container[C] {
	c.only("Collapsed", "collapsible")
	c.opts["collapsed"] = node.Enabled(collapsed)

	return c
}

// Gap is the 0-12 gap scale of a stack, row or grid.
func (c *Container[C]) Gap(gap int) *Container[C] {
	c.only("Gap", "stack", "row", "grid")
	c.opts["gap"] = schemas.ValidateGap(gap, c.kind+" gap")

	return c
}

// Class adds CSS classes to the container.
func (c *Container[C]) Class(class string) *Container[C] {
	c.opts["class"] = class

	return c
}

// ColSpan is the container's span inside a parent grid.
func (c *Container[C]) ColSpan(span schemas.Columns) *Container[C] {
	c.opts["colSpan"] = schemas.ValidateColumns(span, "colSpan")

	return c
}

// ColStart is the container's start column inside a parent grid.
func (c *Container[C]) ColStart(start schemas.Columns) *Container[C] {
	c.opts["colStart"] = schemas.ValidateColumns(start, "colStart")

	return c
}

func (c *Container[C]) only(method string, kinds ...string) {
	for _, kind := range kinds {
		if kind == c.kind {
			return
		}
	}
	panic(fmt.Sprintf("panel: %s() is not available on %s", method, c.kind))
}

// Wire implements Node.
func (c *Container[C]) Wire(ctx C) (any, error) {
	options := maps.Clone(c.opts)
	options["children"] = c.children

	return c.renderer.Render(ctx, c.kind, options, "", c.ResolvedMeta(ctx))
}

// ChildList exposes the children to the tree walk.
func (c *Container[C]) ChildList() []any { return c.children }

// EditLists applies an edit to each mutable node list in traversal order.
func (c *Container[C]) EditLists(fn func([]any) []any) { c.children = fn(c.children) }

// EditChildren applies an edit to the content children.
func (c *Container[C]) EditChildren(fn func([]any) []any) { c.children = fn(c.children) }

// ReplaceChildren replaces each content child in place.
func (c *Container[C]) ReplaceChildren(fn func(any) any) { node.ReplaceList(c.children, fn) }

// Kind reports the container kind.
func (c *Container[C]) Kind() string { return c.kind }

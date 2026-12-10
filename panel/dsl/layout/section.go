package layout

import (
	"go.feluqa.numerimondes.com/panel/dsl/node"
	"go.feluqa.numerimondes.com/schemas"
	"maps"
)

// Section is a card section: title, description, icon, aside, actions, link.
type Section[C, A any] struct {
	renderer Renderer[C]
	node.Meta[C, *Section[C, A]]
	node.Gate[C, *Section[C, A]]
	children []any
	opts     map[string]any
	actions  []any
	newTab   bool
}

// NewSection makes a card around its children.
func NewSection[C, A any](renderer Renderer[C], children []any) *Section[C, A] {
	sec := &Section[C, A]{renderer: renderer, children: children, opts: map[string]any{}}
	sec.Meta.Bind(sec)
	sec.Gate.Bind(sec)

	return sec
}

func (s *Section[C, A]) set(key string, value any) *Section[C, A] {
	s.opts[key] = value

	return s
}

// Title is the section heading.
func (s *Section[C, A]) Title(title string) *Section[C, A] { return s.set("title", title) }

// Description is muted text under the title.
func (s *Section[C, A]) Description(text string) *Section[C, A] { return s.set("description", text) }

// Icon beside the title, left (default) or right.
func (s *Section[C, A]) Icon(name string, position ...string) *Section[C, A] {
	return s.set("icon", schemas.IconValue(name, position))
}

// Aside is a display node beside the section body.
func (s *Section[C, A]) Aside(node any) *Section[C, A] { return s.set("aside", node) }

// Collapsible adds a chevron toggle.
func (s *Section[C, A]) Collapsible(collapsible ...bool) *Section[C, A] {
	return s.set("collapsible", node.Enabled(collapsible))
}

// Collapsed starts the section closed.
func (s *Section[C, A]) Collapsed(collapsed ...bool) *Section[C, A] {
	return s.set("collapsed", node.Enabled(collapsed))
}

// Columns lays the body out in a grid.
func (s *Section[C, A]) Columns(columns schemas.Columns) *Section[C, A] {
	return s.set("columns", schemas.ValidateColumns(columns, "section columns"))
}

// Actions are buttons in the section header.
func (s *Section[C, A]) Actions(actions ...A) *Section[C, A] {
	s.actions = s.actions[:0]
	for _, action := range actions {
		s.actions = append(s.actions, action)
	}

	return s
}

// URL makes the title a link.
func (s *Section[C, A]) URL(url string) *Section[C, A] {
	if url == "" {
		panic("panel: section URL must be a non-empty string")
	}

	return s.set("url", url)
}

// OpenURLInNewTab opens URL in a new tab.
func (s *Section[C, A]) OpenURLInNewTab(newTab ...bool) *Section[C, A] {
	s.newTab = node.Enabled(newTab)

	return s
}

// Variant is "card" (default) or "plain".
func (s *Section[C, A]) Variant(variant string) *Section[C, A] {
	return s.set("variant", schemas.OneOf(variant, []string{"card", "plain"}, "section variant"))
}

// Class adds CSS classes.
func (s *Section[C, A]) Class(class string) *Section[C, A] { return s.set("class", class) }

// ColSpan is the section's span inside a parent grid.
func (s *Section[C, A]) ColSpan(span schemas.Columns) *Section[C, A] {
	return s.set("colSpan", schemas.ValidateColumns(span, "colSpan"))
}

// ColStart is the section's start column inside a parent grid.
func (s *Section[C, A]) ColStart(start schemas.Columns) *Section[C, A] {
	return s.set("colStart", schemas.ValidateColumns(start, "colStart"))
}

// ChildList returns the content children for page traversal.
func (s *Section[C, A]) ChildList() []any { return s.children }

// Wire implements Node.
func (s *Section[C, A]) Wire(ctx C) (any, error) {
	options := maps.Clone(s.opts)
	if _, ok := options["url"]; ok && s.newTab {
		options["newTab"] = true
	}
	if actions := node.IncludedList(ctx, s.actions, s.renderer.Include); len(actions) > 0 {
		options["actions"] = actions
	}
	options["children"] = s.children

	return s.renderer.Render(ctx, "section", options, "", s.ResolvedMeta(ctx))
}

// EditChildren applies an edit to the content children.
func (s *Section[C, A]) EditChildren(fn func([]any) []any) { s.children = fn(s.children) }

// EditLists applies an edit to each mutable node list in traversal order.
func (s *Section[C, A]) EditLists(fn func([]any) []any) {
	s.children = fn(s.children)
	s.actions = fn(s.actions)
}

// ReplaceChildren replaces each content child in place.
func (s *Section[C, A]) ReplaceChildren(fn func(any) any) { node.ReplaceList(s.children, fn) }

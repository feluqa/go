package panel

import (
	"fmt"
	"go.feluqa.numerimondes.com/panel/dsl/layout"
	"go.feluqa.numerimondes.com/panel/internal/modify"
	"slices"
	"strings"
)

// View is one request's page tree as a page edit sees it (Page.EditView).
// Lookups name a node by its key: Section, Node and the tabs block's Name by
// the key a package gave it (Key, Tabs.Name), Field, Action, Form and Table
// by their name. Positions such as "the second section" are not addressable.
type View struct {
	page   *Page
	ctx    *Ctx
	root   any
	header []any
	err    error
}

// Node is the node with key: a Key on a section, container, widget or
// action, or a tabs block's Name.
func (v *View) Node(key string) *Spot { return v.spot(kindNode, key) }

// Section is the section with key.
func (v *View) Section(key string) *Spot { return v.spot(kindSection, key) }

// Field is the field named name, at any depth; two fields of that name (in
// two forms) fail: narrow with In.
func (v *View) Field(name string) *Spot { return v.spot(kindField, name) }

// Action is the button named name, also inside a table or a section header.
func (v *View) Action(name string) *Spot { return v.spot(kindAction, name) }

// Tab is the tab named name (TabSpec.Name) in any tabs block.
func (v *View) Tab(name string) *TabEdit { return &TabEdit{v: v, name: name} }

// Prepend puts nodes above the page's content.
func (v *View) Prepend(nodes ...Node) { v.root = stackWith(v.root, toAnyList(nodes), true) }

// Append puts nodes below the page's content.
func (v *View) Append(nodes ...Node) { v.root = stackWith(v.root, toAnyList(nodes), false) }

// Wrap replaces the page's content with fn(content).
func (v *View) Wrap(fn func(content Node) Node) {
	content, _ := v.root.(Node)
	v.root = fn(content)
}

// Header is the page's header actions.
func (v *View) Header() *List[Node] {
	return nodeEntries(v, "header action", func() ([]any, func([]any), bool) {
		return v.header, func(items []any) { v.header = items }, true
	})
}

// nodeEntries is a List of nodes over a stored []any.
func nodeEntries(v *View, what string, access func() ([]any, func([]any), bool)) *List[Node] {
	return &List[Node]{v: v, what: what, name: entryName, access: func() ([]Node, func([]Node), bool) {
		items, set, ok := access()
		if !ok {
			return nil, nil, false
		}

		return nodeList(items), func(nodes []Node) { set(toAnyList(nodes)) }, true
	}}
}

func (v *View) spot(kind, key string) *Spot {
	return &Spot{v: v, sel: selector{kind: kind, key: key}}
}

// fail keeps the first edit error; the request fails with it.
func (v *View) fail(format string, args ...any) {
	if v.err == nil {
		v.err = fmt.Errorf(format, args...)
	}
}

// Spot is a node a page edit found by key; each change finds it again.
type Spot struct {
	v        *View
	sel      selector
	within   *Spot
	optional bool
}

// Optional makes a missing node a no-op instead of an error, for a node the
// page shows only sometimes (a section only some records have).
func (s *Spot) Optional() *Spot {
	s.optional = true

	return s
}

// Scope is a found node a lookup can be narrowed to: a Spot, a FormEdit, a TableEdit.
type Scope interface{ asSpot() *Spot }

func (s *Spot) asSpot() *Spot { return s }

// In narrows the lookup to inside parent, e.g. v.Field("email").In(v.Form("customer")).
func (s *Spot) In(parent Scope) *Spot {
	s.within = parent.asSpot()

	return s
}

// Before inserts nodes before the node, in its parent.
func (s *Spot) Before(nodes ...Node) {
	s.edit(func(list []any, i int) []any { return slices.Insert(list, i, toAnyList(nodes)...) })
}

// After inserts nodes after the node, in its parent.
func (s *Spot) After(nodes ...Node) {
	s.edit(func(list []any, i int) []any { return slices.Insert(list, i+1, toAnyList(nodes)...) })
}

// Replace puts node in the node's place; the replaced node's forms, tables and
// actions stop answering.
func (s *Spot) Replace(node Node) {
	s.edit(func(list []any, i int) []any {
		closeTree(list[i])
		list[i] = node

		return list
	})
}

// Remove takes the node out; its forms, tables and actions stop answering,
// so a removed button cannot be called either. A field of a typed form's input
// (FormFor) cannot be taken out: the form would save its zero value.
func (s *Spot) Remove() {
	s.edit(func(list []any, i int) []any {
		closeTree(list[i])

		return slices.Delete(list, i, i+1)
	})
}

// Wrap puts fn(node) in the node's place, e.g. a section around a field.
func (s *Spot) Wrap(fn func(n Node) Node) {
	s.edit(func(list []any, i int) []any {
		node, _ := list[i].(Node)
		list[i] = fn(node)

		return list
	})
}

// Prepend puts nodes first inside the node (a section, container, form…).
func (s *Spot) Prepend(nodes ...Node) { s.intoChildren(toAnyList(nodes), true) }

// Append puts nodes last inside the node (a section, container, form…).
func (s *Spot) Append(nodes ...Node) { s.intoChildren(toAnyList(nodes), false) }

func (s *Spot) intoChildren(nodes []any, first bool) {
	m, ok := s.find()
	if !ok {
		return
	}
	holder, ok := m.Node.(childHolder)
	if !ok {
		s.v.fail("%s %q holds no children to add to", s.sel.kind, s.sel.key)

		return
	}
	holder.EditChildren(func(children []any) []any {
		if first {
			return append(slices.Clone(nodes), children...)
		}

		return append(children, nodes...)
	})
}

func (s *Spot) edit(fn func(list []any, i int) []any) {
	if m, ok := s.find(); ok {
		m.Apply(fn)
	}
}

// find is the one node the spot names, failing the view on none or several.
func (s *Spot) find() (modify.Match, bool) {
	scope := any(&rootList{v: s.v})
	if s.within != nil {
		parent, ok := s.within.find()
		if !ok {
			return modify.Match{}, false
		}
		scope = parent.Node
	}
	found := editTree(s.v.ctx).FindAll(scope, s.sel.match)
	switch {
	case len(found) == 1:
		return found[0], true
	case len(found) > 1:
		s.v.fail("%d nodes match %s %q: narrow the lookup with In", len(found), s.sel.kind, s.sel.key)
	case !s.optional:
		s.v.fail("no %s %q; %ss here: %s", s.sel.kind, s.sel.key, s.sel.kind, strings.Join(s.v.keys(s.sel.kind), ", "))
	}

	return modify.Match{}, false
}

// keys are the names of kind on the page, for an error message.
func (v *View) keys(kind string) []string {
	names := []string{}
	editTree(v.ctx).Walk(&rootList{v: v}, func(_ modify.EditLists, _ int, list []any) {
		for _, item := range list {
			if name := (selector{kind: kind}).name(item); name != "" && !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	})
	slices.Sort(names)
	if len(names) == 0 {
		return []string{"none"}
	}

	return names
}

// TabEdit is a tab a page edit found by name.
type TabEdit struct {
	v        *View
	name     string
	optional bool
}

// Optional makes a missing tab a no-op instead of an error.
func (t *TabEdit) Optional() *TabEdit {
	t.optional = true

	return t
}

// Prepend puts nodes first in the tab's content.
func (t *TabEdit) Prepend(nodes ...Node) { t.content(toAnyList(nodes), true) }

// Append puts nodes last in the tab's content.
func (t *TabEdit) Append(nodes ...Node) { t.content(toAnyList(nodes), false) }

// Before inserts tabs before this one.
func (t *TabEdit) Before(tabs ...*layout.TabSpec[Node]) {
	t.edit(func(b *layout.Tabs[*Ctx, Node], i int) { b.Insert(i, tabs...) })
}

// After inserts tabs after this one.
func (t *TabEdit) After(tabs ...*layout.TabSpec[Node]) {
	t.edit(func(b *layout.Tabs[*Ctx, Node], i int) { b.Insert(i+1, tabs...) })
}

// Remove takes the tab out with its content.
func (t *TabEdit) Remove() {
	t.edit(func(b *layout.Tabs[*Ctx, Node], i int) {
		for _, child := range b.Items()[i].Content() {
			closeTree(child)
		}
		b.Remove(i)
	})
}

func (t *TabEdit) content(nodes []any, first bool) {
	t.edit(func(b *layout.Tabs[*Ctx, Node], i int) {
		tab := b.Items()[i]
		children := tab.Content()
		if first {
			children = append(slices.Clone(nodes), children...)
		} else {
			children = append(children, nodes...)
		}
		tab.SetContent(children)
	})
}

func (t *TabEdit) edit(fn func(block *layout.Tabs[*Ctx, Node], i int)) {
	type hit struct {
		block *layout.Tabs[*Ctx, Node]
		i     int
	}
	hits := []hit{}
	editTree(t.v.ctx).Walk(&rootList{v: t.v}, func(_ modify.EditLists, _ int, list []any) {
		for _, item := range list {
			if block, ok := item.(*layout.Tabs[*Ctx, Node]); ok {
				for i, tab := range block.Items() {
					if tab.Named() == t.name {
						hits = append(hits, hit{block, i})
					}
				}
			}
		}
	})
	switch {
	case len(hits) == 1:
		fn(hits[0].block, hits[0].i)
	case len(hits) > 1:
		t.v.fail("%d tabs are named %q", len(hits), t.name)
	case !t.optional:
		t.v.fail("no tab %q", t.name)
	}
}

// List is an ordered list of named entries a page edit changes by key: the
// page's header actions, a table's columns, filters and actions.
type List[T any] struct {
	v    *View
	what string
	// access is the list and its setter; false when its owner is missing.
	access func() ([]T, func([]T), bool)
	name   func(T) string
}

// Prepend puts entries first.
func (l *List[T]) Prepend(entries ...T) {
	if items, set, ok := l.access(); ok {
		set(append(slices.Clone(entries), items...))
	}
}

// Append puts entries last.
func (l *List[T]) Append(entries ...T) {
	if items, set, ok := l.access(); ok {
		set(append(items, entries...))
	}
}

// Before inserts entries before the entry named key.
func (l *List[T]) Before(key string, entries ...T) {
	l.at(key, func(list []T, i int) []T { return slices.Insert(list, i, entries...) })
}

// After inserts entries after the entry named key.
func (l *List[T]) After(key string, entries ...T) {
	l.at(key, func(list []T, i int) []T { return slices.Insert(list, i+1, entries...) })
}

// Replace puts entry in place of the entry named key.
func (l *List[T]) Replace(key string, entry T) {
	l.at(key, func(list []T, i int) []T {
		closeTree(list[i])
		list[i] = entry

		return list
	})
}

// Remove takes out the entry named key; a removed action cannot be called.
func (l *List[T]) Remove(key string) {
	l.at(key, func(list []T, i int) []T {
		closeTree(list[i])

		return slices.Delete(list, i, i+1)
	})
}

func (l *List[T]) at(key string, fn func(list []T, i int) []T) {
	items, set, ok := l.access()
	if !ok {
		return
	}
	names := []string{}
	for i, item := range items {
		name := l.name(item)
		if name == key {
			set(fn(items, i))

			return
		}
		if name != "" {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		names = []string{"none"}
	}
	l.v.fail("no %s %q; %ss here: %s", l.what, key, l.what, strings.Join(names, ", "))
}

// entryName is a list entry's key: an action's name, else its Key.
func entryName(item Node) string {
	if action, ok := item.(*ActionBuilder); ok && action.name != "" {
		return action.name
	}

	return nodeKey(item)
}

// stackWith adds nodes to the page's root: into it when it is a stack, else
// in a new stack around it.
func stackWith(root any, nodes []any, first bool) any {
	if c, ok := root.(*layout.Container[*Ctx]); ok && c.Kind() == "stack" {
		if first {
			c.EditChildren(func(children []any) []any { return append(slices.Clone(nodes), children...) })
		} else {
			c.EditChildren(func(children []any) []any { return append(children, nodes...) })
		}

		return c
	}
	children := []any{}
	if root != nil {
		children = append(children, root)
	}
	if first {
		children = append(slices.Clone(nodes), children...)
	} else {
		children = append(children, nodes...)
	}

	return layout.NewContainer(layoutRenderer, "stack", children).Gap(6)
}

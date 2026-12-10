package page

import (
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/internal/modify"

	"slices"
	"strings"
)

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
func (s *Spot) Before(nodes ...wire.Node) {
	s.edit(func(list []any, i int) []any { return slices.Insert(list, i, wire.ToAnyList(nodes)...) })
}

// After inserts nodes after the node, in its parent.
func (s *Spot) After(nodes ...wire.Node) {
	s.edit(func(list []any, i int) []any { return slices.Insert(list, i+1, wire.ToAnyList(nodes)...) })
}

// Replace puts node in the node's place; the replaced node's forms, tables and
// actions stop answering.
func (s *Spot) Replace(node wire.Node) {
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
func (s *Spot) Wrap(fn func(n wire.Node) wire.Node) {
	s.edit(func(list []any, i int) []any {
		node, _ := list[i].(wire.Node)
		list[i] = fn(node)

		return list
	})
}

// Prepend puts nodes first inside the node (a section, container, form…).
func (s *Spot) Prepend(nodes ...wire.Node) { s.intoChildren(wire.ToAnyList(nodes), true) }

// Append puts nodes last inside the node (a section, container, form…).
func (s *Spot) Append(nodes ...wire.Node) { s.intoChildren(wire.ToAnyList(nodes), false) }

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
	found := editTree(s.v.Ctx).FindAll(scope, s.sel.match)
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
	editTree(v.Ctx).Walk(&rootList{v: v}, func(_ modify.EditLists, _ int, list []any) {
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

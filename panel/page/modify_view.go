package page

import (
	"fmt"

	"go.feluqa.numerimondes.com/panel/dsl/wire"

	"go.feluqa.numerimondes.com/panel/request"
)

// View is one request's page tree as a page edit sees it (Page.EditView).
// Lookups name a node by its key: Section, Node and the tabs block's Name by
// the key a package gave it (Key, Tabs.Name), Field, Action, Form and Table
// by their name. Positions such as "the second section" are not addressable.
type View struct {
	Ctx         *request.Ctx
	Root        any
	HeaderNodes []any
	Err         error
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
func (v *View) Prepend(nodes ...wire.Node) { v.Root = stackWith(v.Root, wire.ToAnyList(nodes), true) }

// Append puts nodes below the page's content.
func (v *View) Append(nodes ...wire.Node) { v.Root = stackWith(v.Root, wire.ToAnyList(nodes), false) }

// Wrap replaces the page's content with fn(content).
func (v *View) Wrap(fn func(content wire.Node) wire.Node) {
	content, _ := v.Root.(wire.Node)
	v.Root = fn(content)
}

// Header is the page's header actions.
func (v *View) Header() *List[wire.Node] {
	return nodeEntries(v, "header action", func() ([]any, func([]any), bool) {
		return v.HeaderNodes, func(items []any) { v.HeaderNodes = items }, true
	})
}

// nodeEntries is a List of nodes over a stored []any.
func nodeEntries(v *View, what string, access func() ([]any, func([]any), bool)) *List[wire.Node] {
	return &List[wire.Node]{v: v, what: what, name: entryName, access: func() ([]wire.Node, func([]wire.Node), bool) {
		items, set, ok := access()
		if !ok {
			return nil, nil, false
		}

		return wire.NodeList(items), func(nodes []wire.Node) { set(wire.ToAnyList(nodes)) }, true
	}}
}

func (v *View) spot(kind, key string) *Spot {
	return &Spot{v: v, sel: selector{kind: kind, key: key}}
}

// fail keeps the first edit error; the request fails with it.
func (v *View) fail(format string, args ...any) {
	if v.Err == nil {
		v.Err = fmt.Errorf(format, args...)
	}
}

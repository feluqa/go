package panel

import (
	"go.feluqa.numerimondes.com/panel/dsl/layout"
	"go.feluqa.numerimondes.com/panel/internal/modify"
	"go.feluqa.numerimondes.com/schemas"
)

/* The child lists a page edit can change. listOwner is the writable twin of
walk.go's children(): each builder hands its lists to fn and keeps what fn
returns, so an edit inserts or removes in place. */

// Lookup kinds beside the registry kinds (kindForm, kindTable, kindAction).
const (
	kindNode    = "node"
	kindSection = "section"
	kindField   = "field"
)

// listOwner is a builder whose child lists a page edit may change, always in
// the same order, so the n-th list stays the n-th between a find and its edit.
type listOwner interface {
	EditLists(fn func(list []any) []any)
}

// childHolder is a builder with one list of content children (Spot.Append).
type childHolder interface {
	EditChildren(fn func(list []any) []any)
}

// editKeyed is a builder a page edit can find by Key.
type editKeyed interface{ EditKey() string }

// gateCloser is a builder a removal closes, so its endpoints 404.
type gateCloser interface{ CloseGate() }

// selector names what a lookup finds: a kind and its key.
type selector struct{ kind, key string }

func (sel selector) match(item any) bool {
	return sel.key != "" && sel.name(item) == sel.key
}

// name is item's key for the selector's kind, "" when item is not of it.
func (sel selector) name(item any) string {
	switch sel.kind {
	case kindNode:
		return nodeKey(item)
	case kindSection:
		if s, ok := item.(*layout.Section[*Ctx, *ActionBuilder]); ok {
			return s.EditKey()
		}
	case kindField:
		if f, ok := item.(Field); ok {
			return f.FieldName()
		}
	case kindAction:
		if a, ok := item.(*ActionBuilder); ok {
			return a.name
		}
	case kindForm:
		if f, ok := item.(*FormBuilder); ok {
			return f.name
		}
	case kindTable:
		if t, ok := item.(*TableBuilder); ok {
			return t.Name()
		}
	}

	return ""
}

// nodeKey is a node's Key, or a tabs block's Name.
func nodeKey(item any) string {
	if k, ok := item.(editKeyed); ok {
		return k.EditKey()
	}

	return ""
}

func editTree(ctx *Ctx) modify.Tree {
	tree := modify.Tree{Lists: func(node any) modify.EditLists {
		if owner := ownerOf(node); owner != nil {
			return owner.EditLists
		}
		return nil
	}}
	if ctx != nil {
		tree.Include = func(node any) bool { return includes(ctx, node) }
	}
	return tree
}

func ownerOf(node any) listOwner {
	if f, ok := node.(Field); ok {
		return f.core()
	}
	owner, _ := node.(listOwner)

	return owner
}

// closeTree closes node and everything under it: a removed form, table or
// action answers 404, as if it had never been on the page.
func closeTree(node any) {
	closeOne(node)
	editTree(nil).Walk(node, func(_ modify.EditLists, _ int, list []any) {
		for _, child := range list {
			closeOne(child)
		}
	})
}

func closeOne(node any) {
	if c, ok := node.(gateCloser); ok {
		c.CloseGate()
	}
}

// rootList is the page's root as a list of one, so a lookup can find the root
// itself and an edit can put nodes beside it.
type rootList struct{ v *View }

// EditLists applies an edit to each mutable node list in traversal order.
func (r *rootList) EditLists(fn func([]any) []any) {
	list := []any{}
	if r.v.root != nil {
		list = append(list, r.v.root)
	}
	r.v.root = oneNode(fn(list))
}

// oneNode is list as one node: its only entry, or a stack of them.
func oneNode(list []any) any {
	if len(list) == 1 {
		return list[0]
	}

	return layout.NewContainer(layoutRenderer, "stack", list).Gap(6)
}

// EditLists applies an edit to each mutable node list in traversal order.
func (f *FormBuilder) EditLists(fn func([]any) []any) { f.children = fn(f.children) }

// EditChildren applies an edit to the content children.
func (f *FormBuilder) EditChildren(fn func([]any) []any) {
	f.children = fn(f.children)
}

// EditLists applies an edit to each mutable node list in traversal order.
func (n *RawNode) EditLists(fn func([]any) []any) {
	for _, key := range append(schemas.ChildListKeys(), actionListKeys...) {
		if _, ok := n.Options[key]; ok {
			n.Options[key] = fn(asList(n.Options[key]))
		}
	}
}

// EditChildren applies an edit to the content children.
func (n *RawNode) EditChildren(fn func([]any) []any) {
	n.Options["children"] = fn(asList(n.Options["children"]))
}

// CloseGate removes the node from subsequent rendering and endpoint lookup.
func (n *RawNode) CloseGate() { n.gate.Set(false) }

// EditLists applies an edit to each mutable node list in traversal order.
func (c *fieldCore) EditLists(fn func([]any) []any) {
	for _, key := range schemas.ChildListKeys() {
		if _, ok := c.Opts[key]; ok {
			c.Opts[key] = fn(asList(c.Opts[key]))
		}
	}
}

// CloseGate removes the node from subsequent rendering and endpoint lookup.
func (c *fieldCore) CloseGate() { c.gate.Set(false) }

// EditLists applies an edit to each mutable node list in traversal order.
func (t *TableBuilder) EditLists(fn func([]any) []any) {
	opts := t.Options()
	for _, key := range []string{"headerActions", "rowActions", "bulkActions"} {
		if _, ok := opts[key]; ok {
			opts[key] = fn(asList(opts[key]))
		}
	}
}

// EditLists applies an edit to each mutable node list in traversal order.
func (a *ActionBuilder) EditLists(fn func([]any) []any) {
	if body := a.ModalBody(); body != nil {
		a.spec["body"] = oneNode(fn([]any{body}))
	}
}

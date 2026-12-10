package page

import (
	actionview "go.feluqa.numerimondes.com/panel/dsl/actions"
	formsview "go.feluqa.numerimondes.com/panel/dsl/forms"
	"go.feluqa.numerimondes.com/panel/dsl/layout"
	tableview "go.feluqa.numerimondes.com/panel/dsl/tables"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/internal/modify"
	"go.feluqa.numerimondes.com/panel/request"
)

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
		if s, ok := item.(*layout.Section[*request.Ctx, *actionview.ActionBuilder]); ok {
			return s.EditKey()
		}
	case kindField:
		if f, ok := item.(formsview.Field); ok {
			return f.FieldName()
		}
	case kindAction:
		if a, ok := item.(*actionview.ActionBuilder); ok {
			return a.Name()
		}
	case kindForm:
		if f, ok := item.(*formsview.FormBuilder); ok {
			return f.Name()
		}
	case kindTable:
		if t, ok := item.(*tableview.TableBuilder); ok {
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

func editTree(ctx *request.Ctx) modify.Tree {
	tree := modify.Tree{Lists: func(node any) modify.EditLists {
		if owner := ownerOf(node); owner != nil {
			return owner.EditLists
		}
		return nil
	}}
	if ctx != nil {
		tree.Include = func(node any) bool { return wire.Includes(ctx, node) }
	}
	return tree
}

func ownerOf(node any) listOwner {
	if f, ok := node.(formsview.Field); ok {
		return f.CoreState()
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
	if r.v.Root != nil {
		list = append(list, r.v.Root)
	}
	r.v.Root = layout.OneNode(wire.LayoutRenderer, fn(list))
}

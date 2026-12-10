package panel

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
	editLists(fn func(list []any) []any)
}

// childHolder is a builder with one list of content children (Spot.Append).
type childHolder interface {
	editChildren(fn func(list []any) []any)
}

// editKeyed is a builder a page edit can find by Key.
type editKeyed interface{ editKey() string }

// gateCloser is a builder a removal closes, so its endpoints 404.
type gateCloser interface{ closeGate() }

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
		if s, ok := item.(*Section); ok {
			return s.key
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
	if t, ok := item.(*Tabs); ok && t.name != "" && t.key == "" {
		return t.name
	}
	if k, ok := item.(editKeyed); ok {
		return k.editKey()
	}

	return ""
}

// match is one found node: its owner, which of the owner's lists, its index.
type match struct {
	owner listOwner
	slot  int
	index int
	node  any
}

// apply runs fn on the node's list again and keeps the result.
func (m match) apply(fn func(list []any, i int) []any) {
	slot := 0
	m.owner.editLists(func(list []any) []any {
		slot++
		if slot != m.slot || m.index >= len(list) {
			return list
		}

		return fn(list, m.index)
	})
}

// findAll is every included node under scope that pred accepts.
func findAll(ctx *Ctx, scope any, pred func(any) bool) []match {
	out := []match{}
	walkLists(ctx, scope, func(owner listOwner, slot int, list []any) {
		for i, item := range list {
			if includes(ctx, item) && pred(item) {
				out = append(out, match{owner: owner, slot: slot, index: i, node: item})
			}
		}
	})

	return out
}

// walkLists visits every child list under node, depth first; with a ctx it
// skips what a when() gate dropped.
func walkLists(ctx *Ctx, node any, visit func(owner listOwner, slot int, list []any)) {
	owner := ownerOf(node)
	if owner == nil {
		return
	}
	slot := 0
	owner.editLists(func(list []any) []any {
		slot++
		visit(owner, slot, list)
		for _, child := range list {
			if ctx == nil || includes(ctx, child) {
				walkLists(ctx, child, visit)
			}
		}

		return list
	})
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
	walkLists(nil, node, func(_ listOwner, _ int, list []any) {
		for _, child := range list {
			closeOne(child)
		}
	})
}

func closeOne(node any) {
	if c, ok := node.(gateCloser); ok {
		c.closeGate()
	}
}

// rootList is the page's root as a list of one, so a lookup can find the root
// itself and an edit can put nodes beside it.
type rootList struct{ v *View }

func (r *rootList) editLists(fn func([]any) []any) {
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

	return newContainer("stack", list).Gap(6)
}

func (c *Container) editLists(fn func([]any) []any)    { c.children = fn(c.children) }
func (c *Container) editChildren(fn func([]any) []any) { c.children = fn(c.children) }
func (f *Flex) editLists(fn func([]any) []any)         { f.children = fn(f.children) }
func (f *Flex) editChildren(fn func([]any) []any)      { f.children = fn(f.children) }
func (f *FormBuilder) editLists(fn func([]any) []any)  { f.children = fn(f.children) }
func (f *FormBuilder) editChildren(fn func([]any) []any) {
	f.children = fn(f.children)
}
func (s *Section) editChildren(fn func([]any) []any) { s.children = fn(s.children) }

func (s *Section) editLists(fn func([]any) []any) {
	s.children = fn(s.children)
	s.actions = fn(s.actions)
}

func (t *Tabs) editLists(fn func([]any) []any) {
	for _, tab := range t.tabs {
		list := fn(t.tabBodyList(tab))
		if tab.body != nil && len(list) == 1 {
			tab.body = list[0]

			continue
		}
		if tab.body != nil || len(list) > 0 {
			tab.hasChildren = true
		}
		tab.body, tab.children = nil, list
	}
}

// tabBodyList is a tab's content as a list: its Body alone, or its Children.
func (t *Tabs) tabBodyList(tab *TabSpec) []any {
	if tab.body != nil {
		return []any{tab.body}
	}

	return tab.children
}

func (n *RawNode) editLists(fn func([]any) []any) {
	for _, key := range append(append([]string{}, childListKeys...), actionListKeys...) {
		if _, ok := n.Options[key]; ok {
			n.Options[key] = fn(asList(n.Options[key]))
		}
	}
}

func (n *RawNode) editChildren(fn func([]any) []any) {
	n.Options["children"] = fn(asList(n.Options["children"]))
}

func (n *RawNode) closeGate() { n.gate.set(false) }

func (c *fieldCore) editLists(fn func([]any) []any) {
	for _, key := range childListKeys {
		if _, ok := c.Opts[key]; ok {
			c.Opts[key] = fn(asList(c.Opts[key]))
		}
	}
}

func (c *fieldCore) closeGate() { c.gate.set(false) }

func (t *TableBuilder) editLists(fn func([]any) []any) {
	opts := t.Options()
	for _, key := range []string{"headerActions", "rowActions", "bulkActions"} {
		if _, ok := opts[key]; ok {
			opts[key] = fn(asList(opts[key]))
		}
	}
}

func (a *ActionBuilder) editLists(fn func([]any) []any) {
	if body := a.ModalBody(); body != nil {
		a.spec["body"] = oneNode(fn([]any{body}))
	}
}

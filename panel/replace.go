package panel

/* ReplaceFields swaps fields anywhere in a node tree: inside layouts, tabs
and container fields (a repeater's row fields). The host's field adjusters
(a cms field type's editor) may return a new field rather than change it. */

// childReplacer is a builder whose children can be swapped in place.
type childReplacer interface {
	replaceChildren(fn func(any) any)
}

// ReplaceFields is nodes with each field replaced by fn(field), at any
// depth; containers are changed in place. fn sees a container field after its
// children were replaced.
func ReplaceFields[N any](nodes []N, fn func(Field) Field) []N {
	out := make([]N, len(nodes))
	for i, n := range nodes {
		replaced, ok := replaceNode(n, fn).(N)
		if !ok {
			replaced = n
		}
		out[i] = replaced
	}

	return out
}

func replaceNode(node any, fn func(Field) Field) any {
	if r, ok := node.(childReplacer); ok {
		r.replaceChildren(func(child any) any { return replaceNode(child, fn) })
	}
	if f, ok := node.(Field); ok {
		if next := fn(f); next != nil {
			return next
		}
	}

	return node
}

func replaceList(list []any, fn func(any) any) {
	for i, child := range list {
		list[i] = fn(child)
	}
}

func (c *fieldCore) replaceChildren(fn func(any) any) {
	for _, key := range childListKeys {
		if _, ok := c.opts[key]; !ok {
			continue
		}
		list := asList(c.opts[key])
		replaceList(list, fn)
		c.opts[key] = list
	}
}

func (f *FormBuilder) replaceChildren(fn func(any) any) { replaceList(f.children, fn) }
func (c *Container) replaceChildren(fn func(any) any)   { replaceList(c.children, fn) }
func (f *Flex) replaceChildren(fn func(any) any)        { replaceList(f.children, fn) }
func (s *Section) replaceChildren(fn func(any) any)     { replaceList(s.children, fn) }

func (t *Tabs) replaceChildren(fn func(any) any) {
	for _, tab := range t.tabs {
		if tab.body != nil {
			tab.body = fn(tab.body)
		}
		replaceList(tab.children, fn)
	}
}

func (n *RawNode) replaceChildren(fn func(any) any) {
	for _, key := range childListKeys {
		if _, ok := n.Options[key]; !ok {
			continue
		}
		list := asList(n.Options[key])
		replaceList(list, fn)
		n.Options[key] = list
	}
	for _, key := range childKeys {
		if child, ok := n.Options[key]; ok && child != nil {
			n.Options[key] = fn(child)
		}
	}
}

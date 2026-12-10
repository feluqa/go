package page

import (
	"go.feluqa.numerimondes.com/panel/dsl/layout"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/internal/modify"
	"go.feluqa.numerimondes.com/panel/request"
	"slices"
)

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
func (t *TabEdit) Prepend(nodes ...wire.Node) { t.content(wire.ToAnyList(nodes), true) }

// Append puts nodes last in the tab's content.
func (t *TabEdit) Append(nodes ...wire.Node) { t.content(wire.ToAnyList(nodes), false) }

// Before inserts tabs before this one.
func (t *TabEdit) Before(tabs ...*layout.TabSpec[wire.Node]) {
	t.edit(func(b *layout.Tabs[*request.Ctx, wire.Node], i int) { b.Insert(i, tabs...) })
}

// After inserts tabs after this one.
func (t *TabEdit) After(tabs ...*layout.TabSpec[wire.Node]) {
	t.edit(func(b *layout.Tabs[*request.Ctx, wire.Node], i int) { b.Insert(i+1, tabs...) })
}

// Remove takes the tab out with its content.
func (t *TabEdit) Remove() {
	t.edit(func(b *layout.Tabs[*request.Ctx, wire.Node], i int) {
		for _, child := range b.Items()[i].Content() {
			closeTree(child)
		}
		b.Remove(i)
	})
}

func (t *TabEdit) content(nodes []any, first bool) {
	t.edit(func(b *layout.Tabs[*request.Ctx, wire.Node], i int) {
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

func (t *TabEdit) edit(fn func(block *layout.Tabs[*request.Ctx, wire.Node], i int)) {
	type hit struct {
		block *layout.Tabs[*request.Ctx, wire.Node]
		i     int
	}
	hits := []hit{}
	editTree(t.v.Ctx).Walk(&rootList{v: t.v}, func(_ modify.EditLists, _ int, list []any) {
		for _, item := range list {
			if block, ok := item.(*layout.Tabs[*request.Ctx, wire.Node]); ok {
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

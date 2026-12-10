package layout

import (
	"fmt"
	"go.feluqa.numerimondes.com/panel/dsl/node"
	"go.feluqa.numerimondes.com/schemas"
	"go.feluqa.numerimondes.com/support"
	"maps"
	"slices"
)

// TabSpec is one tab of PageBuilder.TabItems: a Body, or Children optionally in columns.
type TabSpec[N any] struct {
	name, label string
	body        any
	children    []any
	hasChildren bool
	columns     schemas.Columns
	icon        map[string]any
	badge       *string
	active      bool
}

// NewTab starts a layout tab; name it to make a named tabs block addressable.
func NewTab[N any](label string) *TabSpec[N] { return &TabSpec[N]{label: label} }

// Name is the tab's key in a named tabs block.
func (t *TabSpec[N]) Name(name string) *TabSpec[N] {
	t.name = name

	return t
}

// Body is the tab's single content node.
func (t *TabSpec[N]) Body(body any) *TabSpec[N] {
	t.body = body

	return t
}

// Children are the tab's content, stacked or in columns.
func (t *TabSpec[N]) Children(children ...N) *TabSpec[N] {
	t.children = support.AnyList(children)
	t.hasChildren = true

	return t
}

// Columns lays the children out in a grid.
func (t *TabSpec[N]) Columns(columns schemas.Columns) *TabSpec[N] {
	t.columns = columns

	return t
}

// Icon beside the label.
func (t *TabSpec[N]) Icon(name string, position ...string) *TabSpec[N] {
	t.icon = schemas.IconValue(name, position)

	return t
}

// Badge after the label.
func (t *TabSpec[N]) Badge(badge any) *TabSpec[N] {
	text := fmt.Sprint(badge)
	t.badge = &text

	return t
}

// Active opens this tab first.
func (t *TabSpec[N]) Active() *TabSpec[N] {
	t.active = true

	return t
}

// Tabs is a tab container.
type Tabs[C, N any] struct {
	renderer Renderer[C]
	node.Meta[C, *Tabs[C, N]]
	node.Gate[C, *Tabs[C, N]]
	tabs []*TabSpec[N]
	name string
	opts map[string]any
}

// NewTabs builds a tab container; Name makes it addressable (every tab then needs a name).
func NewTabs[C, N any](renderer Renderer[C], tabs ...*TabSpec[N]) *Tabs[C, N] {
	t := &Tabs[C, N]{renderer: renderer, tabs: tabs, opts: map[string]any{}}
	t.Meta.Bind(t)
	t.Gate.Bind(t)

	return t
}

// Name makes the tabs block addressable by URL.
func (t *Tabs[C, N]) Name(name string) *Tabs[C, N] {
	if name == "" {
		panic("panel: a named tabs block needs a non-empty name")
	}
	t.name = name

	return t
}

// Class adds CSS classes.
func (t *Tabs[C, N]) Class(class string) *Tabs[C, N] {
	t.opts["class"] = class

	return t
}

// ChildList returns the content children for page traversal.
func (t *Tabs[C, N]) ChildList() []any {
	out := []any{}
	for _, tab := range t.tabs {
		out = append(out, t.tabBody(tab))
	}

	return out
}

// Wire implements Node.
func (t *Tabs[C, N]) Wire(ctx C) (any, error) {
	seen := map[string]bool{}
	items := []any{}
	for _, tab := range t.tabs {
		if t.name != "" {
			if tab.name == "" {
				panic(fmt.Sprintf("panel: every tab in the named tabs block %q needs a name", t.name))
			}
			if seen[tab.name] {
				panic(fmt.Sprintf("panel: duplicate tab name %q on tabs block %q", tab.name, t.name))
			}
			seen[tab.name] = true
		}
		items = append(items, t.tabWire(ctx, tab))
	}
	options := maps.Clone(t.opts)
	options["tabs"] = items

	return t.renderer.Render(ctx, "tabs", options, t.name, t.ResolvedMeta(ctx))
}

func (t *Tabs[C, N]) tabWire(ctx C, tab *TabSpec[N]) schemas.Tab {
	label := tab.label
	if label == "" {
		label = tab.name
	}
	if label == "" {
		panic("panel: a tab needs a label or a name")
	}
	body := t.tabBody(tab)
	if !t.renderer.Include(ctx, body) {
		body = NewContainer(t.renderer, "stack", nil)
	}
	return schemas.Tab{
		Name: tab.name, Label: t.renderer.Text(ctx, label), Body: body,
		Icon: tab.icon, Badge: tab.badge, Active: tab.active,
	}
}

func (t *Tabs[C, N]) tabBody(tab *TabSpec[N]) any {
	if tab.body != nil {
		if tab.hasChildren || tab.columns != nil {
			panic(fmt.Sprintf("panel: tab %q cannot combine Body with Children/Columns", tab.label))
		}

		return tab.body
	}
	if !tab.hasChildren {
		panic(fmt.Sprintf("panel: tab %q needs a Body or Children", tab.label))
	}
	if tab.columns != nil {
		return NewGrid(t.renderer, tab.columns, tab.children)
	}

	return NewContainer(t.renderer, "stack", tab.children)
}

// EditLists applies an edit to each mutable node list in traversal order.
func (t *Tabs[C, N]) EditLists(fn func([]any) []any) {
	for _, tab := range t.tabs {
		list := fn(tab.Content())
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

// Content is a tab's content as a list: its Body alone, or its Children.
func (tab *TabSpec[N]) Content() []any {
	if tab.body != nil {
		return []any{tab.body}
	}

	return tab.children
}

// ReplaceChildren replaces each content child in place.
func (t *Tabs[C, N]) ReplaceChildren(fn func(any) any) {
	for _, tab := range t.tabs {
		if tab.body != nil {
			tab.body = fn(tab.body)
		}
		node.ReplaceList(tab.children, fn)
	}
}

// Named returns this tab's key for page edits.
func (t *TabSpec[N]) Named() string { return t.name }

// SetContent replaces the tab's content with a list of children.
func (t *TabSpec[N]) SetContent(children []any) {
	t.body, t.children, t.hasChildren = nil, children, true
}

// Items returns the tabs in display order.
func (t *Tabs[C, N]) Items() []*TabSpec[N] { return slices.Clone(t.tabs) }

// Insert adds tabs at the given index.
func (t *Tabs[C, N]) Insert(index int, tabs ...*TabSpec[N]) {
	t.tabs = slices.Insert(t.tabs, index, tabs...)
}

// Remove takes out the tab at the given index.
func (t *Tabs[C, N]) Remove(index int) { t.tabs = slices.Delete(t.tabs, index, index+1) }

// EditKey is the explicit key or the name set on the tab container.
func (t *Tabs[C, N]) EditKey() string {
	if key := t.Meta.EditKey(); key != "" {
		return key
	}
	return t.name
}

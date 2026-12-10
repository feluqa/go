package widgets

import (
	"fmt"
	"go.feluqa.numerimondes.com/panel/dsl/node"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/request"
	"go.feluqa.numerimondes.com/schemas"
	"go.feluqa.numerimondes.com/support"
)

var listColors = []string{"success", "warning", "danger", "muted"}

// ListItem is one row of a list widget.
type ListItem struct {
	title, meta, color, url string
	newTab                  bool
}

// Meta is muted secondary text on the right (e.g. "2h ago").
func (i *ListItem) Meta(meta string) *ListItem {
	i.meta = meta

	return i
}

// Color is the status dot: success, warning, danger, muted.
func (i *ListItem) Color(color support.Color) *ListItem {
	i.color = schemas.OneOf(string(color), listColors, "list item color")

	return i
}

// URL makes the row a link.
func (i *ListItem) URL(url string) *ListItem {
	i.url = url

	return i
}

// OpenURLInNewTab opens URL in a new tab.
func (i *ListItem) OpenURLInNewTab(state ...bool) *ListItem {
	i.newTab = node.Enabled(state)

	return i
}

func (i *ListItem) wire() map[string]any {
	out := map[string]any{"title": i.title}
	node.SetText(out, "meta", i.meta)
	node.SetText(out, "color", i.color)
	if i.url != "" {
		out["url"] = i.url
		if i.newTab {
			out["newTab"] = true
		}
	}

	return out
}

// ListBuilder is a "recently updated" style row list; items resolve at serialization.
type ListBuilder struct {
	node.Meta[*request.Ctx, *ListBuilder]
	name    string
	itemsFn func(ctx *request.Ctx) ([]*ListItem, error)
}

// Items is the row source.
func (l *ListBuilder) Items(fn func(ctx *request.Ctx) ([]*ListItem, error)) *ListBuilder {
	l.itemsFn = fn

	return l
}

// Wire implements Node.
func (l *ListBuilder) Wire(ctx *request.Ctx) (any, error) {
	items := []any{}
	if l.itemsFn != nil {
		rows, err := l.itemsFn(ctx)
		if err != nil {
			return nil, fmt.Errorf("list %q: %w", l.name, err)
		}
		for _, row := range rows {
			items = append(items, row.wire())
		}
	}

	return wire.NewNamedNode("list", map[string]any{"items": items}, l.name, l.ResolvedMeta(ctx)).Wire(ctx)
}

// NewListItem creates a row for a list widget.
func NewListItem(title string) *ListItem { return &ListItem{title: title} }

// NewList creates a list widget.
func NewList(name string) *ListBuilder {
	l := &ListBuilder{name: name}
	l.Meta.Bind(l)

	return l
}

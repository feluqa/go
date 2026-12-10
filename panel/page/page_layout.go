package page

import (
	actionview "go.feluqa.numerimondes.com/panel/dsl/actions"
	"go.feluqa.numerimondes.com/panel/dsl/layout"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/request"
	"go.feluqa.numerimondes.com/schemas"
)

// Stack is a vertical flex container.
func (s *PageBuilder) Stack(children ...wire.Node) *layout.Container[*request.Ctx] {
	return layout.NewContainer(wire.LayoutRenderer, "stack", wire.ToAnyList(children))
}

// Row is a horizontal flex container.
func (s *PageBuilder) Row(children ...wire.Node) *layout.Container[*request.Ctx] {
	return layout.NewContainer(wire.LayoutRenderer, "row", wire.ToAnyList(children))
}

// Grid lays its children out in columns.
func (s *PageBuilder) Grid(cols schemas.Columns, children ...wire.Node) *layout.Container[*request.Ctx] {
	return layout.NewGrid(wire.LayoutRenderer, cols, wire.ToAnyList(children))
}

// Aside is a fixed-width side column.
func (s *PageBuilder) Aside(children ...wire.Node) *layout.Container[*request.Ctx] {
	return layout.NewContainer(wire.LayoutRenderer, "aside", wire.ToAnyList(children))
}

// Collapsible is a section with a chevron toggle.
func (s *PageBuilder) Collapsible(label string, children ...wire.Node) *layout.Container[*request.Ctx] {
	return layout.NewCollapsible(wire.LayoutRenderer, label, wire.ToAnyList(children))
}

// Flex lays out children in a row or column.
func (s *PageBuilder) Flex(children ...wire.Node) *layout.Flex[*request.Ctx] {
	return layout.NewFlex(wire.LayoutRenderer, wire.ToAnyList(children))
}

// Section is a card around its children.
func (s *PageBuilder) Section(children ...wire.Node) *layout.Section[*request.Ctx, *actionview.ActionBuilder] {
	return layout.NewSection[*request.Ctx, *actionview.ActionBuilder](wire.LayoutRenderer, wire.ToAnyList(children))
}

// Tab starts a tab for a tab container.
func (s *PageBuilder) Tab(label string) *layout.TabSpec[wire.Node] {
	return layout.NewTab[wire.Node](label)
}

// Tabs builds a tab container.
func (s *PageBuilder) Tabs(tabs ...*layout.TabSpec[wire.Node]) *layout.Tabs[*request.Ctx, wire.Node] {
	return layout.NewTabs(wire.LayoutRenderer, tabs...)
}

package panel

import (
	"go.feluqa.numerimondes.com/panel/dsl/layout"
	"go.feluqa.numerimondes.com/schemas"
)

var layoutRenderer = layout.Renderer[*Ctx]{
	Render:  renderNode,
	Include: includes,
	Text:    func(ctx *Ctx, text string) string { return ctx.Text(text) },
}

// Stack is a vertical flex container.
func (s *PageBuilder) Stack(children ...Node) *layout.Container[*Ctx] {
	return layout.NewContainer(layoutRenderer, "stack", toAnyList(children))
}

// Row is a horizontal flex container.
func (s *PageBuilder) Row(children ...Node) *layout.Container[*Ctx] {
	return layout.NewContainer(layoutRenderer, "row", toAnyList(children))
}

// Grid lays its children out in columns.
func (s *PageBuilder) Grid(cols schemas.Columns, children ...Node) *layout.Container[*Ctx] {
	return layout.NewGrid(layoutRenderer, cols, toAnyList(children))
}

// Aside is a fixed-width side column.
func (s *PageBuilder) Aside(children ...Node) *layout.Container[*Ctx] {
	return layout.NewContainer(layoutRenderer, "aside", toAnyList(children))
}

// Collapsible is a section with a chevron toggle.
func (s *PageBuilder) Collapsible(label string, children ...Node) *layout.Container[*Ctx] {
	return layout.NewCollapsible(layoutRenderer, label, toAnyList(children))
}

// Flex lays out children in a row or column.
func (s *PageBuilder) Flex(children ...Node) *layout.Flex[*Ctx] {
	return layout.NewFlex(layoutRenderer, toAnyList(children))
}

// Section is a card around its children.
func (s *PageBuilder) Section(children ...Node) *layout.Section[*Ctx, *ActionBuilder] {
	return layout.NewSection[*Ctx, *ActionBuilder](layoutRenderer, toAnyList(children))
}

// Tab starts a tab for a tab container.
func (s *PageBuilder) Tab(label string) *layout.TabSpec[Node] { return layout.NewTab[Node](label) }

// Tabs builds a tab container.
func (s *PageBuilder) Tabs(tabs ...*layout.TabSpec[Node]) *layout.Tabs[*Ctx, Node] {
	return layout.NewTabs(layoutRenderer, tabs...)
}

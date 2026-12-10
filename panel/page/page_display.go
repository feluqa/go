package page

import (
	"go.feluqa.numerimondes.com/panel/dsl/display"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/request"
	"go.feluqa.numerimondes.com/schemas"
)

// DisplayText is static text.
func (s *PageBuilder) DisplayText(content string) *display.Text[*request.Ctx] {
	return display.NewText(wire.RenderNode, content)
}

// DisplayHtml renders sanitized HTML unless marked as trusted.
func (s *PageBuilder) DisplayHtml(html string) *display.HTML[*request.Ctx] {
	return display.NewHTML(wire.RenderNode, html)
}

// Markdown renders Markdown to HTML on the server.
func (s *PageBuilder) Markdown(source string) *display.Markdown[*request.Ctx] {
	return display.NewMarkdown(wire.RenderNode, source)
}

// DisplayAlert is an inline callout, tinted info by default.
func (s *PageBuilder) DisplayAlert(message string) *display.Alert[*request.Ctx] {
	return display.NewAlert(wire.RenderNode, message)
}

// DisplayImage is a read-only image.
func (s *PageBuilder) DisplayImage(src string) *display.Image[*request.Ctx] {
	return display.NewImage(wire.RenderNode, src)
}

// DisplayValue is one read-only value, formatted in the request timezone.
func (s *PageBuilder) DisplayValue(value any) *display.Value[*request.Ctx] {
	return display.NewValue(wire.RenderNode, (*request.Ctx).Location, value)
}

// DisplayRichtext renders a stored Lexical editor state read-only.
func (s *PageBuilder) DisplayRichtext(state map[string]any) *wire.RawNode {
	return wire.NewNamedNode("displayRichtext", map[string]any{"state": state}, "", nil)
}

// DisplayKeyValue is a read-only list of key/value pairs, shown in the order given:
// s.DisplayKeyValue(schemas.KV("SKU", sku), schemas.KV("Weight", weight)).
func (s *PageBuilder) DisplayKeyValue(entries ...schemas.Entry) *wire.RawNode {
	return wire.NewNamedNode("displayKeyValue", map[string]any{"entries": schemas.Entries(entries)}, "", nil)
}

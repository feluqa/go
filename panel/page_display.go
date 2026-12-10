package panel

import (
	"go.feluqa.numerimondes.com/panel/dsl/display"
	"go.feluqa.numerimondes.com/schemas"
)

// DisplayText is static text.
func (s *PageBuilder) DisplayText(content string) *display.Text[*Ctx] {
	return display.NewText(renderNode, content)
}

// DisplayHtml renders sanitized HTML unless marked as trusted.
func (s *PageBuilder) DisplayHtml(html string) *display.HTML[*Ctx] {
	return display.NewHTML(renderNode, html)
}

// Markdown renders Markdown to HTML on the server.
func (s *PageBuilder) Markdown(source string) *display.Markdown[*Ctx] {
	return display.NewMarkdown(renderNode, source)
}

// DisplayAlert is an inline callout, tinted info by default.
func (s *PageBuilder) DisplayAlert(message string) *display.Alert[*Ctx] {
	return display.NewAlert(renderNode, message)
}

// DisplayImage is a read-only image.
func (s *PageBuilder) DisplayImage(src string) *display.Image[*Ctx] {
	return display.NewImage(renderNode, src)
}

// DisplayValue is one read-only value, formatted in the request timezone.
func (s *PageBuilder) DisplayValue(value any) *display.Value[*Ctx] {
	return display.NewValue(renderNode, (*Ctx).location, value)
}

// DisplayRichtext renders a stored Lexical editor state read-only.
func (s *PageBuilder) DisplayRichtext(state map[string]any) *RawNode {
	return newNode("displayRichtext", map[string]any{"state": state}, "", nil)
}

// DisplayKeyValue is a read-only list of key/value pairs, shown in the order given:
// s.DisplayKeyValue(schemas.KV("SKU", sku), schemas.KV("Weight", weight)).
func (s *PageBuilder) DisplayKeyValue(entries ...schemas.Entry) *RawNode {
	return newNode("displayKeyValue", map[string]any{"entries": schemas.Entries(entries)}, "", nil)
}

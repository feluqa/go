package display

import (
	"go.feluqa.numerimondes.com/panel/dsl/node"
	"go.feluqa.numerimondes.com/schemas"
	"go.feluqa.numerimondes.com/support/markup"
)

// Text is static display text; a heading is Variant("heading").
type Text[C any] struct {
	render node.Renderer[C]
	node.Gate[C, *Text[C]]
	content, variant string
}

// NewText makes a static display block.
func NewText[C any](render node.Renderer[C], content string) *Text[C] {
	t := &Text[C]{render: render, content: content, variant: "body"}
	t.Gate.Bind(t)

	return t
}

// Variant is heading, subheading, body (default) or muted.
func (t *Text[C]) Variant(variant string) *Text[C] {
	t.variant = schemas.OneOf(variant, []string{"heading", "subheading", "body", "muted"}, "text variant")

	return t
}

// Wire implements Node.
func (t *Text[C]) Wire(ctx C) (any, error) {
	return t.render(ctx, "displayText", map[string]any{"content": t.content, "variant": t.variant}, "", nil)
}

// HTML is HTML, sanitized server-side unless Trusted.
type HTML[C any] struct {
	render node.Renderer[C]
	node.Gate[C, *HTML[C]]
	html    string
	trusted bool
}

// NewHTML is HTML sanitized to a safe baseline: scripts, event handlers,
// iframes, styles and javascript: URLs are dropped, so it may come from a record.
func NewHTML[C any](render node.Renderer[C], html string) *HTML[C] {
	h := &HTML[C]{render: render, html: html}
	h.Gate.Bind(h)

	return h
}

// Trusted emits the HTML unchanged; for author-controlled markup only.
func (h *HTML[C]) Trusted() *HTML[C] {
	h.trusted = true

	return h
}

// Wire implements Node.
func (h *HTML[C]) Wire(ctx C) (any, error) {
	out := h.html
	if !h.trusted {
		out = markup.SanitizeHTML(out)
	}

	return h.render(ctx, "displayHtml", map[string]any{"html": out}, "", nil)
}

// Markdown is rendered to HTML on the server.
type Markdown[C any] struct {
	render node.Renderer[C]
	node.Gate[C, *Markdown[C]]
	source    string
	allowHTML bool
}

// NewMarkdown renders Markdown server-side; embedded HTML is escaped unless AllowHTML.
func NewMarkdown[C any](render node.Renderer[C], source string) *Markdown[C] {
	m := &Markdown[C]{render: render, source: source}
	m.Gate.Bind(m)

	return m
}

// AllowHTML passes raw HTML in the source through; trusted content only.
func (m *Markdown[C]) AllowHTML() *Markdown[C] {
	m.allowHTML = true

	return m
}

// Wire implements Node.
func (m *Markdown[C]) Wire(ctx C) (any, error) {
	content, err := markup.MarkdownHTML(m.source, m.allowHTML)
	if err != nil {
		return nil, err
	}

	return m.render(ctx, "displayHtml", map[string]any{"html": content}, "", nil)
}

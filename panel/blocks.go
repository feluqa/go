package panel

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go.feluqa.numerimondes.com/support"
	"unicode/utf8"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/renderer/html"
)

// TextBlock is static display text; a heading is Variant("heading").
type TextBlock struct {
	Gate[*TextBlock]
	content, variant string
}

// DisplayText is static text.
func (s *S) DisplayText(content string) *TextBlock { return newText(content) }

func newText(content string) *TextBlock {
	t := &TextBlock{content: content, variant: "body"}
	t.Gate.bind(t)

	return t
}

// Variant is heading, subheading, body (default) or muted.
func (t *TextBlock) Variant(variant string) *TextBlock {
	t.variant = oneOf(variant, []string{"heading", "subheading", "body", "muted"}, "text variant")

	return t
}

// Wire implements Node.
func (t *TextBlock) Wire(ctx *Ctx) (any, error) {
	return newNode("displayText", map[string]any{"content": t.content, "variant": t.variant}, "", nil).Wire(ctx)
}

// HtmlBlock is HTML, sanitized server-side unless Trusted.
type HtmlBlock struct {
	Gate[*HtmlBlock]
	html    string
	trusted bool
}

// DisplayHtml is HTML sanitized to a safe baseline: scripts, event handlers,
// iframes, styles and javascript: URLs are dropped, so it may come from a record.
func (s *S) DisplayHtml(html string) *HtmlBlock {
	h := &HtmlBlock{html: html}
	h.Gate.bind(h)

	return h
}

// Trusted emits the HTML unchanged; for author-controlled markup only.
func (h *HtmlBlock) Trusted() *HtmlBlock {
	h.trusted = true

	return h
}

// Wire implements Node.
func (h *HtmlBlock) Wire(ctx *Ctx) (any, error) {
	out := h.html
	if !h.trusted {
		out = SanitizeHTML(out)
	}

	return newNode("displayHtml", map[string]any{"html": out}, "", nil).Wire(ctx)
}

const maxSanitizeBytes = 1_000_000

var htmlPolicy = func() *bluemonday.Policy {
	p := bluemonday.UGCPolicy()
	p.AllowURLSchemes("http", "https", "mailto", "tel")
	p.AllowRelativeURLs(true)
	p.AllowElements("figure", "figcaption", "mark", "small", "time", "details", "summary", "section", "article", "header", "footer", "main", "nav", "aside")
	p.AllowAttrs("datetime").OnElements("time")
	p.AllowAttrs("open").OnElements("details")

	return p
}()

// SanitizeHTML drops everything off the safe baseline; input over 1 MB is cut first.
func SanitizeHTML(input string) string {
	if len(input) > maxSanitizeBytes {
		input = input[:maxSanitizeBytes]
		for !utf8.ValidString(input) {
			input = input[:len(input)-1]
		}
	}

	return htmlPolicy.Sanitize(input)
}

// MarkdownBlock is Markdown rendered to HTML server-side, shipped as displayHtml.
type MarkdownBlock struct {
	Gate[*MarkdownBlock]
	source    string
	allowHTML bool
}

// Markdown renders Markdown server-side; embedded HTML is escaped unless AllowHTML.
func (s *S) Markdown(source string) *MarkdownBlock {
	m := &MarkdownBlock{source: source}
	m.Gate.bind(m)

	return m
}

// AllowHTML passes raw HTML in the source through; trusted content only.
func (m *MarkdownBlock) AllowHTML() *MarkdownBlock {
	m.allowHTML = true

	return m
}

// Wire implements Node.
func (m *MarkdownBlock) Wire(ctx *Ctx) (any, error) {
	var options []goldmark.Option
	if m.allowHTML {
		options = append(options, goldmark.WithRendererOptions(html.WithUnsafe()))
	}
	var buf bytes.Buffer
	if err := goldmark.New(options...).Convert([]byte(m.source), &buf); err != nil {
		return nil, err
	}

	return newNode("displayHtml", map[string]any{"html": buf.String()}, "", nil).Wire(ctx)
}

// AlertBlock is an inline alert/callout; HiddenIf shows it only for some form state.
type AlertBlock struct {
	Gate[*AlertBlock]
	Meta[*AlertBlock]
	message, color, title string
}

// DisplayAlert is an inline alert, tinted info by default.
func (s *S) DisplayAlert(message string) *AlertBlock {
	a := &AlertBlock{message: message, color: "info"}
	a.Gate.bind(a)
	a.Meta.bind(a)

	return a
}

// Title is the heading above the message.
func (a *AlertBlock) Title(title string) *AlertBlock {
	a.title = title

	return a
}

// Color is info, success, warning or danger.
func (a *AlertBlock) Color(color support.Color) *AlertBlock {
	a.color = string(color)

	return a
}

// Wire implements Node.
func (a *AlertBlock) Wire(ctx *Ctx) (any, error) {
	options := map[string]any{"message": a.message, "color": a.color}
	if a.title != "" {
		options["title"] = a.title
	}

	return newNode("displayAlert", options, "", a.bag.resolved(ctx)).Wire(ctx)
}

// DisplayImageBlock is a read-only image, or a download link via AsLink.
type DisplayImageBlock struct {
	Gate[*DisplayImageBlock]
	src, alt, caption, shape string
	asLink                   bool
}

// DisplayImage is a read-only image.
func (s *S) DisplayImage(src string) *DisplayImageBlock {
	d := &DisplayImageBlock{src: src}
	d.Gate.bind(d)

	return d
}

// Alt is the image's alt text.
func (d *DisplayImageBlock) Alt(alt string) *DisplayImageBlock {
	d.alt = alt

	return d
}

// Caption is text below the image.
func (d *DisplayImageBlock) Caption(caption string) *DisplayImageBlock {
	d.caption = caption

	return d
}

// AsLink renders a download link instead of the image.
func (d *DisplayImageBlock) AsLink() *DisplayImageBlock {
	d.asLink = true

	return d
}

// Square gives the image sharp corners.
func (d *DisplayImageBlock) Square() *DisplayImageBlock {
	d.shape = "square"

	return d
}

// Circular crops the image to a circle.
func (d *DisplayImageBlock) Circular() *DisplayImageBlock {
	d.shape = "circular"

	return d
}

// Wire implements Node.
func (d *DisplayImageBlock) Wire(ctx *Ctx) (any, error) {
	options := map[string]any{"src": d.src}
	setIf(options, "alt", d.alt)
	setIf(options, "caption", d.caption)
	setIf(options, "shape", d.shape)
	if d.asLink {
		options["asLink"] = true
	}

	return newNode("displayImage", options, "", nil).Wire(ctx)
}

// DisplayRichtext renders a stored Lexical editor state read-only.
func (s *S) DisplayRichtext(state map[string]any) *RawNode {
	return newNode("displayRichtext", map[string]any{"state": state}, "", nil)
}

// DisplayKeyValue is a read-only list of key/value pairs, shown in the order given:
// s.DisplayKeyValue(panel.KV("SKU", sku), panel.KV("Weight", weight)).
func (s *S) DisplayKeyValue(entries ...Entry) *RawNode {
	return newNode("displayKeyValue", map[string]any{"entries": Entries(entries)}, "", nil)
}

// Entry is one key/value pair of an ordered object.
type Entry struct {
	Key   string
	Value any
}

// KV is an Entry.
func KV(key string, value any) Entry { return Entry{Key: key, Value: value} }

// Entries is a JSON object that keeps its keys in order (a Go map sorts them).
type Entries []Entry

// MarshalJSON writes the entries as one object, in order; a repeated key keeps its last value.
func (e Entries) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, entry := range e {
		if i > 0 {
			buf.WriteByte(',')
		}
		key, err := json.Marshal(entry.Key)
		if err != nil {
			return nil, err
		}
		value, err := json.Marshal(entry.Value)
		if err != nil {
			return nil, err
		}
		buf.Write(key)
		buf.WriteByte(':')
		buf.Write(value)
	}
	buf.WriteByte('}')

	return buf.Bytes(), nil
}

// DisplayValueBlock is one read-only value, formatted like a table column:
// date, datetime, number and money format server-side; badge, boolean and
// icon ship the raw value plus meta for the client.
type DisplayValueBlock struct {
	Gate[*DisplayValueBlock]
	value     any
	kind      string
	kindMeta  map[string]any
	field     string
	multiline bool
	copyable  map[string]any
}

// DisplayValue is one read-only value.
func (s *S) DisplayValue(value any) *DisplayValueBlock {
	d := &DisplayValueBlock{value: value, kindMeta: map[string]any{}}
	d.Gate.bind(d)

	return d
}

func (d *DisplayValueBlock) baked(kind string, meta map[string]any) *DisplayValueBlock {
	if d.field != "" {
		panic(fmt.Sprintf("panel: %q cannot combine with Field(); its formatting bakes at author time", kind))
	}
	d.kind = kind
	for key, value := range meta {
		d.kindMeta[key] = value
	}

	return d
}

// Date formats the value server-side, PHP date format (default Y-m-d).
func (d *DisplayValueBlock) Date(format ...string) *DisplayValueBlock {
	return d.baked("date", formatMeta(format))
}

// Datetime formats the value server-side (default Y-m-d H:i:s).
func (d *DisplayValueBlock) Datetime(format ...string) *DisplayValueBlock {
	return d.baked("datetime", formatMeta(format))
}

// Number formats the value with the given decimals.
func (d *DisplayValueBlock) Number(decimals ...int) *DisplayValueBlock {
	meta := map[string]any{}
	if len(decimals) > 0 {
		meta["decimals"] = decimals[0]
	}

	return d.baked("number", meta)
}

// Money formats minor units: 12345 → "123.45 USD".
func (d *DisplayValueBlock) Money(currency string) *DisplayValueBlock {
	return d.baked("money", map[string]any{"currency": currency})
}

// Field binds the value to a modal-data field by name.
func (d *DisplayValueBlock) Field(name string) *DisplayValueBlock {
	switch d.kind {
	case "date", "datetime", "number", "money":
		panic(fmt.Sprintf("panel: Field() cannot combine with a baked kind (%q)", d.kind))
	}
	d.field = name

	return d
}

// Multiline renders embedded newlines as line breaks.
func (d *DisplayValueBlock) Multiline() *DisplayValueBlock {
	d.multiline = true

	return d
}

// Boolean renders a boolean icon.
func (d *DisplayValueBlock) Boolean(style ...BooleanStyle) *DisplayValueBlock {
	d.kind = "boolean"
	if meta := booleanMeta(style); len(meta) > 0 {
		d.kindMeta["boolean"] = meta
	}

	return d
}

// Badge renders a colored badge per value.
func (d *DisplayValueBlock) Badge(badges Badges) *DisplayValueBlock {
	d.kind = "badge"
	d.kindMeta["badge"] = badgeMeta(badges)

	return d
}

// Icon renders an icon per value; an unmatched value falls back to text.
func (d *DisplayValueBlock) Icon(icons IconMap) *DisplayValueBlock {
	d.kind = "icon"
	d.kindMeta["iconMap"] = icons.wire()

	return d
}

// Copyable adds a copy-to-clipboard button.
func (d *DisplayValueBlock) Copyable(message ...string) *DisplayValueBlock {
	d.copyable = copyableWire(message)

	return d
}

// Wire implements Node.
func (d *DisplayValueBlock) Wire(ctx *Ctx) (any, error) {
	options := map[string]any{"value": applyKindFormat(ctx, d.kind, d.kindMeta, d.value)}
	setIf(options, "kind", d.kind)
	for _, key := range []string{"badge", "boolean", "iconMap"} {
		if value, ok := d.kindMeta[key]; ok {
			options[key] = value
		}
	}
	if d.copyable != nil {
		options["copyable"] = d.copyable
	}
	setIf(options, "field", d.field)
	if d.multiline {
		options["multiline"] = true
	}

	return newNode("displayValue", options, "", nil).Wire(ctx)
}

// BooleanStyle overrides the icons and colors of a boolean value.
type BooleanStyle struct {
	TrueIcon, FalseIcon, TrueColor, FalseColor string
}

func booleanMeta(styles []BooleanStyle) map[string]any {
	meta := map[string]any{}
	if len(styles) == 0 {
		return meta
	}
	style := styles[0]
	setIf(meta, "trueIcon", style.TrueIcon)
	setIf(meta, "falseIcon", style.FalseIcon)
	setIf(meta, "trueColor", style.TrueColor)
	setIf(meta, "falseColor", style.FalseColor)

	return meta
}

// Badge is how one value renders as a badge.
type Badge struct {
	Label string
	Color support.Color
}

// Badges maps a stored value to its badge.
type Badges map[string]Badge

func badgeMeta(badges Badges) map[string]any {
	colors := map[string]any{}
	labels := map[string]any{}
	for value, badge := range badges {
		if badge.Color != "" {
			colors[value] = string(badge.Color)
		}
		if badge.Label != "" {
			labels[value] = badge.Label
		}
	}
	if len(labels) == 0 {
		return map[string]any{"colors": colors}
	}

	return map[string]any{"colors": colors, "labels": labels}
}

// IconSpec is an icon with an optional color.
type IconSpec struct {
	Icon, Color string
}

// IconMap maps a stored value to its icon.
type IconMap map[string]IconSpec

func (m IconMap) wire() map[string]any {
	out := map[string]any{}
	for value, spec := range m {
		entry := map[string]any{"icon": spec.Icon}
		setIf(entry, "color", spec.Color)
		out[value] = entry
	}

	return out
}

func copyableWire(message []string) map[string]any {
	text := "Copied"
	if len(message) > 0 {
		text = message[0]
	}

	return map[string]any{"message": text, "duration": 2000}
}

func formatMeta(format []string) map[string]any {
	if len(format) == 0 {
		return map[string]any{}
	}

	return map[string]any{"format": format[0]}
}

func setIf(out map[string]any, key, value string) {
	if value != "" {
		out[key] = value
	}
}

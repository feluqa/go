package display

import (
	"fmt"
	"time"

	"go.feluqa.numerimondes.com/panel/dsl/node"
	"go.feluqa.numerimondes.com/schemas"
	supportformat "go.feluqa.numerimondes.com/support/format"
)

// Value is one read-only value, formatted like a table column:
// date, datetime, number and money format server-side; badge, boolean and
// icon ship the raw value plus meta for the client.
type Value[C any] struct {
	render   node.Renderer[C]
	location func(C) *time.Location
	node.Gate[C, *Value[C]]
	value     any
	kind      string
	kindMeta  map[string]any
	field     string
	multiline bool
	copyable  map[string]any
}

// NewValue is one read-only value.
func NewValue[C any](render node.Renderer[C], location func(C) *time.Location, value any) *Value[C] {
	d := &Value[C]{render: render, location: location, value: value, kindMeta: map[string]any{}}
	d.Gate.Bind(d)

	return d
}

func (d *Value[C]) baked(kind string, meta map[string]any) *Value[C] {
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
func (d *Value[C]) Date(format ...string) *Value[C] {
	return d.baked("date", formatMeta(format))
}

// Datetime formats the value server-side (default Y-m-d H:i:s).
func (d *Value[C]) Datetime(format ...string) *Value[C] {
	return d.baked("datetime", formatMeta(format))
}

// Number formats the value with the given decimals.
func (d *Value[C]) Number(decimals ...int) *Value[C] {
	meta := map[string]any{}
	if len(decimals) > 0 {
		meta["decimals"] = decimals[0]
	}

	return d.baked("number", meta)
}

// Money formats minor units: 12345 → "123.45 USD".
func (d *Value[C]) Money(currency string) *Value[C] {
	return d.baked("money", map[string]any{"currency": currency})
}

// Field binds the value to a modal-data field by name.
func (d *Value[C]) Field(name string) *Value[C] {
	switch d.kind {
	case "date", "datetime", "number", "money":
		panic(fmt.Sprintf("panel: Field() cannot combine with a baked kind (%q)", d.kind))
	}
	d.field = name

	return d
}

// Multiline renders embedded newlines as line breaks.
func (d *Value[C]) Multiline() *Value[C] {
	d.multiline = true

	return d
}

// Boolean renders a boolean icon.
func (d *Value[C]) Boolean(style ...schemas.BooleanStyle) *Value[C] {
	d.kind = "boolean"
	if meta := schemas.BooleanValues(style); len(meta) > 0 {
		d.kindMeta["boolean"] = meta
	}

	return d
}

// Badge renders a colored badge per value.
func (d *Value[C]) Badge(badges schemas.Badges) *Value[C] {
	d.kind = "badge"
	d.kindMeta["badge"] = schemas.BadgeValues(badges)

	return d
}

// Icon renders an icon per value; an unmatched value falls back to text.
func (d *Value[C]) Icon(icons schemas.IconMap) *Value[C] {
	d.kind = "icon"
	d.kindMeta["iconMap"] = icons.Wire()

	return d
}

// Copyable adds a copy-to-clipboard button.
func (d *Value[C]) Copyable(message ...string) *Value[C] {
	d.copyable = schemas.CopyableOptions(message)

	return d
}

// Wire implements Node.
func (d *Value[C]) Wire(ctx C) (any, error) {
	options := map[string]any{"value": supportformat.ApplyKindFormat(d.kind, d.kindMeta, d.value, d.location(ctx))}
	node.SetText(options, "kind", d.kind)
	for _, key := range []string{"badge", "boolean", "iconMap"} {
		if value, ok := d.kindMeta[key]; ok {
			options[key] = value
		}
	}
	if d.copyable != nil {
		options["copyable"] = d.copyable
	}
	node.SetText(options, "field", d.field)
	if d.multiline {
		options["multiline"] = true
	}

	return d.render(ctx, "displayValue", options, "", nil)
}

func formatMeta(format []string) map[string]any {
	if len(format) == 0 {
		return map[string]any{}
	}

	return map[string]any{"format": format[0]}
}

package forms

import (
	"fmt"

	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/request"
)

// Embed is a block kind a richtext inserts as a card, edited in a modal form.
type Embed struct {
	kind, label, icon, summary string
	fields                     []any
}

// NewEmbed starts an embed of a kind: the kind written into every stored node.
func NewEmbed(kind string) *Embed {
	if kind == "" {
		panic("panel: an embed kind cannot be empty")
	}

	return &Embed{kind: kind}
}

// Label names the card, the insert menu entry and the modal; the kind by default.
func (e *Embed) Label(label string) *Embed {
	e.label = label

	return e
}

// Icon is the card and menu icon.
func (e *Embed) Icon(icon string) *Embed {
	e.icon = icon

	return e
}

// Summary is the field whose value is the card's one-line summary.
func (e *Embed) Summary(field string) *Embed {
	e.summary = field

	return e
}

// Fields is the modal form; Translatable on them is ignored and embeds do not nest.
func (e *Embed) Fields(nodes ...wire.Node) *Embed {
	fields := wire.ToAnyList(nodes)
	for _, found := range collectAll(fields, isField) {
		field := found.(Field)
		if rt, ok := field.(*RichtextField); ok && len(rt.embeds) > 0 {
			panic(fmt.Sprintf("panel: richtext %q declares embeds inside an embed; embeds do not nest", rt.Name))
		}
		off := false
		field.CoreState().Translatable = &off
	}
	e.fields = fields

	return e
}

// Kind is the embed kind.
func (e *Embed) Kind() string { return e.kind }

// LabelText is the label, the kind when unset.
func (e *Embed) LabelText() string {
	if e.label == "" {
		return e.kind
	}

	return e.label
}

// FieldList is the modal form's declared fields.
func (e *Embed) FieldList() []any { return e.fields }

// Wire implements Node.
func (e *Embed) Wire(ctx *request.Ctx) (any, error) {
	fields, err := wire.MaterializeList(ctx, wire.IncludedList(ctx, e.fields))
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"kind": e.kind, "label": e.LabelText(), "icon": nullable(e.icon),
		"summary": nullable(e.summary), "fields": fields,
	}, nil
}

// RichtextField is a Lexical rich-text editor; the value is the editor state.
type RichtextField struct {
	FieldBase[*RichtextField]
	embeds    []*Embed
	maxEmbeds int
}

// Placeholder is the empty-editor hint.
func (f *RichtextField) Placeholder(text string) *RichtextField { return f.Set("placeholder", text) }

// Embeds are the block kinds the editor inserts as cards, validated on save.
func (f *RichtextField) Embeds(embeds ...*Embed) *RichtextField {
	seen := map[string]bool{}
	for _, embed := range embeds {
		if seen[embed.kind] {
			panic(fmt.Sprintf("panel: richtext %q: embed kind %q is declared twice", f.Name, embed.kind))
		}
		seen[embed.kind] = true
	}
	f.embeds = embeds

	return f.Set("embeds", embeds)
}

// MaxEmbeds is the server-side cap on embeds per document (at least 1).
func (f *RichtextField) MaxEmbeds(max int) *RichtextField {
	if max < 1 {
		panic(fmt.Sprintf("panel: richtext %q: MaxEmbeds must be at least 1, got %d", f.Name, max))
	}
	f.maxEmbeds = max

	return f
}

// EmbedList is the declared embeds.
func (f *RichtextField) EmbedList() []*Embed { return f.embeds }

// MaxEmbedCount is MaxEmbeds, 0 when uncapped.
func (f *RichtextField) MaxEmbedCount() int { return f.maxEmbeds }

// FindEmbed is the embed of a kind, nil when undeclared.
func (f *RichtextField) FindEmbed(kind string) *Embed {
	for _, embed := range f.embeds {
		if embed.kind == kind {
			return embed
		}
	}

	return nil
}

// embedFields is every included field of every embed (walked by the registry, not the form).
func (f *RichtextField) embedFields() []any {
	out := []any{}
	for _, embed := range f.embeds {
		out = append(out, wire.IncludedList(nil, embed.fields)...)
	}

	return out
}

// NewRichtext creates a rich text editor.
func NewRichtext(name string) *RichtextField {
	f := &RichtextField{}

	return build(f, &f.FieldBase, "richtext", name)
}

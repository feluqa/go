package forms

import (
	formspkg "go.feluqa.numerimondes.com/forms"

	"go.feluqa.numerimondes.com/panel/dsl/node"

	"go.feluqa.numerimondes.com/schemas"
)

// MediaField is a media-library picker; the value is an id or a list of ids.
type MediaField struct {
	FieldBase[*MediaField]
	formspkg.MultipleValues[*MediaField]
}

// Reorderable allows drag-to-reorder when multiple.
func (f *MediaField) Reorderable(state ...bool) *MediaField {
	return f.Set("reorderable", node.Enabled(state))
}

// Accept is the MIME types shown and uploadable in the picker, e.g. "image/*".
func (f *MediaField) Accept(mimes ...string) *MediaField { return f.Set("accept", mimes) }

// Variant is "inline" (default) or "preview"; single-select only.
func (f *MediaField) Variant(variant string) *MediaField {
	return f.Set("variant", schemas.OneOf(variant, []string{"inline", "preview"}, "media variant"))
}

// NewMedia creates a media library picker.
func NewMedia(name string) *MediaField {
	f := &MediaField{}

	return build(f, &f.FieldBase, "media", name, &f.MultipleValues)
}

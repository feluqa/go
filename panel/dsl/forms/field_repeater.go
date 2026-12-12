package forms

import (
	"feluqa.com/panel/dsl/node"
	"feluqa.com/panel/dsl/wire"
)

// RepeaterField is rows of sub-fields; it may nest another repeater.
type RepeaterField struct {
	FieldBase[*RepeaterField]
}

// Fields are the sub-fields making up one row.
func (f *RepeaterField) Fields(fields ...wire.Node) *RepeaterField {
	return f.Set("fields", wire.ToAnyList(fields))
}

// MaxItems caps the row count in the browser and at validation.
func (f *RepeaterField) MaxItems(max int) *RepeaterField {
	return f.Set("maxItems", max)
}

// MinItems sets the row floor in the browser and at validation.
func (f *RepeaterField) MinItems(min int) *RepeaterField {
	return f.Set("minItems", min)
}

// DefaultItems seeds this many rows when the record has no key for the repeater.
func (f *RepeaterField) DefaultItems(count int) *RepeaterField { return f.Set("defaultItems", count) }

// DefaultItemCount is DefaultItems, 0 when unset.
func (f *RepeaterField) DefaultItemCount() int {
	count, _ := f.Opts["defaultItems"].(int)

	return count
}

// Collapsible collapses each row to a one-line summary.
func (f *RepeaterField) Collapsible(state ...bool) *RepeaterField {
	return f.Set("collapsible", node.Enabled(state))
}

// Summary is the sub-field whose value titles a collapsed row.
func (f *RepeaterField) Summary(field string) *RepeaterField { return f.Set("summary", field) }

const defaultSearchLimit = 50

// NewRepeater creates a repeated group of fields.
func NewRepeater(name string) *RepeaterField {
	f := &RepeaterField{}

	return build(f, &f.FieldBase, "repeater", name)
}

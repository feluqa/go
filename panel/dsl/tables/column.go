package tables

import (
	"fmt"
	actionspkg "go.feluqa.numerimondes.com/actions"
	formspkg "go.feluqa.numerimondes.com/forms"
	actionview "go.feluqa.numerimondes.com/panel/dsl/actions"
	formsview "go.feluqa.numerimondes.com/panel/dsl/forms"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/request"
	"go.feluqa.numerimondes.com/schemas"
	"go.feluqa.numerimondes.com/support/enum"
	tablepkg "go.feluqa.numerimondes.com/tables"
	"strings"
)

// SortUsing is full control over ORDER BY: (query, "asc"|"desc") → query.
type SortUsing func(ctx *request.Ctx, query any, direction string) (any, error)

// SaveCell saves an inline edit; nil actionspkg.Effects means the default refreshTable.
type SaveCell func(ctx *actionview.ActionCtx, row tablepkg.Row, value any) (*actionspkg.Effects, error)

// Column is one table column: kind sugar sets the kind and its format metadata;
// values are formatted server-side when rows are projected. Its pure state and
// fluent methods live in tables.ColumnCore; the request-aware parts (visibility,
// wire, save) stay here.
type Column struct {
	tablepkg.ColumnCore[*Column]
	sortUsing SortUsing
	onSave    SaveCell
	visibleFn func(ctx *request.Ctx) bool
	summaries []*tablepkg.Summary[*request.Ctx]
}

// Col starts a column.
func Col(name string) *Column {
	c := &Column{}
	c.ColumnCore = *tablepkg.NewColumn[*Column](name, c)
	return c
}

// SortUsing is full control over ORDER BY; wins over SortBy.
func (c *Column) SortUsing(fn SortUsing) *Column {
	c.sortUsing = fn
	return c
}

// Visible decides per request; false excludes the column from the wire and the projection.
func (c *Column) Visible(fn func(ctx *request.Ctx) bool) *Column {
	c.visibleFn = fn
	return c
}

// Summarize adds summaries in a footer row and per row group; a second call replaces the first.
func (c *Column) Summarize(summaries ...*tablepkg.Summary[*request.Ctx]) *Column {
	for _, summary := range summaries {
		aggregate := summary.Type() == "sum" || summary.Type() == "avg" || summary.Type() == "min" || summary.Type() == "max"
		if aggregate && (strings.Contains(c.Name(), ".") || c.RelatedSpec() != nil) {
			panic(fmt.Sprintf("panel: column %q: Summary %s needs a column of the table's own query; use SummaryUsing for a relation value", c.Name(), summary.Type()))
		}
	}
	c.summaries = summaries
	return c
}

// Enum is a badge of E's cases: each value with its label and color. On an
// inline select column (SelectColumn) it is the option list instead.
func (c *Column) Enum[E enum.Enum[E]]() *Column {
	if c.EditAs() == "select" {
		return c.Options(formspkg.EnumChoices[E]()...)
	}
	return c.Badge(formsview.EnumBadges[E]())
}

// Prefix is a display node (or text) before the value.
func (c *Column) Prefix(content any) *Column {
	return c.SetAffix("prefix", formsview.AffixNode(fmt.Sprintf("column %q", c.Name()), "prefix", content))
}

// Suffix is a display node (or text) after the value.
func (c *Column) Suffix(content any) *Column {
	return c.SetAffix("suffix", formsview.AffixNode(fmt.Sprintf("column %q", c.Name()), "suffix", content))
}

// OnSave saves an inline edit; required when editable. Nil effects refresh the
// table. row is the Row or, on a TableFor table, the model record loaded
// inside the table's scope; value is the validated cell value as V (a value
// that does not fit V answers 422 on the column).
func (c *Column) OnSave[T, V any](fn func(ctx *actionview.ActionCtx, row T, value V) (*actionspkg.Effects, error)) *Column {
	c.NoteRecordType(typedOn[T](), false)
	name := c.Name()
	c.onSave = func(ctx *actionview.ActionCtx, row tablepkg.Row, value any) (*actionspkg.Effects, error) {
		typed, err := formspkg.DecodeAs[V](ctx.Ctx, value, name)
		if err != nil {
			return nil, err
		}

		return fn(ctx, tablepkg.RecordAs[T](row), typed)
	}

	return c
}

// IsVisible reports Hidden and Visible for the request.
func (c *Column) IsVisible(ctx *request.Ctx) bool {
	return !c.IsAlwaysHidden() && (c.visibleFn == nil || c.visibleFn(ctx))
}

// SortClosure is SortUsing, nil when unset.
func (c *Column) SortClosure() SortUsing { return c.sortUsing }

// cellRules are the edit rules plus, for an inline select, `in` over its options.
func (c *Column) CellRules() []string {
	if c.EditAs() != "select" || len(c.EditOptions()) == 0 {
		return c.EditRules()
	}
	core := &formsview.FieldCore{Kind: "select", Opts: map[string]any{"options": c.EditOptions()}}

	return formsview.WithOptionsRule(core, c.EditRules())
}

// SaveClosure is OnSave, nil when unset.
func (c *Column) SaveClosure() SaveCell { return c.onSave }

// Summaries are the column's summaries.
func (c *Column) Summaries() []*tablepkg.Summary[*request.Ctx] { return c.summaries }

// Wire is the sparse wire shape: only what was set.
func (c *Column) Wire(ctx *request.Ctx) (any, error) {
	if c.KindName() == "group" {
		if err := c.assertGroup(); err != nil {
			return nil, err
		}
	}
	out := c.ColumnCore.WireOptions(ctx.Text)
	if len(c.summaries) > 0 {
		out["summaries"] = c.summaries
	}
	editable, err := c.editableWire(ctx)
	if err != nil {
		return nil, err
	}
	if editable != nil {
		out["editable"] = editable
	}

	return wire.Materialize(ctx, out)
}

func (c *Column) editableWire(ctx *request.Ctx) (map[string]any, error) {
	editInput := c.EditInput()
	if len(editInput) > 0 && c.EditAs() == "" {
		return nil, fmt.Errorf("column %q: Step requires NumberInput", c.Name())
	}
	if c.EditAs() == "" {
		return nil, nil
	}
	if c.FormatClosure() != nil {
		return nil, fmt.Errorf("column %q: formatting an inline-editable cell is unsupported, use Prefix/Suffix instead", c.Name())
	}
	if c.RelatedSpec() != nil {
		return nil, fmt.Errorf("column %q: a Related column is read-only", c.Name())
	}
	if err := formsview.CheckColumnRules(ctx, c.Name(), c.EditRules()); err != nil {
		return nil, err
	}
	editable := map[string]any{"as": c.EditAs()}
	if constraints := schemas.ToConstraints(c.EditRules()); len(constraints) > 0 {
		editable["constraints"] = constraints
	}
	if editOptions := c.EditOptions(); len(editOptions) > 0 {
		editable["options"] = editOptions
	}
	if len(editInput) > 0 {
		editable["input"] = editInput
	}

	return editable, nil
}

func (c *Column) assertGroup() error {
	fail := func(name, message string) error { return fmt.Errorf("column %q: %s", name, message) }
	switch {
	case len(c.GroupColumns()) == 0:
		return fail(c.Name(), "Group requires at least one child column")
	case c.CopyableSpec() != nil:
		return fail(c.Name(), "Copyable is not supported on a group column")
	case c.IsEditable():
		return fail(c.Name(), "editable is not supported on a group column")
	case c.IsSortable():
		return fail(c.Name(), "Sortable is not supported on a group column; put it on a child")
	case c.IsIndividuallySearchable():
		return fail(c.Name(), "IndividuallySearchable is not supported on a group column; put it on a child")
	case len(c.summaries) > 0:
		return fail(c.Name(), "Summarize is not supported on a group column; put it on a child")
	}
	for _, child := range c.GroupColumns() {
		switch {
		case child.KindName() == "group" || len(child.GroupColumns()) > 0:
			return fail(child.Name(), "nested group is not supported")
		case child.IsEditable():
			return fail(child.Name(), "editable is not supported inside a group")
		case child.IsIndividuallySearchable():
			return fail(child.Name(), "IndividuallySearchable is not supported inside a group")
		}
	}

	return nil
}

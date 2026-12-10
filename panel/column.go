package panel

import (
	"fmt"
	"strings"

	actionspkg "go.feluqa.numerimondes.com/actions"
	formspkg "go.feluqa.numerimondes.com/forms"

	"go.feluqa.numerimondes.com/schemas"
	"go.feluqa.numerimondes.com/support/enum"
	tablepkg "go.feluqa.numerimondes.com/tables"
)

// SortUsing is full control over ORDER BY: (query, "asc"|"desc") → query.
type SortUsing func(ctx *Ctx, query any, direction string) (any, error)

// SaveCell saves an inline edit; nil actionspkg.Effects means the default refreshTable.
type SaveCell func(ctx *ActionCtx, row tablepkg.Row, value any) (*actionspkg.Effects, error)

// Column is one table column: kind sugar sets the kind and its format metadata;
// values are formatted server-side when rows are projected. Its pure state and
// fluent methods live in tables.ColumnCore; the request-aware parts (visibility,
// wire, save) stay here.
type Column struct {
	tablepkg.ColumnCore[*Column]
	sortUsing SortUsing
	onSave    SaveCell
	visibleFn func(ctx *Ctx) bool
	summaries []*Summary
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
func (c *Column) Visible(fn func(ctx *Ctx) bool) *Column {
	c.visibleFn = fn
	return c
}

// Summarize adds summaries in a footer row and per row group; a second call replaces the first.
func (c *Column) Summarize(summaries ...*Summary) *Column {
	for _, summary := range summaries {
		aggregate := summary.kind == "sum" || summary.kind == "avg" || summary.kind == "min" || summary.kind == "max"
		if aggregate && (strings.Contains(c.Name(), ".") || c.RelatedSpec() != nil) {
			panic(fmt.Sprintf("panel: column %q: Summary %s needs a column of the table's own query; use SummaryUsing for a relation value", c.Name(), summary.kind))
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
	return c.Badge(EnumBadges[E]())
}

// Prefix is a display node (or text) before the value.
func (c *Column) Prefix(content any) *Column {
	return c.SetAffix("prefix", affixNode(fmt.Sprintf("column %q", c.Name()), "prefix", content))
}

// Suffix is a display node (or text) after the value.
func (c *Column) Suffix(content any) *Column {
	return c.SetAffix("suffix", affixNode(fmt.Sprintf("column %q", c.Name()), "suffix", content))
}

// OnSave saves an inline edit; required when editable. Nil effects refresh the
// table. row is the Row or, on a TableFor table, the model record loaded
// inside the table's scope; value is the validated cell value as V (a value
// that does not fit V answers 422 on the column).
func (c *Column) OnSave[T, V any](fn func(ctx *ActionCtx, row T, value V) (*actionspkg.Effects, error)) *Column {
	c.NoteRecordType(typedOn[T](), false)
	name := c.Name()
	c.onSave = func(ctx *ActionCtx, row tablepkg.Row, value any) (*actionspkg.Effects, error) {
		typed, err := formspkg.DecodeAs[V](ctx.Ctx, value, name)
		if err != nil {
			return nil, err
		}

		return fn(ctx, tablepkg.RecordAs[T](row), typed)
	}

	return c
}

// IsVisible reports Hidden and Visible for the request.
func (c *Column) IsVisible(ctx *Ctx) bool {
	return !c.IsAlwaysHidden() && (c.visibleFn == nil || c.visibleFn(ctx))
}

// SortClosure is SortUsing, nil when unset.
func (c *Column) SortClosure() SortUsing { return c.sortUsing }

// cellRules are the edit rules plus, for an inline select, `in` over its options.
func (c *Column) cellRules() []string {
	if c.EditAs() != "select" || len(c.EditOptions()) == 0 {
		return c.EditRules()
	}
	core := &fieldCore{kind: "select", opts: map[string]any{"options": c.EditOptions()}}

	return withOptionsRule(core, c.EditRules())
}

// SaveClosure is OnSave, nil when unset.
func (c *Column) SaveClosure() SaveCell { return c.onSave }

// Summaries are the column's summaries.
func (c *Column) Summaries() []*Summary { return c.summaries }

// Wire is the sparse wire shape: only what was set.
func (c *Column) Wire(ctx *Ctx) (any, error) {
	out := map[string]any{"name": c.Name()}
	setIf(out, "label", ctx.Text(c.LabelText()))
	setIf(out, "kind", c.KindName())
	if sortable := c.SortableOption(); sortable != nil {
		out["sortable"] = *sortable
	}
	if searchable := c.SearchableOption(); searchable != nil {
		out["searchable"] = *searchable
	}
	if colSearch := c.ColumnSearchOption(); colSearch != nil {
		out["columnSearchable"] = *colSearch
	}
	toggleable, hiddenDefault := c.ToggleOption()
	if toggleable != nil {
		out["toggleable"] = *toggleable
		if hiddenDefault {
			out["hiddenByDefault"] = true
		}
	}
	setIf(out, "align", c.AlignValue())
	if icon := c.IconValue(); icon != nil {
		out["icon"] = icon
	}
	setIf(out, "width", c.WidthValue())
	if c.IsSticky() {
		out["sticky"] = true
	}
	if wrap := c.WrapOption(); wrap != nil {
		out["wrap"] = *wrap
	}
	if noWrap := c.NoWrapOption(); noWrap != nil && *noWrap {
		out["noWrap"] = true
	}
	if lineClamp := c.LineClampCount(); lineClamp > 0 {
		out["lineClamp"] = lineClamp
	}
	setIf(out, "tooltip", ctx.Text(c.TooltipText()))
	setIf(out, "description", ctx.Text(c.DescriptionText()))
	for key, on := range map[string]bool{"emphasized": c.IsEmphasized(), "muted": c.IsMuted(), "uppercase": c.IsUppercase(), "translatable": c.IsTranslatable()} {
		if on {
			out[key] = true
		}
	}
	if copyable := c.CopyableSpec(); copyable != nil {
		out["copyable"] = copyable
	}
	for k, v := range c.KindMeta() {
		out[k] = v
	}
	for k, v := range c.Affixes() {
		out[k] = v
	}
	if c.KindName() == "group" {
		if err := c.assertGroup(); err != nil {
			return nil, err
		}
		out["columns"] = c.GroupColumns()
	}
	if spec := c.ExportSpec(); spec != nil {
		exportSpec := map[string]any{}
		setIf(exportSpec, "label", spec.Label)
		if spec.Disabled {
			exportSpec["on"] = false
		}
		out["export"] = exportSpec
	}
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

	return materialize(ctx, out)
}

func (c *Column) editableWire(ctx *Ctx) (map[string]any, error) {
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
	if err := checkColumnRules(ctx, c.Name(), c.EditRules()); err != nil {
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

// SummaryUsing computes a custom summary from the filtered query.
type SummaryUsing func(ctx *Ctx, query any) (any, error)

// Summary is one summary under a table column.
type Summary struct {
	kind, label string
	using       SummaryUsing
}

// SummarySum is the sum of the column over every matching row.
func SummarySum(label ...string) *Summary { return &Summary{kind: "sum", label: orDefault(label, "")} }

// SummaryAvg is the average of the column.
func SummaryAvg(label ...string) *Summary { return &Summary{kind: "avg", label: orDefault(label, "")} }

// SummaryMin is the smallest value of the column.
func SummaryMin(label ...string) *Summary { return &Summary{kind: "min", label: orDefault(label, "")} }

// SummaryMax is the largest value of the column.
func SummaryMax(label ...string) *Summary { return &Summary{kind: "max", label: orDefault(label, "")} }

// SummaryCount is the number of matching rows.
func SummaryCount(label ...string) *Summary {
	return &Summary{kind: "count", label: orDefault(label, "")}
}

// SummaryCustom is a custom summary: fn gets the filtered query and returns a number or text.
func SummaryCustom(fn SummaryUsing, label string) *Summary {
	return &Summary{kind: "custom", label: label, using: fn}
}

// Type is sum, avg, min, max, count or custom.
func (s *Summary) Type() string { return s.kind }

// Closure is the custom function, nil for a built-in.
func (s *Summary) Closure() SummaryUsing { return s.using }

// Wire implements Node.
func (s *Summary) Wire(*Ctx) (any, error) {
	out := map[string]any{"type": s.kind}
	setIf(out, "label", s.label)

	return out, nil
}

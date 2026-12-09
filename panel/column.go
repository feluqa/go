package panel

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"go.feluqa.numerimondes.com/schemas"
	"go.feluqa.numerimondes.com/support/enum"
)

// Row is one table row as the driver loaded it.
type Row = map[string]any

// RowFunc computes a per-row value server-side.
type RowFunc func(row Row) any

// SortUsing is full control over ORDER BY: (query, "asc"|"desc") → query.
type SortUsing func(ctx *Ctx, query any, direction string) (any, error)

// SaveCell saves an inline edit; nil Effects means the default refreshTable.
type SaveCell func(ctx *ActionCtx, row Row, value any) (*Effects, error)

// ColumnExport is how a column lands in an ExportAction file.
type ColumnExport struct {
	// Label is the file's header for this column.
	Label string
	// As replaces the on-screen value: (value, row) → cell, value before formatting.
	As func(value any, row Row) any
	// Disabled leaves the column unticked in the export dialog.
	Disabled bool
}

// RelatedColumn reads a column of a related record: the driver loads it with
// one whereIn, sorts with a subquery and searches with exists.
type RelatedColumn struct {
	// Relation is the relation name on the table's model (e.g. "author").
	Relation string
	// Table is the related table (e.g. "users").
	Table string
	// Column is the related column shown (e.g. "name").
	Column string
	// ForeignKey is the local key column for belongs-to (e.g. "author_id"), or the
	// related table's key column for has-one.
	ForeignKey string
	// OwnerKey is the related table's key for belongs-to (default "id"), or the
	// local key for has-one (default "id").
	OwnerKey string
	// HasOne flips the direction: the related table holds the foreign key.
	HasOne bool
}

// Column is one table column: kind sugar sets the kind and its format metadata;
// values are formatted server-side when rows are projected.
type Column struct {
	name          string
	label, kind   string
	sortable      *bool
	sortBy        string
	sortUsing     SortUsing
	searchable    *bool
	colSearch     *bool
	toggleable    *bool
	hiddenDefault bool
	align         string
	icon          map[string]any
	width         string
	sticky        bool
	wrap          *bool
	noWrap        *bool
	lineClamp     int
	tooltip       string
	tooltipFn     RowFunc
	description   string
	descriptionFn RowFunc
	emphasized    bool
	muted         bool
	uppercase     bool
	translatable  bool
	formatUsing   func(value any, row Row) any
	linkFn        func(row Row) string
	copyable      map[string]any
	kindMeta      map[string]any
	group         []*Column
	affixes       map[string]any
	alwaysHidden  bool
	visibleFn     func(ctx *Ctx) bool
	editAs        string
	editInput     map[string]any
	editOptions   []any
	editRules     []string
	onSave        SaveCell
	export        *ColumnExport
	summaries     []*Summary
	related       *RelatedColumn
	computed      bool
	// rowType is the record type a typed callback takes, nil for Row.
	rowType reflect.Type
	// displayTyped: a typed callback shapes the shown cell (format, tooltip,
	// description), so listing rows need their records.
	displayTyped bool
}

// Col starts a column.
func Col(name string) *Column {
	return &Column{name: name, kindMeta: map[string]any{}, affixes: map[string]any{}, editInput: map[string]any{}}
}

// Name is the column's name: its key in the row.
func (c *Column) Name() string { return c.name }

// Label is the header text; a humanized name when unset.
func (c *Column) Label(label string) *Column {
	c.label = label

	return c
}

// LabelText is the label, empty when unset.
func (c *Column) LabelText() string { return c.label }

// Kind is the raw kind; prefer a kind method (Money, Badge, Image…).
func (c *Column) Kind(kind string) *Column {
	c.kind = kind

	return c
}

// KindName is the column's kind, empty when unset.
func (c *Column) KindName() string { return c.kind }

// Sortable allows sorting by this column.
func (c *Column) Sortable(state ...bool) *Column {
	on := flag(state)
	c.sortable = &on

	return c
}

// SortBy sorts by another field.
func (c *Column) SortBy(field string) *Column {
	c.sortBy = field

	return c
}

// SortUsing is full control over ORDER BY; wins over SortBy.
func (c *Column) SortUsing(fn SortUsing) *Column {
	c.sortUsing = fn

	return c
}

// Searchable includes the column in the table's global search.
func (c *Column) Searchable(state ...bool) *Column {
	on := flag(state)
	c.searchable = &on

	return c
}

// IndividuallySearchable adds a per-column search input.
func (c *Column) IndividuallySearchable(state ...bool) *Column {
	on := flag(state)
	c.colSearch = &on

	return c
}

// Toggleable lets the user show/hide the column; hiddenByDefault sets the initial state.
func (c *Column) Toggleable(toggleable bool, hiddenByDefault ...bool) *Column {
	c.toggleable = &toggleable
	c.hiddenDefault = len(hiddenByDefault) > 0 && hiddenByDefault[0]

	return c
}

// Hidden excludes the column from the wire and the projection.
func (c *Column) Hidden() *Column {
	c.alwaysHidden = true

	return c
}

// Visible decides per request; false excludes the column from the wire and the projection.
func (c *Column) Visible(fn func(ctx *Ctx) bool) *Column {
	c.visibleFn = fn

	return c
}

// Align is the cell and header alignment: left, center, right.
func (c *Column) Align(align string) *Column {
	c.align = oneOf(align, []string{"left", "center", "right"}, "column align")

	return c
}

// Icon is a fixed icon beside every value.
func (c *Column) Icon(name string, position ...string) *Column {
	c.icon = iconWire(name, position)

	return c
}

// Width is a CSS width, e.g. "120px".
func (c *Column) Width(width string) *Column {
	c.width = width

	return c
}

// Sticky pins the column to the left edge; sticky columns must lead the list.
func (c *Column) Sticky(state ...bool) *Column {
	c.sticky = flag(state)

	return c
}

// Wrap wraps onto multiple lines.
func (c *Column) Wrap() *Column {
	on := true
	c.wrap, c.noWrap, c.lineClamp = &on, nil, 0

	return c
}

// Truncate truncates with an ellipsis.
func (c *Column) Truncate() *Column {
	off := false
	c.wrap, c.noWrap, c.lineClamp = &off, nil, 0

	return c
}

// NoWrap keeps one line that may overflow.
func (c *Column) NoWrap(state ...bool) *Column {
	on := flag(state)
	c.noWrap = &on
	if on {
		c.wrap, c.lineClamp = nil, 0
	}

	return c
}

// LineClamp wraps onto at most N lines.
func (c *Column) LineClamp(lines int) *Column {
	if lines < 1 {
		panic(fmt.Sprintf("panel: column %q: LineClamp needs at least 1 line, got %d", c.name, lines))
	}
	c.lineClamp, c.wrap, c.noWrap = lines, nil, nil

	return c
}

// Tooltip is a static tooltip.
func (c *Column) Tooltip(text string) *Column {
	c.tooltip = text

	return c
}

// TooltipUsing is a per-row tooltip resolved server-side, from the Row or,
// on a TableFor table, the model record.
func (c *Column) TooltipUsing[T, R any](fn func(row T) R) *Column {
	c.typedOn(typedOn[T](), true)
	c.tooltipFn = func(row Row) any { return fn(rowAs[T](row)) }

	return c
}

// Description is a static muted second line.
func (c *Column) Description(text string) *Column {
	c.description = text

	return c
}

// DescriptionUsing is a per-row muted second line resolved server-side, from
// the Row or, on a TableFor table, the model record.
func (c *Column) DescriptionUsing[T, R any](fn func(row T) R) *Column {
	c.typedOn(typedOn[T](), true)
	c.descriptionFn = func(row Row) any { return fn(rowAs[T](row)) }

	return c
}

// Translatable reads the cell from the record's locale map.
func (c *Column) Translatable(state ...bool) *Column {
	c.translatable = flag(state)

	return c
}

// Emphasized is primary link-style text.
func (c *Column) Emphasized(state ...bool) *Column {
	c.emphasized = flag(state)

	return c
}

// Muted is small muted text.
func (c *Column) Muted(state ...bool) *Column {
	c.muted = flag(state)

	return c
}

// Uppercase is uppercase with wide tracking.
func (c *Column) Uppercase(state ...bool) *Column {
	c.uppercase = flag(state)

	return c
}

// FormatUsing is a server-side formatter (value, row) → display; it replaces
// kind formatting. row is the Row or, on a TableFor table, the model record.
func (c *Column) FormatUsing[T any](fn func(value any, row T) any) *Column {
	c.typedOn(typedOn[T](), true)
	c.formatUsing = func(value any, row Row) any { return fn(value, rowAs[T](row)) }

	return c
}

// Export is how the column lands in an ExportAction file.
func (c *Column) Export(spec ColumnExport) *Column {
	c.export = &spec

	return c
}

// Summarize adds summaries in a footer row and per row group; a second call replaces the first.
func (c *Column) Summarize(summaries ...*Summary) *Column {
	for _, summary := range summaries {
		aggregate := summary.kind == "sum" || summary.kind == "avg" || summary.kind == "min" || summary.kind == "max"
		if aggregate && (strings.Contains(c.name, ".") || c.related != nil) {
			panic(fmt.Sprintf("panel: column %q: Summary %s needs a column of the table's own query; use SummaryUsing for a relation value", c.name, summary.kind))
		}
	}
	c.summaries = summaries

	return c
}

// Copyable adds a copy-to-clipboard button next to the value.
func (c *Column) Copyable(message ...string) *Column {
	c.copyable = copyableWire(message)

	return c
}

func (c *Column) kindWith(kind string, meta map[string]any) *Column {
	c.kind = kind
	for k, v := range meta {
		c.kindMeta[k] = v
	}

	return c
}

// Date is the date kind, formatted server-side (default "Y-m-d").
func (c *Column) Date(format ...string) *Column { return c.kindWith("date", formatMeta(format)) }

// Datetime is the date-time kind (default "Y-m-d H:i:s").
func (c *Column) Datetime(format ...string) *Column {
	return c.kindWith("datetime", formatMeta(format))
}

// Time is the time kind (default "H:i").
func (c *Column) Time(format ...string) *Column { return c.kindWith("time", formatMeta(format)) }

// Number is the number kind; decimals format it server-side.
func (c *Column) Number(decimals ...int) *Column {
	meta := map[string]any{}
	if len(decimals) > 0 {
		meta["decimals"] = decimals[0]
	}

	return c.kindWith("number", meta)
}

// Money is money from minor units: 1999 → "19.99 USD".
func (c *Column) Money(currency string) *Column {
	return c.kindWith("money", map[string]any{"currency": currency})
}

// Boolean is a boolean icon with optional icon and color overrides.
func (c *Column) Boolean(style ...BooleanStyle) *Column {
	meta := booleanMeta(style)
	if len(meta) == 0 {
		return c.kindWith("boolean", nil)
	}

	return c.kindWith("boolean", map[string]any{"boolean": meta})
}

// Badge is a colored badge from a value → {Label, Color} map (EnumBadges for an enum).
func (c *Column) Badge(badges Badges) *Column {
	return c.kindWith("badge", map[string]any{"badge": badgeMeta(badges)})
}

// Enum is a badge of E's cases: each value with its label and color. On an
// inline select column (SelectColumn) it is the option list instead.
func (c *Column) Enum[E enum.Enum[E]]() *Column {
	if c.editAs == "select" {
		return c.Options(EnumChoices[E]()...)
	}

	return c.Badge(EnumBadges[E]())
}

// IconMap is an icon per value.
func (c *Column) IconMap(icons IconMap) *Column {
	return c.kindWith("icon", map[string]any{"iconMap": icons.wire()})
}

// Image is a thumbnail image.
func (c *Column) Image() *Column { return c.Kind("image") }

// Color is a color swatch.
func (c *Column) Color() *Column { return c.Kind("color") }

// Link is the link kind: (row) → url ("" for none), optionally external with an icon.
func (c *Column) Link(url func(row Row) string, external bool, icon ...string) *Column {
	c.kind = "link"
	c.linkFn = url
	meta := map[string]any{}
	if external {
		meta["external"] = true
	}
	if len(icon) > 0 {
		meta["icon"] = icon[0]
	}
	if len(meta) > 0 {
		c.kindMeta["link"] = meta
	}

	return c
}

// Group stacks several leaf columns in one cell; sort and search belong on the children.
func (c *Column) Group(columns ...*Column) *Column {
	c.kind = "group"
	c.group = columns

	return c
}

// Square is a square shape.
func (c *Column) Square() *Column { return c.kindWith(c.kind, map[string]any{"shape": "square"}) }

// Circular is a circular shape.
func (c *Column) Circular() *Column { return c.kindWith(c.kind, map[string]any{"shape": "circular"}) }

// Rounded is a rounded shape.
func (c *Column) Rounded() *Column { return c.kindWith(c.kind, map[string]any{"shape": "rounded"}) }

// Alt is the image alt text.
func (c *Column) Alt(alt string) *Column { return c.kindWith(c.kind, map[string]any{"alt": alt}) }

// Toggle is an inline boolean toggle.
func (c *Column) Toggle() *Column {
	c.editAs, c.kind = "boolean", "boolean"

	return c
}

func (c *Column) editable(as, kind string) *Column {
	c.editAs = as
	if c.kind == "" {
		c.kind = kind
	}

	return c
}

// TextInput is an inline text input.
func (c *Column) TextInput() *Column { return c.editable("text", "text") }

// SelectColumn is an inline select.
func (c *Column) SelectColumn() *Column { return c.editable("select", "select") }

// NumberInput is an inline number input; the cell ships the raw value.
func (c *Column) NumberInput() *Column { return c.editable("number", "number") }

// Step is the inline number editor's step: > 0, a numeric string, or "any".
func (c *Column) Step(step any) *Column {
	var value any
	switch v := step.(type) {
	case string:
		if v == "any" {
			value = v
		} else if n, err := strconv.ParseFloat(v, 64); err == nil && n > 0 {
			value = n
		}
	case int:
		if v > 0 {
			value = v
		}
	case float64:
		if v > 0 {
			value = v
		}
	}
	if value == nil {
		panic("panel: Column.Step only accepts a positive number, a positive numeric string, or \"any\"")
	}
	c.editInput["step"] = value

	return c
}

// Prefix is a display node (or text) before the value.
func (c *Column) Prefix(content any) *Column {
	c.affixes["prefix"] = affixNode(fmt.Sprintf("column %q", c.name), "prefix", content)

	return c
}

// Suffix is a display node (or text) after the value.
func (c *Column) Suffix(content any) *Column {
	c.affixes["suffix"] = affixNode(fmt.Sprintf("column %q", c.name), "suffix", content)

	return c
}

// Options are the static options of an inline select.
func (c *Column) Options(choices ...Choice) *Column {
	c.editOptions = []any{}
	for _, choice := range choices {
		c.editOptions = append(c.editOptions, map[string]any{"value": phpString(choice.Value), "label": choice.Label})
	}

	return c
}

// Rules are Laravel rules checked before OnSave runs.
func (c *Column) Rules(rules ...string) *Column {
	c.editRules = schemas.AppendRules(c.name, c.editRules, rules)

	return c
}

// OnSave saves an inline edit; required when editable. Nil effects refresh the
// table. row is the Row or, on a TableFor table, the model record loaded
// inside the table's scope; value is the validated cell value as V (a value
// that does not fit V answers 422 on the column).
func (c *Column) OnSave[T, V any](fn func(ctx *ActionCtx, row T, value V) (*Effects, error)) *Column {
	c.typedOn(typedOn[T](), false)
	name := c.name
	c.onSave = func(ctx *ActionCtx, row Row, value any) (*Effects, error) {
		typed, err := decodeAs[V](ctx.Ctx, value, name)
		if err != nil {
			return nil, err
		}

		return fn(ctx, rowAs[T](row), typed)
	}

	return c
}

// Related reads the cell from a related record; read-only, sortable and searchable by the driver.
func (c *Column) Related(rel RelatedColumn) *Column {
	if rel.OwnerKey == "" {
		rel.OwnerKey = "id"
	}
	if rel.Relation == "" || rel.Table == "" || rel.Column == "" || rel.ForeignKey == "" {
		panic(fmt.Sprintf("panel: column %q: Related needs Relation, Table, Column and ForeignKey", c.name))
	}
	c.related = &rel

	return c
}

// Computed marks a column with no database column of its own (its cell comes
// from FormatUsing): a TableFor table accepts it and never selects it.
func (c *Column) Computed() *Column {
	c.computed = true

	return c
}

// IsComputed reports Computed.
func (c *Column) IsComputed() bool { return c.computed }

func (c *Column) typedOn(typ reflect.Type, display bool) {
	if typ == nil {
		return
	}
	if c.rowType != nil && c.rowType != typ {
		panic(fmt.Sprintf("panel: column %q: callbacks take %s and %s; one column reads one model", c.name, c.rowType, typ))
	}
	c.rowType = typ
	c.displayTyped = c.displayTyped || display
}

// RelatedSpec is the Related spec, nil for an own column.
func (c *Column) RelatedSpec() *RelatedColumn { return c.related }

// IsEditable reports an inline-editable column.
func (c *Column) IsEditable() bool { return c.editAs != "" }

// IsVisible reports Hidden and Visible for the request.
func (c *Column) IsVisible(ctx *Ctx) bool {
	return !c.alwaysHidden && (c.visibleFn == nil || c.visibleFn(ctx))
}

// IsSortable reports Sortable.
func (c *Column) IsSortable() bool { return c.sortable != nil && *c.sortable }

// IsSearchable reports Searchable.
func (c *Column) IsSearchable() bool { return c.searchable != nil && *c.searchable }

// IsIndividuallySearchable reports IndividuallySearchable.
func (c *Column) IsIndividuallySearchable() bool { return c.colSearch != nil && *c.colSearch }

// IsTranslatable reports Translatable.
func (c *Column) IsTranslatable() bool { return c.translatable }

// IsSticky reports Sticky.
func (c *Column) IsSticky() bool { return c.sticky }

// GroupColumns are a group's children.
func (c *Column) GroupColumns() []*Column { return c.group }

// SortField is the field ORDER BY uses: SortBy or the name.
func (c *Column) SortField() string {
	if c.sortBy != "" {
		return c.sortBy
	}

	return c.name
}

// SortClosure is SortUsing, nil when unset.
func (c *Column) SortClosure() SortUsing { return c.sortUsing }

// EditRules are the inline editor's rules.
func (c *Column) EditRules() []string { return c.editRules }

// cellRules are the edit rules plus, for an inline select, `in` over its options.
func (c *Column) cellRules() []string {
	if c.editAs != "select" || len(c.editOptions) == 0 {
		return c.editRules
	}
	core := &fieldCore{kind: "select", opts: map[string]any{"options": c.editOptions}}

	return withOptionsRule(core, c.editRules)
}

// EditAs is the inline editor kind, empty when read-only.
func (c *Column) EditAs() string { return c.editAs }

// SaveClosure is OnSave, nil when unset.
func (c *Column) SaveClosure() SaveCell { return c.onSave }

// ExportSpec is Export, nil when unset.
func (c *Column) ExportSpec() *ColumnExport { return c.export }

// Summaries are the column's summaries.
func (c *Column) Summaries() []*Summary { return c.summaries }

// KindMeta is the kind format metadata (format, decimals, currency…).
func (c *Column) KindMeta() map[string]any { return c.kindMeta }

// FormatClosure is FormatUsing, nil when unset.
func (c *Column) FormatClosure() func(any, Row) any { return c.formatUsing }

// LinkClosure is the link resolver, nil when unset.
func (c *Column) LinkClosure() func(Row) string { return c.linkFn }

// TooltipClosure is TooltipUsing, nil when unset.
func (c *Column) TooltipClosure() RowFunc { return c.tooltipFn }

// DescriptionClosure is DescriptionUsing, nil when unset.
func (c *Column) DescriptionClosure() RowFunc { return c.descriptionFn }

// Wire is the sparse wire shape: only what was set.
func (c *Column) Wire(ctx *Ctx) (any, error) {
	out := map[string]any{"name": c.name}
	setIf(out, "label", ctx.Text(c.label))
	setIf(out, "kind", c.kind)
	if c.sortable != nil {
		out["sortable"] = *c.sortable
	}
	if c.searchable != nil {
		out["searchable"] = *c.searchable
	}
	if c.colSearch != nil {
		out["columnSearchable"] = *c.colSearch
	}
	if c.toggleable != nil {
		out["toggleable"] = *c.toggleable
		if c.hiddenDefault {
			out["hiddenByDefault"] = true
		}
	}
	setIf(out, "align", c.align)
	if c.icon != nil {
		out["icon"] = c.icon
	}
	setIf(out, "width", c.width)
	if c.sticky {
		out["sticky"] = true
	}
	if c.wrap != nil {
		out["wrap"] = *c.wrap
	}
	if c.noWrap != nil && *c.noWrap {
		out["noWrap"] = true
	}
	if c.lineClamp > 0 {
		out["lineClamp"] = c.lineClamp
	}
	setIf(out, "tooltip", ctx.Text(c.tooltip))
	setIf(out, "description", ctx.Text(c.description))
	for key, on := range map[string]bool{"emphasized": c.emphasized, "muted": c.muted, "uppercase": c.uppercase, "translatable": c.translatable} {
		if on {
			out[key] = true
		}
	}
	if c.copyable != nil {
		out["copyable"] = c.copyable
	}
	for k, v := range c.kindMeta {
		out[k] = v
	}
	for k, v := range c.affixes {
		out[k] = v
	}
	if c.kind == "group" {
		if err := c.assertGroup(); err != nil {
			return nil, err
		}
		out["columns"] = c.group
	}
	if c.export != nil {
		spec := map[string]any{}
		setIf(spec, "label", c.export.Label)
		if c.export.Disabled {
			spec["on"] = false
		}
		out["export"] = spec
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
	if len(c.editInput) > 0 && c.editAs == "" {
		return nil, fmt.Errorf("column %q: Step requires NumberInput", c.name)
	}
	if c.editAs == "" {
		return nil, nil
	}
	if c.formatUsing != nil {
		return nil, fmt.Errorf("column %q: formatting an inline-editable cell is unsupported, use Prefix/Suffix instead", c.name)
	}
	if c.related != nil {
		return nil, fmt.Errorf("column %q: a Related column is read-only", c.name)
	}
	if err := checkColumnRules(ctx, c.name, c.editRules); err != nil {
		return nil, err
	}
	editable := map[string]any{"as": c.editAs}
	if constraints := schemas.ToConstraints(c.editRules); len(constraints) > 0 {
		editable["constraints"] = constraints
	}
	if len(c.editOptions) > 0 {
		editable["options"] = c.editOptions
	}
	if len(c.editInput) > 0 {
		editable["input"] = c.editInput
	}

	return editable, nil
}

func (c *Column) assertGroup() error {
	fail := func(name, message string) error { return fmt.Errorf("column %q: %s", name, message) }
	switch {
	case len(c.group) == 0:
		return fail(c.name, "Group requires at least one child column")
	case c.copyable != nil:
		return fail(c.name, "Copyable is not supported on a group column")
	case c.IsEditable():
		return fail(c.name, "editable is not supported on a group column")
	case c.IsSortable():
		return fail(c.name, "Sortable is not supported on a group column; put it on a child")
	case c.IsIndividuallySearchable():
		return fail(c.name, "IndividuallySearchable is not supported on a group column; put it on a child")
	case len(c.summaries) > 0:
		return fail(c.name, "Summarize is not supported on a group column; put it on a child")
	}
	for _, child := range c.group {
		switch {
		case child.kind == "group" || len(child.group) > 0:
			return fail(child.name, "nested group is not supported")
		case child.IsEditable():
			return fail(child.name, "editable is not supported inside a group")
		case child.IsIndividuallySearchable():
			return fail(child.name, "IndividuallySearchable is not supported inside a group")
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

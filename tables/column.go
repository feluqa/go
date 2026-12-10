package tables

import (
	"fmt"
	"reflect"
	"strconv"

	querydata "go.feluqa.numerimondes.com/data"
	formspkg "go.feluqa.numerimondes.com/forms"
	"go.feluqa.numerimondes.com/schemas"
	supportformat "go.feluqa.numerimondes.com/support/format"
)

// ColumnCore is the pure state of one table column plus its fluent methods:
// kind sugar, sort/search/display metadata and the closures that read a Row.
// The fluent methods return the owning builder F, so a host package embeds the
// core and keeps its request-aware parts (wire, visibility, save) beside it.
type ColumnCore[F any] struct {
	self          F
	name          string
	label, kind   string
	sortable      *bool
	sortBy        string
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
	group         []F
	affixes       map[string]any
	alwaysHidden  bool
	editAs        string
	editInput     map[string]any
	editOptions   []any
	editRules     []string
	export        *ColumnExport
	related       *querydata.RelatedColumn
	computed      bool
	// rowType is the record type a typed callback takes, nil for Row.
	rowType reflect.Type
	// displayTyped: a typed callback shapes the shown cell (format, tooltip,
	// description), so listing rows need their records.
	displayTyped bool
}

// NewColumn starts a pure column core for the builder self.
func NewColumn[F any](name string, self F) *ColumnCore[F] {
	return &ColumnCore[F]{
		self:      self,
		name:      name,
		kindMeta:  map[string]any{},
		affixes:   map[string]any{},
		editInput: map[string]any{},
	}
}

// Name is the column's name: its key in the row.
func (c *ColumnCore[F]) Name() string { return c.name }

// Label is the header text; a humanized name when unset.
func (c *ColumnCore[F]) Label(label string) F {
	c.label = label

	return c.self
}

// LabelText is the label, empty when unset.
func (c *ColumnCore[F]) LabelText() string { return c.label }

// Kind is the raw kind; prefer a kind method (Money, Badge, Image…).
func (c *ColumnCore[F]) Kind(kind string) F {
	c.kind = kind

	return c.self
}

// KindName is the column's kind, empty when unset.
func (c *ColumnCore[F]) KindName() string { return c.kind }

// Sortable allows sorting by this column.
func (c *ColumnCore[F]) Sortable(state ...bool) F {
	on := colFlag(state)
	c.sortable = &on

	return c.self
}

// SortableOption is the Sortable flag, nil when unset.
func (c *ColumnCore[F]) SortableOption() *bool { return c.sortable }

// SortBy sorts by another field.
func (c *ColumnCore[F]) SortBy(field string) F {
	c.sortBy = field

	return c.self
}

// SortByField is the SortBy field, empty when unset.
func (c *ColumnCore[F]) SortByField() string { return c.sortBy }

// Searchable includes the column in the table's global search.
func (c *ColumnCore[F]) Searchable(state ...bool) F {
	on := colFlag(state)
	c.searchable = &on

	return c.self
}

// SearchableOption is the Searchable flag, nil when unset.
func (c *ColumnCore[F]) SearchableOption() *bool { return c.searchable }

// IndividuallySearchable adds a per-column search input.
func (c *ColumnCore[F]) IndividuallySearchable(state ...bool) F {
	on := colFlag(state)
	c.colSearch = &on

	return c.self
}

// ColumnSearchOption is the IndividuallySearchable flag, nil when unset.
func (c *ColumnCore[F]) ColumnSearchOption() *bool { return c.colSearch }

// Toggleable lets the user show/hide the column; hiddenByDefault sets the initial state.
func (c *ColumnCore[F]) Toggleable(toggleable bool, hiddenByDefault ...bool) F {
	c.toggleable = &toggleable
	c.hiddenDefault = len(hiddenByDefault) > 0 && hiddenByDefault[0]

	return c.self
}

// ToggleOption is the Toggleable flag and its hidden-by-default state.
func (c *ColumnCore[F]) ToggleOption() (*bool, bool) { return c.toggleable, c.hiddenDefault }

// Hidden excludes the column from the wire and the projection.
func (c *ColumnCore[F]) Hidden() F {
	c.alwaysHidden = true

	return c.self
}

// IsAlwaysHidden reports Hidden.
func (c *ColumnCore[F]) IsAlwaysHidden() bool { return c.alwaysHidden }

// Align is the cell and header alignment: left, center, right.
func (c *ColumnCore[F]) Align(align string) F {
	c.align = schemas.OneOf(align, []string{"left", "center", "right"}, "column align")

	return c.self
}

// AlignValue is the alignment, empty when unset.
func (c *ColumnCore[F]) AlignValue() string { return c.align }

// Icon is a fixed icon beside every value.
func (c *ColumnCore[F]) Icon(name string, position ...string) F {
	c.icon = schemas.IconValue(name, position)

	return c.self
}

// IconValue is the fixed icon spec, nil when unset.
func (c *ColumnCore[F]) IconValue() map[string]any { return c.icon }

// Width is a CSS width, e.g. "120px".
func (c *ColumnCore[F]) Width(width string) F {
	c.width = width

	return c.self
}

// WidthValue is the CSS width, empty when unset.
func (c *ColumnCore[F]) WidthValue() string { return c.width }

// Sticky pins the column to the left edge; sticky columns must lead the list.
func (c *ColumnCore[F]) Sticky(state ...bool) F {
	c.sticky = colFlag(state)

	return c.self
}

// Wrap wraps onto multiple lines.
func (c *ColumnCore[F]) Wrap() F {
	on := true
	c.wrap, c.noWrap, c.lineClamp = &on, nil, 0

	return c.self
}

// Truncate truncates with an ellipsis.
func (c *ColumnCore[F]) Truncate() F {
	off := false
	c.wrap, c.noWrap, c.lineClamp = &off, nil, 0

	return c.self
}

// NoWrap keeps one line that may overflow.
func (c *ColumnCore[F]) NoWrap(state ...bool) F {
	on := colFlag(state)
	c.noWrap = &on
	if on {
		c.wrap, c.lineClamp = nil, 0
	}

	return c.self
}

// WrapOption is the Wrap flag, nil when unset.
func (c *ColumnCore[F]) WrapOption() *bool { return c.wrap }

// NoWrapOption is the NoWrap flag, nil when unset.
func (c *ColumnCore[F]) NoWrapOption() *bool { return c.noWrap }

// LineClamp wraps onto at most N lines.
func (c *ColumnCore[F]) LineClamp(lines int) F {
	if lines < 1 {
		panic(fmt.Sprintf("panel: column %q: LineClamp needs at least 1 line, got %d", c.name, lines))
	}
	c.lineClamp, c.wrap, c.noWrap = lines, nil, nil

	return c.self
}

// LineClampCount is the line-clamp line count, 0 when unset.
func (c *ColumnCore[F]) LineClampCount() int { return c.lineClamp }

// Tooltip is a static tooltip.
func (c *ColumnCore[F]) Tooltip(text string) F {
	c.tooltip = text

	return c.self
}

// TooltipText is the static tooltip, empty when unset.
func (c *ColumnCore[F]) TooltipText() string { return c.tooltip }

// TooltipUsing is a per-row tooltip resolved server-side, from the Row or,
// on a TableFor table, the model record.
func (c *ColumnCore[F]) TooltipUsing[T, R any](fn func(row T) R) F {
	c.typedOn(typedRowOn[T](), true)
	c.tooltipFn = func(row Row) any { return fn(RecordAs[T](row)) }

	return c.self
}

// TooltipClosure is TooltipUsing, nil when unset.
func (c *ColumnCore[F]) TooltipClosure() RowFunc { return c.tooltipFn }

// Description is a static muted second line.
func (c *ColumnCore[F]) Description(text string) F {
	c.description = text

	return c.self
}

// DescriptionText is the static description, empty when unset.
func (c *ColumnCore[F]) DescriptionText() string { return c.description }

// DescriptionUsing is a per-row muted second line resolved server-side, from
// the Row or, on a TableFor table, the model record.
func (c *ColumnCore[F]) DescriptionUsing[T, R any](fn func(row T) R) F {
	c.typedOn(typedRowOn[T](), true)
	c.descriptionFn = func(row Row) any { return fn(RecordAs[T](row)) }

	return c.self
}

// DescriptionClosure is DescriptionUsing, nil when unset.
func (c *ColumnCore[F]) DescriptionClosure() RowFunc { return c.descriptionFn }

// Translatable reads the cell from the record's locale map.
func (c *ColumnCore[F]) Translatable(state ...bool) F {
	c.translatable = colFlag(state)

	return c.self
}

// Emphasized is primary link-style text.
func (c *ColumnCore[F]) Emphasized(state ...bool) F {
	c.emphasized = colFlag(state)

	return c.self
}

// Muted is small muted text.
func (c *ColumnCore[F]) Muted(state ...bool) F {
	c.muted = colFlag(state)

	return c.self
}

// Uppercase is uppercase with wide tracking.
func (c *ColumnCore[F]) Uppercase(state ...bool) F {
	c.uppercase = colFlag(state)

	return c.self
}

// FormatUsing is a server-side formatter (value, row) → display; it replaces
// kind formatting. row is the Row or, on a TableFor table, the model record.
func (c *ColumnCore[F]) FormatUsing[T any](fn func(value any, row T) any) F {
	c.typedOn(typedRowOn[T](), true)
	c.formatUsing = func(value any, row Row) any { return fn(value, RecordAs[T](row)) }

	return c.self
}

// Export is how the column lands in an ExportAction file.
func (c *ColumnCore[F]) Export(spec ColumnExport) F {
	c.export = &spec

	return c.self
}

// Copyable adds a copy-to-clipboard button next to the value.
func (c *ColumnCore[F]) Copyable(message ...string) F {
	c.copyable = schemas.CopyableOptions(message)

	return c.self
}

// CopyableSpec is the copy-to-clipboard spec, nil when unset.
func (c *ColumnCore[F]) CopyableSpec() map[string]any { return c.copyable }

// SetAffix stores a display node (or text) before or after the value; hosts
// wrap their own node validation around it.
func (c *ColumnCore[F]) SetAffix(key string, node any) F {
	c.affixes[key] = node

	return c.self
}

// Affixes are the prefix and suffix display nodes.
func (c *ColumnCore[F]) Affixes() map[string]any { return c.affixes }

func (c *ColumnCore[F]) kindWith(kind string, meta map[string]any) F {
	c.kind = kind
	for k, v := range meta {
		c.kindMeta[k] = v
	}

	return c.self
}

// Date is the date kind, formatted server-side (default "Y-m-d").
func (c *ColumnCore[F]) Date(format ...string) F { return c.kindWith("date", kindFormatMeta(format)) }

// Datetime is the date-time kind (default "Y-m-d H:i:s").
func (c *ColumnCore[F]) Datetime(format ...string) F {
	return c.kindWith("datetime", kindFormatMeta(format))
}

// Time is the time kind (default "H:i").
func (c *ColumnCore[F]) Time(format ...string) F { return c.kindWith("time", kindFormatMeta(format)) }

// Number is the number kind; decimals format it server-side.
func (c *ColumnCore[F]) Number(decimals ...int) F {
	meta := map[string]any{}
	if len(decimals) > 0 {
		meta["decimals"] = decimals[0]
	}

	return c.kindWith("number", meta)
}

// Money is money from minor units: 1999 → "19.99 USD".
func (c *ColumnCore[F]) Money(currency string) F {
	return c.kindWith("money", map[string]any{"currency": currency})
}

// Boolean is a boolean icon with optional icon and color overrides.
func (c *ColumnCore[F]) Boolean(style ...schemas.BooleanStyle) F {
	meta := schemas.BooleanValues(style)
	if len(meta) == 0 {
		return c.kindWith("boolean", nil)
	}

	return c.kindWith("boolean", map[string]any{"boolean": meta})
}

// Badge is a colored badge from a value → {Label, Color} map (EnumBadges for an enum).
func (c *ColumnCore[F]) Badge(badges schemas.Badges) F {
	return c.kindWith("badge", map[string]any{"badge": schemas.BadgeValues(badges)})
}

// IconMap is an icon per value.
func (c *ColumnCore[F]) IconMap(icons schemas.IconMap) F {
	return c.kindWith("icon", map[string]any{"iconMap": icons.Wire()})
}

// Image is a thumbnail image.
func (c *ColumnCore[F]) Image() F { return c.Kind("image") }

// Color is a color swatch.
func (c *ColumnCore[F]) Color() F { return c.Kind("color") }

// Link is the link kind: (row) → url ("" for none), optionally external with an icon.
func (c *ColumnCore[F]) Link(url func(row Row) string, external bool, icon ...string) F {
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

	return c.self
}

// Group stacks several leaf columns in one cell; sort and search belong on the children.
func (c *ColumnCore[F]) Group(columns ...F) F {
	c.kind = "group"
	c.group = columns

	return c.self
}

// Square is a square shape.
func (c *ColumnCore[F]) Square() F { return c.kindWith(c.kind, map[string]any{"shape": "square"}) }

// Circular is a circular shape.
func (c *ColumnCore[F]) Circular() F { return c.kindWith(c.kind, map[string]any{"shape": "circular"}) }

// Rounded is a rounded shape.
func (c *ColumnCore[F]) Rounded() F { return c.kindWith(c.kind, map[string]any{"shape": "rounded"}) }

// Alt is the image alt text.
func (c *ColumnCore[F]) Alt(alt string) F { return c.kindWith(c.kind, map[string]any{"alt": alt}) }

// Toggle is an inline boolean toggle.
func (c *ColumnCore[F]) Toggle() F {
	c.editAs, c.kind = "boolean", "boolean"

	return c.self
}

func (c *ColumnCore[F]) editable(as, kind string) F {
	c.editAs = as
	if c.kind == "" {
		c.kind = kind
	}

	return c.self
}

// TextInput is an inline text input.
func (c *ColumnCore[F]) TextInput() F { return c.editable("text", "text") }

// SelectColumn is an inline select.
func (c *ColumnCore[F]) SelectColumn() F { return c.editable("select", "select") }

// NumberInput is an inline number input; the cell ships the raw value.
func (c *ColumnCore[F]) NumberInput() F { return c.editable("number", "number") }

// Step is the inline number editor's step: > 0, a numeric string, or "any".
func (c *ColumnCore[F]) Step(step any) F {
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

	return c.self
}

// Options are the static options of an inline select.
func (c *ColumnCore[F]) Options(choices ...formspkg.Choice) F {
	c.editOptions = []any{}
	for _, choice := range choices {
		c.editOptions = append(c.editOptions, map[string]any{"value": supportformat.ToString(choice.Value), "label": choice.Label})
	}

	return c.self
}

// Rules are Laravel rules checked before OnSave runs.
func (c *ColumnCore[F]) Rules(rules ...string) F {
	c.editRules = schemas.AppendRules(c.name, c.editRules, rules)

	return c.self
}

// Related reads the cell from a related record; read-only, sortable and searchable by the driver.
func (c *ColumnCore[F]) Related(rel querydata.RelatedColumn) F {
	if rel.OwnerKey == "" {
		rel.OwnerKey = "id"
	}
	if rel.Relation == "" || rel.Table == "" || rel.Column == "" || rel.ForeignKey == "" {
		panic(fmt.Sprintf("panel: column %q: Related needs Relation, Table, Column and ForeignKey", c.name))
	}
	c.related = &rel

	return c.self
}

// Computed marks a column with no database column of its own (its cell comes
// from FormatUsing): a TableFor table accepts it and never selects it.
func (c *ColumnCore[F]) Computed() F {
	c.computed = true

	return c.self
}

// IsComputed reports Computed.
func (c *ColumnCore[F]) IsComputed() bool { return c.computed }

// RelatedSpec is the Related spec, nil for an own column.
func (c *ColumnCore[F]) RelatedSpec() *querydata.RelatedColumn { return c.related }

// IsEditable reports an inline-editable column.
func (c *ColumnCore[F]) IsEditable() bool { return c.editAs != "" }

// IsSortable reports Sortable.
func (c *ColumnCore[F]) IsSortable() bool { return c.sortable != nil && *c.sortable }

// IsSearchable reports Searchable.
func (c *ColumnCore[F]) IsSearchable() bool { return c.searchable != nil && *c.searchable }

// IsIndividuallySearchable reports IndividuallySearchable.
func (c *ColumnCore[F]) IsIndividuallySearchable() bool { return c.colSearch != nil && *c.colSearch }

// IsTranslatable reports Translatable.
func (c *ColumnCore[F]) IsTranslatable() bool { return c.translatable }

// IsEmphasized reports Emphasized.
func (c *ColumnCore[F]) IsEmphasized() bool { return c.emphasized }

// IsMuted reports Muted.
func (c *ColumnCore[F]) IsMuted() bool { return c.muted }

// IsUppercase reports Uppercase.
func (c *ColumnCore[F]) IsUppercase() bool { return c.uppercase }

// IsSticky reports Sticky.
func (c *ColumnCore[F]) IsSticky() bool { return c.sticky }

// GroupColumns are a group's children.
func (c *ColumnCore[F]) GroupColumns() []F { return c.group }

// SortField is the field ORDER BY uses: SortBy or the name.
func (c *ColumnCore[F]) SortField() string {
	if c.sortBy != "" {
		return c.sortBy
	}

	return c.name
}

// EditRules are the inline editor's rules.
func (c *ColumnCore[F]) EditRules() []string { return c.editRules }

// EditAs is the inline editor kind, empty when read-only.
func (c *ColumnCore[F]) EditAs() string { return c.editAs }

// EditOptions are the inline select's options.
func (c *ColumnCore[F]) EditOptions() []any { return c.editOptions }

// EditInput is the inline editor's input options (step…).
func (c *ColumnCore[F]) EditInput() map[string]any { return c.editInput }

// ExportSpec is Export, nil when unset.
func (c *ColumnCore[F]) ExportSpec() *ColumnExport { return c.export }

// KindMeta is the kind format metadata (format, decimals, currency…).
func (c *ColumnCore[F]) KindMeta() map[string]any { return c.kindMeta }

// FormatClosure is FormatUsing, nil when unset.
func (c *ColumnCore[F]) FormatClosure() func(any, Row) any { return c.formatUsing }

// LinkClosure is the link resolver, nil when unset.
func (c *ColumnCore[F]) LinkClosure() func(Row) string { return c.linkFn }

// RowType is the record type a typed callback takes, nil for Row.
func (c *ColumnCore[F]) RowType() reflect.Type { return c.rowType }

// HasTypedDisplay reports a typed callback shaping the shown cell.
func (c *ColumnCore[F]) HasTypedDisplay() bool { return c.displayTyped }

// NoteRecordType records the record type a host-typed callback takes.
func (c *ColumnCore[F]) NoteRecordType(typ reflect.Type, display bool) F {
	c.typedOn(typ, display)

	return c.self
}

func (c *ColumnCore[F]) typedOn(typ reflect.Type, display bool) {
	if typ == nil {
		return
	}
	if c.rowType != nil && c.rowType != typ {
		panic(fmt.Sprintf("panel: column %q: callbacks take %s and %s; one column reads one model", c.name, c.rowType, typ))
	}
	c.rowType = typ
	c.displayTyped = c.displayTyped || display
}

// typedRowOn is T's type when a callback is typed on a record, nil for Row.
func typedRowOn[T any]() reflect.Type {
	if reflect.TypeFor[T]() == reflect.TypeFor[Row]() {
		return nil
	}

	return reflect.TypeFor[T]()
}

func kindFormatMeta(format []string) map[string]any {
	if len(format) == 0 {
		return map[string]any{}
	}

	return map[string]any{"format": format[0]}
}

func colFlag(values []bool) bool {
	if len(values) > 0 {
		return values[0]
	}

	return true
}

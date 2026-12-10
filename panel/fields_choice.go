package panel

import (
	"fmt"
	formspkg "go.feluqa.numerimondes.com/forms"
	"go.feluqa.numerimondes.com/panel/dsl/node"
	supportformat "go.feluqa.numerimondes.com/support/format"
	"regexp"
	"time"

	"go.feluqa.numerimondes.com/support/enum"
)

var dayPattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// day accepts a Y-m-d string or a time.Time (its own zone's day).
func day(value any, method string) string {
	switch v := value.(type) {
	case time.Time:
		return v.Format("2006-01-02")
	case string:
		if dayPattern.MatchString(v) {
			return v
		}
	}
	panic(fmt.Sprintf("panel: Date.%s expects a Y-m-d string or a time.Time, got %v", method, value))
}

// DateField is a calendar day picker; the value is a Y-m-d string.
type DateField struct {
	FieldBase[*DateField]
}

// Date is a calendar day picker; the value is a Y-m-d string.
func (s *PageBuilder) Date(name string) *DateField {
	f := &DateField{}

	return build(f, &f.FieldBase, "date", name)
}

// YearPicker adds a year dropdown, bounded by MinDate/MaxDate.
func (f *DateField) YearPicker(state ...bool) *DateField {
	return f.Set("yearPicker", node.Enabled(state))
}

// MinDate is the earliest selectable day.
func (f *DateField) MinDate(date any) *DateField { return f.Set("minDate", day(date, "MinDate")) }

// MaxDate is the latest selectable day.
func (f *DateField) MaxDate(date any) *DateField { return f.Set("maxDate", day(date, "MaxDate")) }

// DatetimeField is a date and time picker.
type DatetimeField struct {
	FieldBase[*DatetimeField]
}

// Datetime is a date and time picker; the client sends a UTC instant, read in the app timezone.
func (s *PageBuilder) Datetime(name string) *DatetimeField {
	f := &DatetimeField{}

	return build(f, &f.FieldBase, "datetime", name)
}

// TimeField is a time-of-day picker.
type TimeField struct {
	FieldBase[*TimeField]
}

// Time is a time-of-day picker.
func (s *PageBuilder) Time(name string) *TimeField {
	f := &TimeField{}

	return build(f, &f.FieldBase, "time", name)
}

// MinuteStep is the minute granularity, 1-60; not with Seconds.
func (f *TimeField) MinuteStep(minutes int) *TimeField {
	if minutes < 1 || minutes > 60 {
		panic("panel: Time.MinuteStep must be between 1 and 60 minutes")
	}
	if f.Opts["seconds"] == true {
		panic("panel: Time.MinuteStep cannot be combined with Time.Seconds")
	}

	return f.Set("minuteStep", minutes)
}

// Seconds shows a seconds picker; not with MinuteStep.
func (f *TimeField) Seconds() *TimeField {
	if _, ok := f.Opts["minuteStep"]; ok {
		panic("panel: Time.Seconds cannot be combined with Time.MinuteStep")
	}

	return f.Set("seconds", true)
}

// SecondStep is the second granularity, 1-59; call Seconds first.
func (f *TimeField) SecondStep(seconds int) *TimeField {
	if f.Opts["seconds"] != true {
		panic("panel: call Time.Seconds before Time.SecondStep")
	}
	if seconds < 1 || seconds > 59 {
		panic("panel: Time.SecondStep must be between 1 and 59 seconds")
	}

	return f.Set("secondStep", seconds)
}

// DayRange is a disabled range of days, both ends inclusive; an empty end is open.
type DayRange struct {
	From, To string
}

// RangesFunc computes disabled day ranges from the declared parents.
type RangesFunc func(ctx *Ctx, deps map[string]string) ([]DayRange, error)

// DaterangeField is a date range; the value is {from, to}.
type DaterangeField struct {
	FieldBase[*DaterangeField]
	formspkg.Dependencies[*DaterangeField]
	rangesFn    RangesFunc
	initialDeps map[string]string
}

// Daterange is a date range; the value is {from, to}.
func (s *PageBuilder) Daterange(name string) *DaterangeField {
	f := &DaterangeField{}
	build(f, &f.FieldBase, "daterange", name, &f.Dependencies)
	f.beforeWire = func(ctx *Ctx) error {
		if f.rangesFn == nil {
			return nil
		}
		ranges, err := f.RangesWith(ctx, stringBag(f.initialDeps))
		if err != nil {
			return err
		}
		f.Opts["disabledRanges"] = ranges

		return nil
	}

	return f
}

// DisabledRanges is a dependsOn-driven list of disabled day ranges.
func (f *DaterangeField) DisabledRanges(fn RangesFunc) *DaterangeField {
	f.rangesFn = fn

	return f
}

// HasDisabledRanges reports a DisabledRanges closure.
func (f *DaterangeField) HasDisabledRanges() bool { return f.rangesFn != nil }

func (f *DaterangeField) seedRecord(record map[string]any) {
	f.initialDeps = DependencyValues(dependsOnFields(&f.fieldCore), record)
}

// RangesWith runs the closure on a dependency bag (declared keys only).
func (f *DaterangeField) RangesWith(ctx *Ctx, bag map[string]any) ([]map[string]any, error) {
	if f.rangesFn == nil {
		return nil, fmt.Errorf("daterange %q has no DisabledRanges closure", f.Name)
	}
	ranges, err := f.rangesFn(ctx, DependencyValues(dependsOnFields(&f.fieldCore), bag))
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, len(ranges))
	for i, r := range ranges {
		if r.From == "" && r.To == "" {
			return nil, fmt.Errorf("daterange %q: a disabled range needs at least one end", f.Name)
		}
		out[i] = map[string]any{"from": nullable(r.From), "to": nullable(r.To)}
	}

	return out, nil
}

func nullable(s string) any {
	if s == "" {
		return nil
	}

	return s
}

// DependencyValues is the dep bag every record-seeded closure sees: declared keys only,
// scalars as strings, booleans "1"/"0", empty strings dropped.
func DependencyValues[V any](declared []string, bag map[string]V) map[string]string {
	out := map[string]string{}
	for _, field := range declared {
		text, ok := scalarText(resolveDep(bag, field))
		if ok && text != "" {
			out[field] = text
		}
	}

	return out
}

func scalarText(value any) (string, bool) {
	switch v := value.(type) {
	case bool:
		if v {
			return "1", true
		}

		return "0", true
	case string:
		return v, true
	case int, int64, int32, float64, float32, uint, uint64:
		return supportformat.ToString(v), true
	}

	return "", false
}

func resolveDep[V any](bag map[string]V, field string) any {
	if v, ok := bag[field]; ok {
		return v
	}
	for i := 1; i < len(field); i++ {
		if field[i] != '.' {
			continue
		}
		parent, ok := any(bag[field[:i]]).(map[string]any)
		if !ok {
			return nil
		}

		return parent[field[i+1:]]
	}

	return nil
}

// RadioField is a fixed-option radio group.
type RadioField struct {
	FieldBase[*RadioField]
}

// Radio is a fixed-option radio group.
func (s *PageBuilder) Radio(name string) *RadioField {
	f := &RadioField{}

	return build(f, &f.FieldBase, "radio", name)
}

// Options is the fixed option list.
func (f *RadioField) Options(choices ...formspkg.Choice) *RadioField {
	return f.Set("options", formspkg.ChoicesWire(choices))
}

// Enum is E's cases as the option list.
func (f *RadioField) Enum[E enum.Enum[E]]() *RadioField {
	return f.Options(formspkg.EnumChoices[E]()...)
}

// Inline lays the options out horizontally.
func (f *RadioField) Inline(state ...bool) *RadioField { return f.Set("inline", node.Enabled(state)) }

// Boolean is the Yes/No shorthand ("1"/"0"); a no-op once Options is set.
func (f *RadioField) Boolean() *RadioField {
	if _, ok := f.Opts["options"]; ok {
		return f
	}

	return f.Options(formspkg.Opt("1", "Yes"), formspkg.Opt("0", "No"))
}

// Ternary is the Any/Yes/No filter of a boolean column; "Any" is the empty value.
func (f *RadioField) Ternary(labels ...string) *RadioField {
	if _, ok := f.Opts["options"]; ok {
		return f
	}
	names := []string{"Any", "Yes", "No"}
	copy(names, labels)
	return f.Options(formspkg.Opt("", names[0]), formspkg.Opt("1", names[1]), formspkg.Opt("0", names[2]))
}

// CheckboxListField is a checkbox per option; it submits the checked values.
type CheckboxListField struct {
	FieldBase[*CheckboxListField]
}

// CheckboxList is a checkbox per option; it submits the checked values.
func (s *PageBuilder) CheckboxList(name string) *CheckboxListField {
	f := &CheckboxListField{}

	return build(f, &f.FieldBase, "checkboxlist", name)
}

// Options is the fixed option list.
func (f *CheckboxListField) Options(choices ...formspkg.Choice) *CheckboxListField {
	return f.Set("options", formspkg.ChoicesWire(choices))
}

// Enum is E's cases as the option list.
func (f *CheckboxListField) Enum[E enum.Enum[E]]() *CheckboxListField {
	return f.Options(formspkg.EnumChoices[E]()...)
}

// ToggleButtonsField is segmented buttons, single or multiple.
type ToggleButtonsField struct {
	FieldBase[*ToggleButtonsField]
	formspkg.MultipleValues[*ToggleButtonsField]
}

// ToggleButtons is segmented buttons, single or multiple.
func (s *PageBuilder) ToggleButtons(name string) *ToggleButtonsField {
	f := &ToggleButtonsField{}

	return build(f, &f.FieldBase, "togglebuttons", name, &f.MultipleValues)
}

// Options is the fixed option list.
func (f *ToggleButtonsField) Options(choices ...formspkg.Choice) *ToggleButtonsField {
	return f.Set("options", formspkg.ChoicesWire(choices))
}

// Enum is E's cases as the option list.
func (f *ToggleButtonsField) Enum[E enum.Enum[E]]() *ToggleButtonsField {
	return f.Options(formspkg.EnumChoices[E]()...)
}

// InFilterField is a filter-bar only multi-value WHERE IN.
type InFilterField struct {
	FieldBase[*InFilterField]
}

// InFilter is a filter-bar only multi-value WHERE IN.
func (s *PageBuilder) InFilter(name string) *InFilterField {
	f := &InFilterField{}

	return build(f, &f.FieldBase, "in", name)
}

// Options is the fixed option list.
func (f *InFilterField) Options(choices ...formspkg.Choice) *InFilterField {
	return f.Set("options", formspkg.ChoicesWire(choices))
}

// Enum is E's cases as the option list.
func (f *InFilterField) Enum[E enum.Enum[E]]() *InFilterField {
	return f.Options(formspkg.EnumChoices[E]()...)
}

// CreateOption saves a creatable select's mini-form and returns the new choice.
type CreateOption func(ctx *Ctx, validated map[string]any) (formspkg.Choice, error)

// SelectField is a dropdown: static options, an async query, creatable.
type SelectField struct {
	FieldBase[*SelectField]
	Affixes[*SelectField]
	formspkg.DatabaseRules[*SelectField]
	formspkg.Dependencies[*SelectField]
	formspkg.MultipleValues[*SelectField]
	searchFn     OptionsSearch
	limit        int
	createFn     CreateOption
	createFields []Field
}

// Select is a dropdown: static options, an async query, creatable.
func (s *PageBuilder) Select(name string) *SelectField {
	f := &SelectField{}
	build(f, &f.FieldBase, "select", name, &f.Affixes, &f.DatabaseRules, &f.Dependencies, &f.MultipleValues)
	f.beforeWire = func(ctx *Ctx) error {
		if f.createFn != nil {
			f.Opts["create"] = map[string]any{"fields": includedList(ctx, f.createFields)}
		}

		return nil
	}

	return f
}

// Options is the fixed option list.
func (f *SelectField) Options(choices ...formspkg.Choice) *SelectField {
	return f.Set("options", formspkg.ChoicesWire(choices))
}

// Enum is E's cases as the option list.
func (f *SelectField) Enum[E enum.Enum[E]]() *SelectField {
	return f.Options(formspkg.EnumChoices[E]()...)
}

// Searchable makes a filterable combobox; with Search the term reaches the closure.
func (f *SelectField) Searchable(state ...bool) *SelectField {
	return f.Set("searchable", node.Enabled(state))
}

// Creatable adds a "+ Create" mini-form; using saves it and returns the new choice.
func (f *SelectField) Creatable(fields []Field, using CreateOption) *SelectField {
	f.createFn = using
	f.createFields = fields
	f.Core.AnyValue = true

	return f
}

// SearchClosure is the async options search, nil when static.
func (f *SelectField) SearchClosure() OptionsSearch { return f.searchFn }

// SearchLimitValue is the search cap.
func (f *SelectField) SearchLimitValue() int { return cmpOr(f.limit, defaultSearchLimit) }

// CreateClosure is the creatable save closure, nil when not creatable.
func (f *SelectField) CreateClosure() CreateOption { return f.createFn }

// CreateFields are the creatable mini-form's fields.
func (f *SelectField) CreateFields() []Field { return f.createFields }

// StaticOptions is the wire option list, nil for an async select.
func (f *SelectField) StaticOptions() []any {
	options, _ := f.Opts["options"].([]any)

	return options
}

func stringBag(in map[string]string) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}

	return out
}

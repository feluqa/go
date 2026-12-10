package forms

import (
	"fmt"
	formspkg "go.feluqa.numerimondes.com/forms"
	"go.feluqa.numerimondes.com/panel/dsl/node"

	"go.feluqa.numerimondes.com/panel/request"

	supportformat "go.feluqa.numerimondes.com/support/format"
	"regexp"
	"time"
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

// TimeField is a time-of-day picker.
type TimeField struct {
	FieldBase[*TimeField]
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
type RangesFunc func(ctx *request.Ctx, deps map[string]string) ([]DayRange, error)

// DaterangeField is a date range; the value is {from, to}.
type DaterangeField struct {
	FieldBase[*DaterangeField]
	formspkg.Dependencies[*DaterangeField]
	RangesFn    RangesFunc
	initialDeps map[string]string
}

// DisabledRanges is a dependsOn-driven list of disabled day ranges.
func (f *DaterangeField) DisabledRanges(fn RangesFunc) *DaterangeField {
	f.RangesFn = fn

	return f
}

// HasDisabledRanges reports a DisabledRanges closure.
func (f *DaterangeField) HasDisabledRanges() bool { return f.RangesFn != nil }

// SeedRecord initializes record-dependent values for the first render.
func (f *DaterangeField) SeedRecord(record map[string]any) {
	f.initialDeps = DependencyValues(DependsOnFields(&f.FieldCore), record)
}

// RangesWith runs the closure on a dependency bag (declared keys only).
func (f *DaterangeField) RangesWith(ctx *request.Ctx, bag map[string]any) ([]map[string]any, error) {
	if f.RangesFn == nil {
		return nil, fmt.Errorf("daterange %q has no DisabledRanges closure", f.Name)
	}
	ranges, err := f.RangesFn(ctx, DependencyValues(DependsOnFields(&f.FieldCore), bag))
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

// NewDate creates a date field.
func NewDate(name string) *DateField {
	f := &DateField{}

	return build(f, &f.FieldBase, "date", name)
}

// NewDatetime creates a date and time field.
func NewDatetime(name string) *DatetimeField {
	f := &DatetimeField{}

	return build(f, &f.FieldBase, "datetime", name)
}

// NewTime creates a time field.
func NewTime(name string) *TimeField {
	f := &TimeField{}

	return build(f, &f.FieldBase, "time", name)
}

// NewDaterange creates a date range field.
func NewDaterange(name string) *DaterangeField {
	f := &DaterangeField{}
	build(f, &f.FieldBase, "daterange", name, &f.Dependencies)
	f.beforeWire = func(ctx *request.Ctx) error {
		if f.RangesFn == nil {
			return nil
		}
		ranges, err := f.RangesWith(ctx, StringBag(f.initialDeps))
		if err != nil {
			return err
		}
		f.Opts["disabledRanges"] = ranges

		return nil
	}

	return f
}

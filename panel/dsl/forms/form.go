package forms

import "go.feluqa.numerimondes.com/support"
import (
	"encoding/json"
	"fmt"
	actionview "go.feluqa.numerimondes.com/panel/dsl/actions"
	"go.feluqa.numerimondes.com/panel/dsl/node"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/request"
	supportformat "go.feluqa.numerimondes.com/support/format"
	"reflect"
	"regexp"
	"time"
)

// FormBuilder is a form: fields and layout, a record, an OnSubmit handler.
type FormBuilder struct {
	node.Gate[*request.Ctx, *FormBuilder]
	name        string
	Children    []any
	RecordValue map[string]any
	Submit      actionview.ActionHandler
	guard       *bool
	// inputType is the typed input (FormFor, OnSubmit[F]), nil for a map.
	InputType    reflect.Type
	inputChecked bool
	// added are fields a page edit put in the form (View.Field…After): they
	// are not part of a typed form's input type.
	Added []string
}

// Name is the form's name.
func (f *FormBuilder) Name() string { return f.name }

// GuardUnsaved overrides the panel's unsaved-changes navigation guard for this form.
func (f *FormBuilder) GuardUnsaved(enabled bool) *FormBuilder {
	f.guard = &enabled

	return f
}

// SubmitHandler is the OnSubmit handler, nil when unset.
func (f *FormBuilder) SubmitHandler() actionview.ActionHandler { return f.Submit }

// ChildList returns the content children for page traversal.
func (f *FormBuilder) ChildList() []any { return f.Children }

// IncludedChildren are the children that survive their when() gates.
func (f *FormBuilder) IncludedChildren() []any { return wire.IncludedList(nil, f.Children) }

// Fields are every field the form submits, at any depth.
func (f *FormBuilder) Fields() []Field { return collectFields(f.IncludedChildren()) }

// RecordData is the record as it ships: defaults seeded, dates cut to their day,
// translatable scalars expanded to locale maps, secrets stripped.
func (f *FormBuilder) RecordData(ctx *request.Ctx) map[string]any {
	return RecordData(ctx, f.RecordValue, f.IncludedChildren())
}

// ApplySecretInput drops a secret password's null unless it is clearable.
func (f *FormBuilder) ApplySecretInput(input map[string]any) map[string]any {
	return applySecretInput(input, f.IncludedChildren())
}

// SeedSecrets lets each secret password learn what the raw record holds for it.
func (f *FormBuilder) SeedSecrets() error { return seedSecrets(f.RecordValue, f.IncludedChildren()) }

// Wire implements Node.
func (f *FormBuilder) Wire(ctx *request.Ctx) (any, error) {
	f.assertInput()
	children := f.IncludedChildren()
	if err := assertNoEmbedCollisions(children); err != nil {
		return nil, err
	}
	if err := f.SeedSecrets(); err != nil {
		return nil, err
	}
	if err := CheckRules(ctx, CollectRules(ctx, children)); err != nil {
		return nil, err
	}
	f.seedRecordDependents(ctx, children)
	options := map[string]any{"name": f.name, "children": f.Children}
	if f.guard != nil {
		options["guardUnsaved"] = *f.guard
	} else if ctx != nil && !ctx.UnsavedGuard {
		options["guardUnsaved"] = false
	}

	return wire.NewNamedNode("form", options, f.name, nil).Wire(ctx)
}

// recordSeeded is a builder whose first render reads the form's record.
type recordSeeded interface {
	SeedRecord(record map[string]any)
}

func (f *FormBuilder) seedRecordDependents(ctx *request.Ctx, children []any) {
	targets := collectAll(children, func(v any) bool {
		_, ok := v.(recordSeeded)

		return ok
	})
	if len(targets) == 0 {
		return
	}
	record := f.RecordData(ctx)
	for _, target := range targets {
		target.(recordSeeded).SeedRecord(record)
	}
}

// RecordData seeds defaults, normalizes dates and locale maps, and strips secrets.
func RecordData(ctx *request.Ctx, record map[string]any, children []any) map[string]any {
	seeded := seedDefaults(record, children)
	seeded = normalizeDates(ctx, seeded, children)
	seeded = normalizeTranslatable(ctx, seeded, children)

	return stripSecrets(seeded, children)
}

func seedSecrets(record map[string]any, children []any) error {
	top := secretFields(children)
	for _, found := range collectAll(children, isSecret) {
		if !containsPtr(top, found.(*PasswordField)) {
			return fmt.Errorf("password %q: Secret works on a top-level form field only, not inside a repeater", found.(*PasswordField).FieldName())
		}
	}
	seeded := seedDefaults(record, children)
	for _, field := range top {
		field.seedStored(seeded[field.FieldName()])
	}

	return nil
}

func isSecret(v any) bool {
	p, ok := v.(*PasswordField)

	return ok && p.secret
}

func containsPtr[T comparable](list []T, item T) bool {
	for _, x := range list {
		if x == item {
			return true
		}
	}

	return false
}

func stripSecrets(record map[string]any, children []any) map[string]any {
	out := wire.CopyMap(record)
	for _, field := range secretFields(children) {
		delete(out, field.FieldName())
	}

	return out
}

func applySecretInput(input map[string]any, children []any) map[string]any {
	out := wire.CopyMap(input)
	for _, field := range secretFields(children) {
		value, ok := out[field.FieldName()]
		if !ok {
			continue
		}
		if value == "" {
			value = nil
			out[field.FieldName()] = nil
		}
		if value == nil && !field.IsClearable() {
			delete(out, field.FieldName())
		}
	}

	return out
}

func secretFields(children []any) []*PasswordField {
	out := []*PasswordField{}
	for _, field := range TopLevelFields(children) {
		if p, ok := field.(*PasswordField); ok && p.secret {
			out = append(out, p)
		}
	}

	return out
}

// topLevelFields walks layout transparently; a container field's rows are their own level.
func TopLevelFields(nodes []any) []Field {
	out := []Field{}
	for _, child := range nodes {
		if !wire.Includes(nil, child) {
			continue
		}
		if field, ok := child.(Field); ok {
			out = append(out, field)
			continue
		}
		out = append(out, TopLevelFields(Children(child))...)
	}

	return out
}

// seedDefaults fills absent keys only: a record's explicit null stays.
func seedDefaults(record map[string]any, children []any) map[string]any {
	out := wire.CopyMap(record)
	for _, field := range TopLevelFields(children) {
		if _, ok := out[field.FieldName()]; ok {
			continue
		}
		seed := field.CoreState().DefaultValue()
		if rep, ok := field.(*RepeaterField); ok {
			seed = repeaterRows(rep)
		}
		if seed != nil {
			out[field.FieldName()] = seed
		}
	}

	return out
}

func repeaterRows(field *RepeaterField) any {
	rows := wire.AsList(field.DefaultValue())
	wanted := field.DefaultItemCount()
	if len(rows) == 0 && wanted == 0 {
		return nil
	}
	out := append([]any{}, rows...)
	for len(out) < wanted {
		out = append(out, map[string]any{})
	}

	return out
}

var instantPattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}[T ]`)

// normalizeDates cuts a date field's instant to its day in the app timezone,
// and sends a datetime field's value as a UTC instant: the client's picker
// reads a bare "Y-m-d H:i:s" in the browser's zone, so an app-local wall clock
// would shift by the zones' difference on every save.
func normalizeDates(ctx *request.Ctx, record map[string]any, children []any) map[string]any {
	out := wire.CopyMap(record)
	for _, field := range TopLevelFields(children) {
		name := field.FieldName()
		switch field.(type) {
		case *DateField:
			if t, ok := recordMoment(ctx, out[name]); ok {
				out[name] = t.In(ctx.Location()).Format("2006-01-02")
			}
		case *DatetimeField:
			if t, ok := recordMoment(ctx, out[name]); ok && !field.CoreState().IsTranslatable() {
				out[name] = t.UTC().Format(time.RFC3339)
			}
		}
	}

	return out
}

// recordMoment reads a time.Time, or a string that starts with a day; a
// string without an offset is a wall clock in the app timezone.
func recordMoment(ctx *request.Ctx, value any) (time.Time, bool) {
	switch v := value.(type) {
	case time.Time:
		return v, !v.IsZero()
	case *time.Time:
		if v == nil || v.IsZero() {
			return time.Time{}, false
		}

		return *v, true
	case string:
		if instantPattern.MatchString(v) {
			return supportformat.ParseMoment(ctx.Location(), v)
		}
	}

	return time.Time{}, false
}

// normalizeTranslatable puts a single-locale scalar into the default locale.
func normalizeTranslatable(ctx *request.Ctx, record map[string]any, children []any) map[string]any {
	out := wire.CopyMap(record)
	for _, field := range TopLevelFields(children) {
		if !field.CoreState().IsTranslatable() {
			continue
		}
		value, ok := out[field.FieldName()]
		if !ok || support.IsNil(value) {
			continue
		}
		if translations, isMap := localeMap(value); isMap {
			out[field.FieldName()] = translations
			continue
		}
		locales := map[string]any{}
		for _, locale := range ctx.ContentLocales {
			locales[locale] = nil
		}
		locales[ctx.DefaultLocale()] = value
		out[field.FieldName()] = locales
	}

	return out
}

// localeMap is a value that encodes as a JSON object, as map[string]any: a
// map[string]string, a named map type or a db.JSON wrapper of one.
func localeMap(value any) (map[string]any, bool) {
	switch v := value.(type) {
	case map[string]any:
		return v, true
	case string, bool, float64, float32, int, int64, int32, uint, uint64, json.Number:
		return nil, false
	}
	encoded, err := json.Marshal(value)
	if err != nil || len(encoded) == 0 || encoded[0] != '{' {
		return nil, false
	}
	var out map[string]any
	if json.Unmarshal(encoded, &out) != nil {
		return nil, false
	}

	return out, true
}

// ModalData is a modal query's data with date fields in its body cut to their day.
func ModalData(ctx *request.Ctx, data map[string]any, action *actionview.ActionBuilder) map[string]any {
	body := action.ModalBody()
	if body == nil || data == nil {
		return data
	}

	return normalizeDates(ctx, data, ActionSearchChildren(body))
}

// assertNoEmbedCollisions refuses an embed field that shares kind and name with
// another resolved-by-name field: the field endpoints would answer with the wrong closure.
func assertNoEmbedCollisions(children []any) error {
	fields := collectFields(children)
	owners := map[string]string{}
	for _, field := range fields {
		if key := lookupKey(field); key != "" {
			owners[key] = "the form"
		}
	}
	for _, field := range fields {
		rt, ok := field.(*RichtextField)
		if !ok {
			continue
		}
		for _, embed := range rt.embeds {
			keyed := map[string]Field{}
			for _, inner := range collectFields(wire.IncludedList(nil, embed.fields)) {
				key := lookupKey(inner)
				if key == "" {
					continue
				}
				if owner, clash := owners[key]; clash {
					return fmt.Errorf("field %q in embed %q of richtext %q shares its name with a field of %s; the field endpoints resolve by name, so rename one", inner.FieldName(), embed.kind, rt.FieldName(), owner)
				}
				keyed[key] = inner
			}
			for key := range keyed {
				owners[key] = fmt.Sprintf("embed %q", embed.kind)
			}
		}
	}

	return nil
}

func lookupKey(field Field) string {
	switch field.(type) {
	case *RelationField, *SelectField, *UploadField, *DaterangeField:
		return field.FieldKind() + ":" + field.FieldName()
	}

	return ""
}

// NewForm creates a form with its child nodes.
func NewForm(name string, children ...wire.Node) *FormBuilder {
	f := &FormBuilder{name: name, Children: wire.ToAnyList(children), RecordValue: map[string]any{}}
	f.Gate.Bind(f)

	return f
}

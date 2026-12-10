package panel

import (
	"fmt"
	formspkg "go.feluqa.numerimondes.com/forms"
	"go.feluqa.numerimondes.com/schemas"
	"go.feluqa.numerimondes.com/support"
	"go.feluqa.numerimondes.com/support/enum"
	supportformat "go.feluqa.numerimondes.com/support/format"
	"reflect"
	"strings"

	querydata "go.feluqa.numerimondes.com/data"
	"go.feluqa.numerimondes.com/tables"
	"go.laravel.com/model"
)

/* Option sources: a select or relation reads its options from a model query
(From) or a closure (Search). From also holds the submitted value to that
query: a key the query does not return fails validation, per element when
the field is multiple, with the field's DependsOn values applied. A key the
stored record already holds passes, so a saved choice the query has since
dropped does not block the save. */

// EnumBadges are enum cases as badges keyed by the stored value.
func EnumBadges[E enum.Enum[E]]() schemas.Badges {
	out := schemas.Badges{}
	for _, c := range enum.Cases[E]() {
		out[enum.Value(c)] = schemas.Badge{Label: enum.Label(c), Color: support.Color(enum.Color(c))}
	}
	return out
}

func choicesWire(choices []formspkg.Choice) []any {
	out := make([]any, 0, len(choices))
	for _, choice := range choices {
		out = append(out, formspkg.ToWire(choice))
	}
	return out
}

// OptionsSearch answers an option lookup with choices.
type OptionsSearch func(ctx *Ctx, lookup formspkg.OptionLookup) ([]formspkg.Choice, error)

// fromModel is the lookup over T's query: key and label read, the search a
// literal substring of the label, ordered by label and capped.
func fromModel[T any](query func(ctx *Ctx, deps map[string]string) *model.Builder[T], label string) OptionsSearch {
	meta := tables.ModelMetaOf(reflect.TypeFor[T]())
	if !meta.HasColumn(label) {
		panic(fmt.Sprintf("panel: From[%s]: %s has no column %q to label options with", meta.Type, meta.Name, label))
	}

	return func(ctx *Ctx, lookup formspkg.OptionLookup) ([]formspkg.Choice, error) {
		q := query(ctx, lookup.Deps).Select(meta.Key, label)
		if lookup.Keys != nil {
			keys := make([]any, len(lookup.Keys))
			for i, key := range lookup.Keys {
				keys[i] = key
			}
			q = q.WhereIn(meta.Table+"."+meta.Key, keys)
		} else {
			if lookup.Search != "" {
				q = querydata.Contains(q, meta.Table+"."+label, lookup.Search)
			}
			q = q.OrderBy(meta.Table + "." + label).Limit(cmpOr(lookup.Limit, defaultSearchLimit))
		}
		rows, err := querydata.ScanQuery(ctx, q)
		if err != nil {
			return nil, err
		}
		out := make([]formspkg.Choice, 0, len(rows))
		for _, row := range rows {
			out = append(out, formspkg.Choice{Value: supportformat.ToString(row[meta.Key]), Label: supportformat.ToString(pickTranslation(ctx, row[label]))})
		}

		return out, nil
	}
}

func cmpOr(n, fallback int) int {
	if n > 0 {
		return n
	}

	return fallback
}

func constantQuery[T any](query *model.Builder[T]) func(*Ctx, map[string]string) *model.Builder[T] {
	if query == nil {
		query = model.Query[T]()
	}

	return func(*Ctx, map[string]string) *model.Builder[T] { return query }
}

// From reads the options from a model query, labelled by a column: an async,
// searchable select whose submitted value must be a key that query returns.
func (f *SelectField) From[T any](query *model.Builder[T], label string) *SelectField {
	return f.FromUsing(constantQuery(query), label)
}

// FromUsing is From with a query built per request from the DependsOn values.
func (f *SelectField) FromUsing[T any](query func(ctx *Ctx, deps map[string]string) *model.Builder[T], label string) *SelectField {
	f.source = fromModel(query, label)

	return f.Search(f.source).Searchable()
}

// Search reads the options from a closure: the term as typed, or the keys of
// stored values to label.
func (f *SelectField) Search(fn OptionsSearch) *SelectField {
	f.searchFn = fn

	return f.Set("async", true)
}

// SearchLimit caps how many options a search returns (default 50).
func (f *SelectField) SearchLimit(n int) *SelectField {
	f.limit = n

	return f
}

// From picks a record of a model query, labelled by a column (LabelKey); the
// submitted key must be one that query returns.
func (f *RelationField) From[T any](query *model.Builder[T], label string) *RelationField {
	return f.FromUsing(constantQuery(query), label)
}

// FromUsing is From with a query built per request from the DependsOn values.
func (f *RelationField) FromUsing[T any](query func(ctx *Ctx, deps map[string]string) *model.Builder[T], label string) *RelationField {
	f.source = fromModel(query, label)
	f.queryFn = func(ctx *Ctx, deps map[string]string) (any, error) { return query(ctx, deps).Select(), nil }

	return f.LabelKey(label)
}

// sourceRule is the rule that holds a key to its field's source.
const sourceRule = "feluqa_source"

// bindSources adds the source check to every field read From a query. A key
// the stored records already contain under the field passes unchecked, so a
// saved choice the query does not return (archived, deleted) remains valid.
func bindSources(ctx *Ctx, rules map[string][]string, children []any, records []any, hostRules map[string]formspkg.HostRule) {
	sources := map[string]*fieldCore{}
	for key, field := range FieldsByKey(children, "") {
		if core := field.core(); core.source != nil && core.included(ctx) {
			sources[key] = core
			rules[key] = append(rules[key], sourceRule+":"+key)
		}
	}
	if len(sources) == 0 {
		return
	}
	hostRules[sourceRule] = formspkg.HostRule{
		Message: ctx.Trans("validation.source"),
		CheckData: func(ctx formspkg.Context, data any, value any, params []string, key string) (bool, string, error) {
			pattern := strings.Join(params, ",")
			core := sources[pattern]
			if core == nil {
				return false, "", fmt.Errorf("no source for %q", key)
			}
			panelCtx, ok := ctx.(*Ctx)
			if !ok {
				return false, "", fmt.Errorf("option source validation needs a panel request context")
			}

			return inSource(panelCtx, core, data, value, key, storedKeys(records, pattern))
		},
	}
}

// inSource reports every submitted key is stored already or one the field's query returns.
func inSource(ctx *Ctx, core *fieldCore, data any, value any, key string, stored map[string]bool) (bool, string, error) {
	list, isList := value.([]any)
	if !isList {
		list = []any{value}
	}
	keys := []string{}
	for _, v := range list {
		text, ok := scalarText(v)
		if !ok {
			return false, "", nil
		}
		if text != "" && !stored[text] {
			keys = append(keys, text)
		}
	}
	if len(keys) == 0 {
		return true, "", nil
	}
	choices, err := core.source(ctx, formspkg.OptionLookup{Keys: keys, Deps: depsAt(data, key, dependsOnFields(core))})
	if err != nil {
		return false, "", err
	}
	found := map[string]bool{}
	for _, choice := range choices {
		found[supportformat.ToString(choice.Value)] = true
	}
	for _, k := range keys {
		if !found[k] {
			return false, "", nil
		}
	}

	return true, "", nil
}

// storedKeys are rule-key values from the records: every row's
// value for a repeater row's field ("rows.*.products").
func storedKeys(records []any, pattern string) map[string]bool {
	out := map[string]bool{}
	for _, record := range records {
		for _, value := range valuesAtPattern(record, strings.Split(pattern, ".")) {
			list, ok := normalizeData(value).([]any)
			if !ok {
				list = []any{value}
			}
			for _, v := range list {
				if text, ok := scalarText(v); ok && text != "" {
					out[text] = true
				}
			}
		}
	}

	return out
}

func valuesAtPattern(value any, segments []string) []any {
	if len(segments) == 0 {
		return []any{value}
	}
	if segments[0] != "*" {
		child, ok := formspkg.DataChild(normalizeData(value), segments[0])
		if !ok {
			return nil
		}

		return valuesAtPattern(child, segments[1:])
	}
	out := []any{}
	switch v := normalizeData(value).(type) {
	case []any:
		for _, row := range v {
			out = append(out, valuesAtPattern(row, segments[1:])...)
		}
	case map[string]any:
		for _, row := range v {
			out = append(out, valuesAtPattern(row, segments[1:])...)
		}
	}

	return out
}

// depsAt reads each dependency beside key (a repeater row's sibling) or at the root.
func depsAt(data any, key string, declared []string) map[string]string {
	out := map[string]string{}
	prefix := ""
	if i := strings.LastIndex(key, "."); i >= 0 {
		prefix = key[:i+1]
	}
	for _, name := range declared {
		value := querydata.Get(data, prefix+name)
		if prefix != "" && !formspkg.DataHas(data, prefix+name) {
			value = querydata.Get(data, name)
		}
		if text, ok := scalarText(value); ok && text != "" {
			out[name] = text
		}
	}

	return out
}

// normalizeData reads a typed list or map from a record ([]map[string]any,
// []int64) as the []any / map[string]any validation data holds.
func normalizeData(value any) any {
	switch value.(type) {
	case nil, []any, map[string]any:
		return value
	}
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		out := make([]any, rv.Len())
		for i := range out {
			out[i] = rv.Index(i).Interface()
		}

		return out
	case reflect.Map:
		if rv.Type().Key().Kind() != reflect.String {
			return value
		}
		out := make(map[string]any, rv.Len())
		for it := rv.MapRange(); it.Next(); {
			out[it.Key().String()] = it.Value().Interface()
		}

		return out
	}

	return value
}

package delivery

import formsview "feluqa.com/panel/dsl/forms"
import (
	querydata "feluqa.com/data"
	formspkg "feluqa.com/forms"
	"feluqa.com/panel/internal/httpkit"
	"fmt"

	"feluqa.com/panel/request"
	supportformat "feluqa.com/support/format"
	tablepkg "feluqa.com/tables"
	"net/http"
	"strings"
)

func fieldEndpoints() []httpkit.Endpoint[*endpointCtx] {
	return []httpkit.Endpoint[*endpointCtx]{
		{Method: http.MethodPost, Pattern: []string{"select-options", ":field"}, Run: selectOptions},
		{Method: http.MethodPost, Pattern: []string{"select-create", ":field"}, Run: selectCreate},
		{Method: http.MethodPost, Pattern: []string{"relation-search", ":field"}, Run: relationSearch},
		{Method: http.MethodPost, Pattern: []string{"relation-create", ":field"}, Run: relationCreate},
		{Method: http.MethodPost, Pattern: []string{"daterange-ranges", ":field"}, Run: daterangeRanges},
		{Method: http.MethodPost, Pattern: []string{"live-region", ":name"}, Run: liveRegion},
	}
}

// deps are only the declared dependsOn keys, as strings: the bag is browser-supplied.
func deps(body map[string]any, field formsview.Field) map[string]string {
	return formsview.DependencyValues(formsview.DependsOnFields(field.CoreState()), bag(body["deps"]))
}

func selectOptions(c *endpointCtx) (any, error) {
	field, ok := c.res.s.FindQueryableSelect(c.arg(0))
	if !ok {
		return nil, request.NotFound(fmt.Sprintf("Select field %q with query() is not defined on this page.", c.arg(0)))
	}

	return respondOptions(c.ctx(), field, c.body())
}

// respondOptions answers three modes by body: {search} → options, {value} → option,
// {values} → options. Keys are looked up by key: a capped search never lends a label.
func respondOptions(ctx *request.Ctx, field *formsview.SelectField, body map[string]any) (any, error) {
	if search, exists := body["search"]; exists {
		s, ok := search.(string)
		if !ok || len(s) > 1024 {
			return nil, request.Invalid(formspkg.ValidationErrors{"search": {"The search must be a string of at most 1024 bytes."}})
		}
	}
	if raw, exists := body["values"]; exists {
		keys, ok := raw.([]any)
		if !ok || len(keys) > 100 {
			return nil, request.Invalid(formspkg.ValidationErrors{"values": {"Supply at most 100 choice keys."}})
		}
	}
	lookup := formspkg.OptionLookup{Deps: deps(body, field), Limit: field.SearchLimitValue()}
	if raw, ok := body["values"]; ok {
		list, _ := raw.([]any)
		keys := []string{}
		for _, v := range list {
			if s, ok := scalarString(v); ok {
				keys = append(keys, s)
			}
		}
		labelled, err := lookupKeys(ctx, field, lookup, keys)
		if err != nil {
			return nil, err
		}
		out := []any{}
		for _, key := range keys {
			out = append(out, labelled[key])
		}

		return map[string]any{"options": out}, nil
	}
	if raw, ok := body["value"]; ok {
		value, _ := scalarString(raw)
		labelled, err := lookupKeys(ctx, field, lookup, []string{value})

		return map[string]any{"option": labelled[value]}, err
	}
	lookup.Search, _ = scalarString(body["search"])
	choices, err := searchOptions(ctx, field, lookup)
	if err != nil {
		return nil, err
	}
	out := []any{}
	for _, choice := range choices {
		out = append(out, formspkg.LookupOption(choice, supportformat.ToString(choice.Value)))
	}

	return map[string]any{"options": out}, nil
}

func searchOptions(ctx *request.Ctx, field *formsview.SelectField, lookup formspkg.OptionLookup) ([]formspkg.Choice, error) {
	if field.SearchClosure() == nil {
		return nil, nil
	}

	return field.SearchClosure()(ctx, lookup)
}

// lookupKeys labels each key; an unknown one keeps its value as the label.
func lookupKeys(ctx *request.Ctx, field *formsview.SelectField, lookup formspkg.OptionLookup, keys []string) (map[string]map[string]any, error) {
	lookup.Keys = keys
	choices, err := searchOptions(ctx, field, lookup)
	if err != nil {
		return nil, err
	}
	out := map[string]map[string]any{}
	for _, key := range keys {
		out[key] = map[string]any{"value": key, "label": key}
	}
	for _, choice := range choices {
		value := supportformat.ToString(choice.Value)
		if _, asked := out[value]; asked {
			out[value] = formspkg.LookupOption(choice, value)
		}
	}

	return out, nil
}

// miniForm validates a creatable mini-form's body against its fields.
func (c *endpointCtx) miniForm(fields []formsview.Field) (map[string]any, error) {
	children := make([]any, len(fields))
	for i, f := range fields {
		children[i] = f
	}
	input := normalizeDatetimeInput(c.ctx(), bag(formspkg.EmptyToNull(c.body())), children)
	rules, hostRules := formsview.CollectRules(c.ctx(), children), c.panel.Services.HostRules()
	formsview.BindSources(c.ctx(), rules, children, nil, hostRules)
	fr := formRules{rules: rules, attributes: formsview.CollectAttributes(c.ctx(), children), hostRules: hostRules, conditions: formsview.CollectInputConditions(children)}

	if err := formsview.ApplyProtectedInput(c.ctx(), children, input); err != nil {
		return nil, err
	}
	return c.validated(input, fr)
}

func selectCreate(c *endpointCtx) (any, error) {
	field, ok := c.res.s.FindCreatableSelect(c.arg(0))
	if !ok || field.CreateClosure() == nil {
		return nil, request.NotFound(fmt.Sprintf("Select field %q with creatable() is not defined on this page.", c.arg(0)))
	}
	values, err := c.miniForm(field.CreateFields())
	if err != nil {
		return nil, err
	}
	choice, err := field.CreateClosure()(c.ctx(), values)
	if err != nil {
		return nil, err
	}

	return formspkg.LookupOption(choice, supportformat.ToString(choice.Value)), nil
}

func relationSearch(c *endpointCtx) (any, error) {
	field, ok := c.res.s.FindRelation(c.arg(0))
	if !ok || field.QueryClosure() == nil {
		return nil, request.NotFound(fmt.Sprintf("Relation field %q with query() is not defined on this page.", c.arg(0)))
	}

	return c.relationOptions(field, c.body())
}

// relationOptions: {search} → options, {value} → option, over the driver.
func (c *endpointCtx) relationOptions(field *formsview.RelationField, body map[string]any) (any, error) {
	if field.Source != nil {
		return c.relationSourceOptions(field, body)
	}
	driver := c.panel.driver(nil)
	base, err := field.QueryClosure()(c.ctx(), deps(body, field))
	if err != nil {
		return nil, err
	}
	key, label := driver.KeyName(), field.LabelColumn()
	window := querydata.Window{Select: []querydata.Target{{Field: label}}}
	if raw, ok := body["value"]; ok {
		scoped, err := driver.Where(base, querydata.Clause{Target: querydata.Target{Field: key}, Op: "=", Value: supportformat.ToString(raw)})
		if err != nil {
			return nil, err
		}
		window.Limit = 1
		rows, err := driver.Rows(c.ctx(), scoped, window)
		if err != nil {
			return nil, err
		}
		if len(rows) == 0 {
			return map[string]any{"option": nil}, nil
		}

		return map[string]any{"option": c.relationOption(rows[0], key, label)}, nil
	}
	query := base
	if search, _ := body["search"].(string); search != "" {
		if query, err = driver.Where(base, querydata.Clause{Target: querydata.Target{Field: label}, Op: "contains", Value: search}); err != nil {
			return nil, err
		}
	}
	window.Limit = field.SearchLimitValue()
	rows, err := driver.Rows(c.ctx(), query, window)
	if err != nil {
		return nil, err
	}
	out := []any{}
	for _, row := range rows {
		out = append(out, c.relationOption(row, key, label))
	}

	return map[string]any{"options": out}, nil
}

// relationSourceOptions answers a relation read From a model query.
func (c *endpointCtx) relationSourceOptions(field *formsview.RelationField, body map[string]any) (any, error) {
	lookup := formspkg.OptionLookup{Deps: deps(body, field), Limit: field.SearchLimitValue()}
	if raw, ok := body["value"]; ok {
		lookup.Keys = []string{supportformat.ToString(raw)}
	} else {
		lookup.Search, _ = body["search"].(string)
	}
	choices, err := field.Source(c.ctx(), lookup)
	if err != nil {
		return nil, err
	}
	out := []any{}
	for _, choice := range choices {
		out = append(out, map[string]any{"value": supportformat.ToString(choice.Value), "label": choice.Label})
	}
	if lookup.Keys == nil {
		return map[string]any{"options": out}, nil
	}
	if len(out) == 0 {
		return map[string]any{"option": nil}, nil
	}

	return map[string]any{"option": out[0]}, nil
}

func (c *endpointCtx) relationOption(row tablepkg.Row, key, label string) map[string]any {
	return map[string]any{"value": supportformat.ToString(row[key]), "label": supportformat.ToString(formsview.PickTranslation(c.ctx(), row[label]))}
}

func relationCreate(c *endpointCtx) (any, error) {
	field, ok := c.res.s.FindRelation(c.arg(0))
	if !ok || field.CreateClosure() == nil {
		return nil, request.NotFound(fmt.Sprintf("Relation field %q with creatable() is not defined on this page.", c.arg(0)))
	}
	values, err := c.miniForm(field.CreateFields())
	if err != nil {
		return nil, err
	}
	row, err := field.CreateClosure()(c.ctx(), values, deps(c.body(), field))
	if err != nil {
		return nil, err
	}
	key := c.panel.driver(nil).KeyName()
	if row == nil || row[key] == nil {
		return nil, fmt.Errorf("panel: relation field %q: Creatable must return the created row with its %q", field.FieldName(), key)
	}

	return c.relationOption(row, key, field.LabelColumn()), nil
}

func daterangeRanges(c *endpointCtx) (any, error) {
	field, ok := c.res.s.FindDaterange(c.arg(0))
	if !ok {
		return nil, request.NotFound(fmt.Sprintf("Daterange field %q with disabledRanges() is not defined on this page.", c.arg(0)))
	}
	ranges, err := field.RangesWith(c.ctx(), bag(c.body()["deps"]))
	if err != nil {
		return nil, err
	}

	return map[string]any{"ranges": ranges}, nil
}

func liveRegion(c *endpointCtx) (any, error) {
	region, ok := c.res.s.FindLiveRegion(c.arg(0))
	if !ok {
		return nil, request.NotFound(fmt.Sprintf("Live region %q is not defined on this page.", c.arg(0)))
	}
	nodes, err := region.RenderWith(c.ctx(), bag(c.body()["deps"]))
	if err != nil {
		return nil, err
	}

	return map[string]any{"nodes": nodes}, nil
}

func dataEndpoints() []httpkit.Endpoint[*endpointCtx] {
	return []httpkit.Endpoint[*endpointCtx]{{Method: http.MethodGet, Pattern: []string{"data", ":name"}, Run: dataSource}}
}

// dataSource is GET data/{name}: a chart's query with its declared params, or a stat's.
func dataSource(c *endpointCtx) (any, error) {
	name := c.arg(0)
	if chart, ok := c.res.s.ReachableChart(c.ctx(), name); ok && chart.QueryClosure() != nil {
		params, err := c.params(chart.ParamFields())
		if err != nil {
			return nil, err
		}
		rows, err := chart.QueryClosure()(c.ctx(), params)

		return map[string]any{"data": rows}, err
	}
	if stat, ok := c.res.s.ReachableStat(c.ctx(), name); ok && stat.HasSource() {
		params, err := c.params(stat.ParamFields())
		if err != nil {
			return nil, err
		}
		data, err := stat.Resolve(c.ctx(), params)

		return map[string]any{"data": data}, err
	}

	return nil, request.NotFound(fmt.Sprintf("Data source %q is not defined on this page.", name))
}

// params: only declared names, the query value or the field default, held to each
// field's rules and to one value, so a failing one answers 422 before the query runs.
func (c *endpointCtx) params(fields []formsview.Field) (map[string]any, error) {
	query := c.r.URL.Query()
	input := map[string]any{}
	children := make([]any, len(fields))
	for i, field := range fields {
		children[i] = field
		name := field.FieldName()
		values := append(query[name], query[name+"[]"]...)
		switch {
		case len(values) > 1 || len(query[name+"[]"]) > 0:
			list := make([]any, len(values))
			for j, v := range values {
				list[j] = v
			}
			input[name] = list
		case len(values) == 1 && strings.TrimSpace(values[0]) != "":
			input[name] = strings.TrimSpace(values[0])
		default:
			input[name] = field.CoreState().DefaultValue()
		}
	}
	rules := formsview.CollectRules(c.ctx(), children)
	for name := range input {
		rules[name] = append(rules[name], "feluqa_param_scalar")
	}
	hostRules := map[string]formspkg.HostRule{"feluqa_param_scalar": {Check: func(_ formspkg.Context, value any, _ []string, key string) (bool, string, error) {
		if _, isList := value.([]any); isList {
			return false, "The " + key + " param must be a single value.", nil
		}

		return true, "", nil
	}}}
	for k, v := range c.panel.Services.HostRules() {
		hostRules[k] = v
	}

	return c.validated(input, formRules{rules: rules, hostRules: hostRules, conditions: formsview.CollectInputConditions(children)})
}

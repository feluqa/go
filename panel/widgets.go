package panel

import (
	"fmt"
	"go.feluqa.numerimondes.com/support"
)

const minPollSeconds = 5

var semanticColors = []string{"success", "warning", "danger"}

// StatValue resolves a stat's value from its params (field defaults at render).
// It may answer a StatResult to refresh the description and sparkline too.
type StatValue func(ctx *Ctx, params map[string]any) (any, error)

// StatResult is a StatValue's answer with more than the value: each render and
// poll then also shows this description and sparkline (empty keeps the
// builder's), so a polled tile's history moves, as PHP re-renders it.
//
//	Value(func(*panel.Ctx, map[string]any) (any, error) {
//		return panel.StatResult{Value: "42 %", Sparkline: history()}, nil
//	})
type StatResult struct {
	Value       any
	Description string
	Sparkline   []float64
}

// StatBuilder is a KPI tile with an optional delta, icon, color and sparkline.
type StatBuilder struct {
	Meta[*StatBuilder]
	Gate[*StatBuilder]
	label   string
	value   any
	valueFn StatValue
	opts    map[string]any
	tail    map[string]any
	poll    int
	params  []Field
}

// Stat is a KPI tile, registered by label.
func (s *S) Stat(label string) *StatBuilder {
	st := &StatBuilder{label: label, opts: map[string]any{}, tail: map[string]any{}}
	st.Meta.bind(st)
	st.Gate.bind(st)

	return register(s, kindStat, s.stats, label, st)
}

// Value is the headline value: a scalar, or a StatValue resolved per render, poll and params change.
func (st *StatBuilder) Value(value any) *StatBuilder {
	if fn, ok := value.(func(*Ctx, map[string]any) (any, error)); ok {
		st.valueFn = fn
	} else if fn, ok := value.(StatValue); ok {
		st.valueFn = fn
	} else {
		st.value = value
	}

	return st
}

// Description is the sub-label under the value, optionally tinted success/warning/danger.
func (st *StatBuilder) Description(text string, color ...support.Color) *StatBuilder {
	st.opts["description"] = text
	if len(color) > 0 {
		st.opts["descriptionColor"] = oneOf(string(color[0]), semanticColors, "description color")
	}

	return st
}

// Delta is a change indicator next to the value: direction up, down or flat.
func (st *StatBuilder) Delta(text, direction string) *StatBuilder {
	st.opts["delta"] = map[string]any{"text": text, "direction": oneOf(direction, []string{"up", "down", "flat"}, "delta direction")}

	return st
}

// Color tints the value and icon.
func (st *StatBuilder) Color(color support.Color) *StatBuilder {
	st.opts["color"] = string(color)

	return st
}

// Trend is an arrow after the description: up or down.
func (st *StatBuilder) Trend(direction string) *StatBuilder {
	st.opts["trend"] = oneOf(direction, []string{"up", "down"}, "trend direction")

	return st
}

// Sparkline is a mini trend chart; position "inline" (default) or "bottom".
func (st *StatBuilder) Sparkline(numbers []float64, position ...string) *StatBuilder {
	st.opts["sparkline"] = numbers
	delete(st.opts, "sparklinePosition")
	if len(position) > 0 && oneOf(position[0], []string{"inline", "bottom"}, "sparkline position") == "bottom" {
		st.opts["sparklinePosition"] = "bottom"
	}

	return st
}

// SparklineColor tints the sparkline: success, warning, danger, primary.
func (st *StatBuilder) SparklineColor(color support.Color) *StatBuilder {
	st.opts["sparklineColor"] = oneOf(string(color), append(append([]string{}, semanticColors...), "primary"), "sparkline color")

	return st
}

// URL makes the whole card a link.
func (st *StatBuilder) URL(url string) *StatBuilder {
	st.opts["url"] = url

	return st
}

// OpenURLInNewTab opens URL in a new tab.
func (st *StatBuilder) OpenURLInNewTab(state ...bool) *StatBuilder {
	if flag(state) {
		st.opts["newTab"] = true
	} else {
		delete(st.opts, "newTab")
	}

	return st
}

// Poll re-resolves the value every N seconds (at least 5).
func (st *StatBuilder) Poll(seconds int) *StatBuilder {
	if seconds < minPollSeconds {
		panic(fmt.Sprintf("panel: stat poll interval must be at least %d seconds", minPollSeconds))
	}
	st.poll = seconds

	return st
}

// Params are filter fields in the card; their values reach the Value closure.
// Give each field rules: a failing value answers 422 before the closure runs.
func (st *StatBuilder) Params(fields ...Field) *StatBuilder {
	st.params = fields

	return st
}

// ParamFields are the Params fields.
func (st *StatBuilder) ParamFields() []Field { return st.params }

// Icon is a Lucide icon, left (default) or right of the label.
func (st *StatBuilder) Icon(name string, position ...string) *StatBuilder {
	st.tail["icon"] = iconWire(name, position)

	return st
}

// Tooltip is shown on hover.
func (st *StatBuilder) Tooltip(text string) *StatBuilder {
	st.tail["tooltip"] = text

	return st
}

// HasSource reports a data endpoint: Poll or Params.
func (st *StatBuilder) HasSource() bool { return st.poll > 0 || len(st.params) > 0 }

// Resolve is the data endpoint's answer: value, plus description and sparkline.
func (st *StatBuilder) Resolve(ctx *Ctx, params map[string]any) (map[string]any, error) {
	value, err := st.resolveValue(ctx, params)
	if err != nil {
		return nil, err
	}
	value, fresh := statResult(value)
	out := map[string]any{"value": value}
	for _, key := range []string{"description", "sparkline"} {
		if v, ok := fresh[key]; ok {
			out[key] = v
		} else if v, ok := st.opts[key]; ok {
			out[key] = v
		}
	}

	return out, nil
}

// statResult splits a StatResult into its value and the options it refreshes.
func statResult(value any) (any, map[string]any) {
	r, ok := value.(StatResult)
	if p, isPtr := value.(*StatResult); isPtr && p != nil {
		r, ok = *p, true
	}
	if !ok {
		return value, nil
	}
	fresh := map[string]any{}
	if r.Description != "" {
		fresh["description"] = r.Description
	}
	if len(r.Sparkline) > 0 {
		fresh["sparkline"] = r.Sparkline
	}

	return r.Value, fresh
}

func (st *StatBuilder) resolveValue(ctx *Ctx, params map[string]any) (any, error) {
	if st.valueFn != nil {
		return st.valueFn(ctx, params)
	}

	return st.value, nil
}

// DefaultParams are the params' defaults, nil for a field without one.
func (st *StatBuilder) DefaultParams() map[string]any {
	out := map[string]any{}
	for _, f := range st.params {
		out[f.FieldName()] = f.core().DefaultValue()
	}

	return out
}

// Wire implements Node.
func (st *StatBuilder) Wire(ctx *Ctx) (any, error) {
	_, hasURL := st.opts["url"]
	if hasURL && len(st.params) > 0 {
		return nil, fmt.Errorf("stat %q cannot combine URL with Params: its controls would sit inside the link", st.label)
	}
	value, err := st.resolveValue(ctx, st.DefaultParams())
	if err != nil {
		return nil, fmt.Errorf("stat %q: %w", st.label, err)
	}
	value, fresh := statResult(value)
	options := map[string]any{"label": st.label, "value": value}
	for _, key := range []string{"description", "descriptionColor", "trend", "delta", "color", "sparkline", "sparklineColor", "url"} {
		if v, ok := fresh[key]; ok {
			options[key] = v
		} else if v, ok := st.opts[key]; ok {
			options[key] = v
		}
	}
	if _, ok := options["sparkline"]; ok {
		if v, ok := st.opts["sparklinePosition"]; ok {
			options["sparklinePosition"] = v
		}
	}
	if hasURL && st.opts["newTab"] == true {
		options["newTab"] = true
	}
	if st.poll > 0 {
		options["poll"] = st.poll
	}
	if len(st.params) > 0 {
		options["params"] = st.params
	}
	if st.HasSource() {
		options["source"] = st.label
	}
	for key, v := range st.tail {
		options[key] = v
	}

	return newNode("stat", options, "", st.bag.resolved(ctx)).Wire(ctx)
}

// ChartQuery loads a chart's rows from the data endpoint.
type ChartQuery func(ctx *Ctx, params map[string]any) ([]map[string]any, error)

// ChartBuilder is a chart with static data or a server query.
type ChartBuilder struct {
	Meta[*ChartBuilder]
	Gate[*ChartBuilder]
	name, chartType string
	opts            map[string]any
	queryFn         ChartQuery
	params          []Field
}

var chartTypes = []string{"line", "bar", "area", "pie", "donut"}

// Chart is a chart (line, bar, area, pie, donut), registered by name.
func (s *S) Chart(name, chartType string) *ChartBuilder {
	c := &ChartBuilder{name: name, chartType: oneOf(chartType, chartTypes, "chart type"), opts: map[string]any{}}
	c.Meta.bind(c)
	c.Gate.bind(c)

	return register(s, kindChart, s.charts, name, c)
}

// Set writes a key straight into the chart options.
func (c *ChartBuilder) Set(key string, value any) *ChartBuilder {
	c.opts[key] = value

	return c
}

// Data is static rows; every cell a string, a number or nil.
func (c *ChartBuilder) Data(rows []map[string]any) *ChartBuilder { return c.Set("data", rows) }

// XKey is the category column of a line, bar or area chart.
func (c *ChartBuilder) XKey(key string) *ChartBuilder { return c.Set("xKey", key) }

// NameKey is the slice label column of a pie or donut.
func (c *ChartBuilder) NameKey(key string) *ChartBuilder { return c.Set("nameKey", key) }

// Series are the plotted columns: {dataKey, label, color?}.
func (c *ChartBuilder) Series(series ...map[string]any) *ChartBuilder { return c.Set("series", series) }

// Height is the chart height in pixels.
func (c *ChartBuilder) Height(px int) *ChartBuilder { return c.Set("height", px) }

// Query loads rows from the page data endpoint.
func (c *ChartBuilder) Query(fn ChartQuery) *ChartBuilder {
	c.queryFn = fn
	c.opts["source"] = c.name

	return c
}

// Params are filter fields above the chart; their values reach Query.
func (c *ChartBuilder) Params(fields ...Field) *ChartBuilder {
	c.params = fields

	return c
}

// Poll refetches every N seconds (at least 5); only with Query.
func (c *ChartBuilder) Poll(seconds int) *ChartBuilder {
	if seconds < minPollSeconds {
		panic(fmt.Sprintf("panel: chart poll interval must be at least %d seconds", minPollSeconds))
	}

	return c.Set("poll", seconds)
}

// ParamFields are the Params fields.
func (c *ChartBuilder) ParamFields() []Field { return c.params }

// QueryClosure is the data query, nil for static data.
func (c *ChartBuilder) QueryClosure() ChartQuery { return c.queryFn }

// Wire implements Node.
func (c *ChartBuilder) Wire(ctx *Ctx) (any, error) {
	options := copyMap(c.opts)
	data, hasData := options["data"]
	if !hasData && c.queryFn == nil {
		return nil, fmt.Errorf("chart %q requires static data or a query", c.name)
	}
	if hasData {
		if err := assertScalarRows(c.name, data); err != nil {
			return nil, err
		}
	}
	if len(c.params) > 0 {
		options["params"] = c.params
	}
	options["type"] = c.chartType

	return newNode("chart:"+c.chartType, options, c.name, c.bag.resolved(ctx)).Wire(ctx)
}

func assertScalarRows(chart string, data any) error {
	rows, ok := data.([]map[string]any)
	if !ok {
		return fmt.Errorf("chart %q data must be a list of rows", chart)
	}
	for _, row := range rows {
		for key, value := range row {
			switch value.(type) {
			case nil, string, int, int64, float64, float32, int32, uint:
			default:
				return fmt.Errorf("chart %q data column %q must be a string, number or nil, got %T", chart, key, value)
			}
		}
	}

	return nil
}

var listColors = []string{"success", "warning", "danger", "muted"}

// ListItem is one row of a list widget.
type ListItem struct {
	title, meta, color, url string
	newTab                  bool
}

// ListItem starts a list row.
func (s *S) ListItem(title string) *ListItem { return &ListItem{title: title} }

// Meta is muted secondary text on the right (e.g. "2h ago").
func (i *ListItem) Meta(meta string) *ListItem {
	i.meta = meta

	return i
}

// Color is the status dot: success, warning, danger, muted.
func (i *ListItem) Color(color support.Color) *ListItem {
	i.color = oneOf(string(color), listColors, "list item color")

	return i
}

// URL makes the row a link.
func (i *ListItem) URL(url string) *ListItem {
	i.url = url

	return i
}

// OpenURLInNewTab opens URL in a new tab.
func (i *ListItem) OpenURLInNewTab(state ...bool) *ListItem {
	i.newTab = flag(state)

	return i
}

func (i *ListItem) wire() map[string]any {
	out := map[string]any{"title": i.title}
	setIf(out, "meta", i.meta)
	setIf(out, "color", i.color)
	if i.url != "" {
		out["url"] = i.url
		if i.newTab {
			out["newTab"] = true
		}
	}

	return out
}

// ListBuilder is a "recently updated" style row list; items resolve at serialization.
type ListBuilder struct {
	Meta[*ListBuilder]
	name    string
	itemsFn func(ctx *Ctx) ([]*ListItem, error)
}

// List is a row list widget.
func (s *S) List(name string) *ListBuilder {
	l := &ListBuilder{name: name}
	l.Meta.bind(l)

	return l
}

// Items is the row source.
func (l *ListBuilder) Items(fn func(ctx *Ctx) ([]*ListItem, error)) *ListBuilder {
	l.itemsFn = fn

	return l
}

// Wire implements Node.
func (l *ListBuilder) Wire(ctx *Ctx) (any, error) {
	items := []any{}
	if l.itemsFn != nil {
		rows, err := l.itemsFn(ctx)
		if err != nil {
			return nil, fmt.Errorf("list %q: %w", l.name, err)
		}
		for _, row := range rows {
			items = append(items, row.wire())
		}
	}

	return newNode("list", map[string]any{"items": items}, l.name, l.bag.resolved(ctx)).Wire(ctx)
}

// RegionRender is a live region's content: (deps, s) → display nodes.
type RegionRender func(ctx *Ctx, deps map[string]string, s *S) ([]Node, error)

// LiveRegion is a server-rendered region inside a form, re-rendered when declared fields change.
type LiveRegion struct {
	Meta[*LiveRegion]
	Gate[*LiveRegion]
	name        string
	deps        []string
	renderFn    RegionRender
	initialDeps map[string]string
}

// LiveRegion is a region re-rendered on the server when its DependsOn fields change.
func (s *S) LiveRegion(name string) *LiveRegion {
	r := &LiveRegion{name: name, deps: []string{}, initialDeps: map[string]string{}}
	r.Meta.bind(r)
	r.Gate.bind(r)

	return r
}

// DependsOn is the form fields whose changes reload the region.
func (r *LiveRegion) DependsOn(fields ...string) *LiveRegion {
	r.deps = fields

	return r
}

// Render is the content: display nodes only, a pure function of the deps.
func (r *LiveRegion) Render(fn RegionRender) *LiveRegion {
	r.renderFn = fn

	return r
}

// Name is the region's name.
func (r *LiveRegion) Name() string { return r.name }

// DependsOnFields is the DependsOn list.
func (r *LiveRegion) DependsOnFields() []string { return r.deps }

func (r *LiveRegion) seedRecord(record map[string]any) {
	r.initialDeps = DependencyValues(r.deps, record)
}

// RenderWith renders the region for a dependency bag (declared keys only).
func (r *LiveRegion) RenderWith(ctx *Ctx, bag map[string]any) ([]any, error) {
	if r.renderFn == nil {
		return nil, fmt.Errorf("liveRegion %q needs a Render closure", r.name)
	}
	rendered, err := r.renderFn(ctx, DependencyValues(r.deps, bag), NewS(ctx))
	if err != nil {
		return nil, err
	}
	nodes := toAnyList(rendered)
	for _, node := range nodes {
		if err := displayOnly(r.name, node); err != nil {
			return nil, err
		}
	}

	return includedList(ctx, nodes), nil
}

func displayOnly(region string, node any) error {
	if f, ok := node.(Field); ok {
		return fmt.Errorf("liveRegion %q render returned field %q; regions may contain display nodes only", region, f.FieldName())
	}
	for _, child := range children(node) {
		if err := displayOnly(region, child); err != nil {
			return err
		}
	}

	return nil
}

// Wire implements Node.
func (r *LiveRegion) Wire(ctx *Ctx) (any, error) {
	initial, err := r.RenderWith(ctx, stringBag(r.initialDeps))
	if err != nil {
		return nil, err
	}
	options := map[string]any{"dependsOn": r.deps, "initialDeps": r.initialDeps, "initial": initial}

	return newNode("liveRegion", options, r.name, r.bag.resolved(ctx)).Wire(ctx)
}

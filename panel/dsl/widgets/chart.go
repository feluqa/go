package widgets

import (
	"fmt"
	"go.feluqa.numerimondes.com/panel/dsl/node"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/request"
	"go.feluqa.numerimondes.com/schemas"

	widgetspkg "go.feluqa.numerimondes.com/widgets"
)

// ChartQuery loads a chart's rows from the data endpoint.
type ChartQuery func(ctx *request.Ctx, params map[string]any) ([]map[string]any, error)

// ChartBuilder[F] is a chart with static data or a server query.
type ChartBuilder[F ParamField] struct {
	node.Meta[*request.Ctx, *ChartBuilder[F]]
	node.Gate[*request.Ctx, *ChartBuilder[F]]
	name, chartType string
	opts            map[string]any
	queryFn         ChartQuery
	params          []F
}

var chartTypes = []string{"line", "bar", "area", "pie", "donut"}

// Set writes a key straight into the chart options.
func (c *ChartBuilder[F]) Set(key string, value any) *ChartBuilder[F] {
	c.opts[key] = value

	return c
}

// Data is static rows; every cell a string, a number or nil.
func (c *ChartBuilder[F]) Data(rows []map[string]any) *ChartBuilder[F] { return c.Set("data", rows) }

// XKey is the category column of a line, bar or area chart.
func (c *ChartBuilder[F]) XKey(key string) *ChartBuilder[F] { return c.Set("xKey", key) }

// NameKey is the slice label column of a pie or donut.
func (c *ChartBuilder[F]) NameKey(key string) *ChartBuilder[F] { return c.Set("nameKey", key) }

// Series are the plotted columns: {dataKey, label, color?}.
func (c *ChartBuilder[F]) Series(series ...map[string]any) *ChartBuilder[F] {
	return c.Set("series", series)
}

// Height is the chart height in pixels.
func (c *ChartBuilder[F]) Height(px int) *ChartBuilder[F] { return c.Set("height", px) }

// Query loads rows from the page data endpoint.
func (c *ChartBuilder[F]) Query(fn ChartQuery) *ChartBuilder[F] {
	c.queryFn = fn
	c.opts["source"] = c.name

	return c
}

// Params are filter fields above the chart; their values reach Query.
func (c *ChartBuilder[F]) Params(fields ...F) *ChartBuilder[F] {
	c.params = fields

	return c
}

// Poll refetches every N seconds (at least 5); only with Query.
func (c *ChartBuilder[F]) Poll(seconds int) *ChartBuilder[F] {
	if seconds < minPollSeconds {
		panic(fmt.Sprintf("panel: chart poll interval must be at least %d seconds", minPollSeconds))
	}

	return c.Set("poll", seconds)
}

// ParamFields are the Params fields.
func (c *ChartBuilder[F]) ParamFields() []F { return c.params }

// QueryClosure is the data query, nil for static data.
func (c *ChartBuilder[F]) QueryClosure() ChartQuery { return c.queryFn }

// Wire implements Node.
func (c *ChartBuilder[F]) Wire(ctx *request.Ctx) (any, error) {
	options, err := (widgetspkg.ChartWire{Name: c.name, ChartType: c.chartType, Options: c.opts, HasQuery: c.queryFn != nil}).WireOptions()
	if err != nil {
		return nil, err
	}
	if len(c.params) > 0 {
		options["params"] = c.params
	}

	return wire.NewNamedNode("chart:"+c.chartType, options, c.name, c.ResolvedMeta(ctx)).Wire(ctx)
}

// NewChart creates a chart of the requested kind.
func NewChart[F ParamField](name, chartType string) *ChartBuilder[F] {
	c := &ChartBuilder[F]{name: name, chartType: schemas.OneOf(chartType, chartTypes, "chart type"), opts: map[string]any{}}
	c.Meta.Bind(c)
	c.Gate.Bind(c)

	return c
}

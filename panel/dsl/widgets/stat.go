package widgets

import (
	"fmt"
	"go.feluqa.numerimondes.com/panel/dsl/node"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/request"
	"go.feluqa.numerimondes.com/schemas"
	"go.feluqa.numerimondes.com/support"
	widgetspkg "go.feluqa.numerimondes.com/widgets"
)

const minPollSeconds = 5

var semanticColors = []string{"success", "warning", "danger"}

// StatValue resolves a stat's value from its params (field defaults at render).
// It may answer a StatResult to refresh the description and sparkline too.
type StatValue func(ctx *request.Ctx, params map[string]any) (any, error)

// StatBuilder[F] is a KPI tile with an optional delta, icon, color and sparkline.
type StatBuilder[F ParamField] struct {
	node.Meta[*request.Ctx, *StatBuilder[F]]
	node.Gate[*request.Ctx, *StatBuilder[F]]
	label   string
	value   any
	valueFn StatValue
	opts    map[string]any
	tail    map[string]any
	poll    int
	params  []F
}

// Value is the headline value: a scalar, or a StatValue resolved per render, poll and params change.
func (st *StatBuilder[F]) Value(value any) *StatBuilder[F] {
	if fn, ok := value.(func(*request.Ctx, map[string]any) (any, error)); ok {
		st.valueFn = fn
	} else if fn, ok := value.(StatValue); ok {
		st.valueFn = fn
	} else {
		st.value = value
	}

	return st
}

// Description is the sub-label under the value, optionally tinted success/warning/danger.
func (st *StatBuilder[F]) Description(text string, color ...support.Color) *StatBuilder[F] {
	st.opts["description"] = text
	if len(color) > 0 {
		st.opts["descriptionColor"] = schemas.OneOf(string(color[0]), semanticColors, "description color")
	}

	return st
}

// Delta is a change indicator next to the value: direction up, down or flat.
func (st *StatBuilder[F]) Delta(text, direction string) *StatBuilder[F] {
	st.opts["delta"] = map[string]any{"text": text, "direction": schemas.OneOf(direction, []string{"up", "down", "flat"}, "delta direction")}

	return st
}

// Color tints the value and icon.
func (st *StatBuilder[F]) Color(color support.Color) *StatBuilder[F] {
	st.opts["color"] = string(color)

	return st
}

// Trend is an arrow after the description: up or down.
func (st *StatBuilder[F]) Trend(direction string) *StatBuilder[F] {
	st.opts["trend"] = schemas.OneOf(direction, []string{"up", "down"}, "trend direction")

	return st
}

// Sparkline is a mini trend chart; position "inline" (default) or "bottom".
func (st *StatBuilder[F]) Sparkline(numbers []float64, position ...string) *StatBuilder[F] {
	st.opts["sparkline"] = numbers
	delete(st.opts, "sparklinePosition")
	if len(position) > 0 && schemas.OneOf(position[0], []string{"inline", "bottom"}, "sparkline position") == "bottom" {
		st.opts["sparklinePosition"] = "bottom"
	}

	return st
}

// SparklineColor tints the sparkline: success, warning, danger, primary.
func (st *StatBuilder[F]) SparklineColor(color support.Color) *StatBuilder[F] {
	st.opts["sparklineColor"] = schemas.OneOf(string(color), append(append([]string{}, semanticColors...), "primary"), "sparkline color")

	return st
}

// URL makes the whole card a link.
func (st *StatBuilder[F]) URL(url string) *StatBuilder[F] {
	st.opts["url"] = url

	return st
}

// OpenURLInNewTab opens URL in a new tab.
func (st *StatBuilder[F]) OpenURLInNewTab(state ...bool) *StatBuilder[F] {
	if node.Enabled(state) {
		st.opts["newTab"] = true
	} else {
		delete(st.opts, "newTab")
	}

	return st
}

// Poll re-resolves the value every N seconds (at least 5).
func (st *StatBuilder[F]) Poll(seconds int) *StatBuilder[F] {
	if seconds < minPollSeconds {
		panic(fmt.Sprintf("panel: stat poll interval must be at least %d seconds", minPollSeconds))
	}
	st.poll = seconds

	return st
}

// Params are filter fields in the card; their values reach the Value closure.
// Give each field rules: a failing value answers 422 before the closure runs.
func (st *StatBuilder[F]) Params(fields ...F) *StatBuilder[F] {
	st.params = fields

	return st
}

// ParamFields are the Params fields.
func (st *StatBuilder[F]) ParamFields() []F { return st.params }

// Icon is a Lucide icon, left (default) or right of the label.
func (st *StatBuilder[F]) Icon(name string, position ...string) *StatBuilder[F] {
	st.tail["icon"] = schemas.IconValue(name, position)

	return st
}

// Tooltip is shown on hover.
func (st *StatBuilder[F]) Tooltip(text string) *StatBuilder[F] {
	st.tail["tooltip"] = text

	return st
}

// HasSource reports a data endpoint: Poll or Params.
func (st *StatBuilder[F]) HasSource() bool { return st.poll > 0 || len(st.params) > 0 }

// Resolve is the data endpoint's answer: value, plus description and sparkline.
func (st *StatBuilder[F]) Resolve(ctx *request.Ctx, params map[string]any) (map[string]any, error) {
	value, err := st.resolveValue(ctx, params)
	if err != nil {
		return nil, err
	}
	value, fresh := widgetspkg.SplitStatResult(value)

	return (widgetspkg.StatWire{Value: value, Fresh: fresh, Options: st.opts}).Data(), nil
}

func (st *StatBuilder[F]) resolveValue(ctx *request.Ctx, params map[string]any) (any, error) {
	if st.valueFn != nil {
		return st.valueFn(ctx, params)
	}

	return st.value, nil
}

// DefaultParams are the params' defaults, nil for a field without one.
func (st *StatBuilder[F]) DefaultParams() map[string]any {
	out := map[string]any{}
	for _, f := range st.params {
		out[f.FieldName()] = f.DefaultValue()
	}

	return out
}

// Wire implements Node.
func (st *StatBuilder[F]) Wire(ctx *request.Ctx) (any, error) {
	statWire := widgetspkg.StatWire{Label: st.label, Options: st.opts, Tail: st.tail, Poll: st.poll, HasParams: len(st.params) > 0}
	if err := statWire.Validate(); err != nil {
		return nil, err
	}
	value, err := st.resolveValue(ctx, st.DefaultParams())
	if err != nil {
		return nil, fmt.Errorf("stat %q: %w", st.label, err)
	}
	value, fresh := widgetspkg.SplitStatResult(value)
	statWire.Value, statWire.Fresh = value, fresh
	options := statWire.WireOptions()
	if len(st.params) > 0 {
		options["params"] = st.params
	}

	return wire.NewNamedNode("stat", options, "", st.ResolvedMeta(ctx)).Wire(ctx)
}

// NewStat creates a stat tile.
func NewStat[F ParamField](label string) *StatBuilder[F] {
	st := &StatBuilder[F]{label: label, opts: map[string]any{}, tail: map[string]any{}}
	st.Meta.Bind(st)
	st.Gate.Bind(st)

	return st
}

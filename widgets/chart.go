package widgets

import "fmt"

// ChartWire is a chart's request-independent wire contract: its static
// options plus whether a query backs it. The params stay with the builder
// that owns them.
type ChartWire struct {
	Name      string
	ChartType string
	Options   map[string]any
	HasQuery  bool
}

// WireOptions assembles the chart's wire options: a chart needs static data or a
// query, and static rows must be scalar values.
func (w ChartWire) WireOptions() (map[string]any, error) {
	options := map[string]any{}
	for key, value := range w.Options {
		options[key] = value
	}
	data, hasData := options["data"]
	if !hasData && !w.HasQuery {
		return nil, fmt.Errorf("chart %q requires static data or a query", w.Name)
	}
	if hasData {
		if err := ValidateChartRows(w.Name, data); err != nil {
			return nil, err
		}
	}
	options["type"] = w.ChartType

	return options, nil
}

// ValidateChartRows validates the scalar data contract consumed by charts.
func ValidateChartRows(chart string, data any) error {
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

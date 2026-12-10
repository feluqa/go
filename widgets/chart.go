package widgets

import "fmt"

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

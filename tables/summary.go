package tables

import "go.feluqa.numerimondes.com/support"

// SummaryUsing computes a custom summary from the filtered query.
type SummaryUsing[C any] func(ctx C, query any) (any, error)

// Summary is one summary under a table column.
type Summary[C any] struct {
	kind, label string
	using       SummaryUsing[C]
}

// SummarySum is the sum of the column over every matching row.
func SummarySum[C any](label ...string) *Summary[C] {
	return &Summary[C]{kind: "sum", label: support.FirstOr(label, "")}
}

// SummaryAvg is the average of the column.
func SummaryAvg[C any](label ...string) *Summary[C] {
	return &Summary[C]{kind: "avg", label: support.FirstOr(label, "")}
}

// SummaryMin is the smallest value of the column.
func SummaryMin[C any](label ...string) *Summary[C] {
	return &Summary[C]{kind: "min", label: support.FirstOr(label, "")}
}

// SummaryMax is the largest value of the column.
func SummaryMax[C any](label ...string) *Summary[C] {
	return &Summary[C]{kind: "max", label: support.FirstOr(label, "")}
}

// SummaryCount is the number of matching rows.
func SummaryCount[C any](label ...string) *Summary[C] {
	return &Summary[C]{kind: "count", label: support.FirstOr(label, "")}
}

// SummaryCustom is a custom summary: fn gets the filtered query and returns a number or text.
func SummaryCustom[C any](fn SummaryUsing[C], label string) *Summary[C] {
	return &Summary[C]{kind: "custom", label: label, using: fn}
}

// Type is sum, avg, min, max, count or custom.
func (s *Summary[C]) Type() string { return s.kind }

// Closure is the custom function, nil for a built-in.
func (s *Summary[C]) Closure() SummaryUsing[C] { return s.using }

// Wire implements Node.
func (s *Summary[C]) Wire(C) (any, error) {
	out := map[string]any{"type": s.kind}
	if s.label != "" {
		out["label"] = s.label
	}

	return out, nil
}

package schemas

import "fmt"

// Columns describes the width of a schema grid at all breakpoints.
type Columns interface {
	SchemaValue() any
}

// Cols is a fixed column count from one through eight.
type Cols int

// SchemaValue returns the integer width written to the client schema.
func (c Cols) SchemaValue() any { return int(c) }

// Breakpoints is a responsive column count; a zero entry is unset.
type Breakpoints struct {
	SM, MD, LG, XL int
}

// SchemaValue returns the responsive width map written to the client schema.
func (b Breakpoints) SchemaValue() any {
	out := map[string]any{}
	for _, entry := range []struct {
		key   string
		value int
	}{{"sm", b.SM}, {"md", b.MD}, {"lg", b.LG}, {"xl", b.XL}} {
		if entry.value != 0 {
			out[entry.key] = entry.value
		}
	}
	return out
}

// ValidateColumns checks responsive widths and returns their serialized value.
func ValidateColumns(value Columns, label string) any {
	switch v := value.(type) {
	case Cols:
		validateColumnCount(int(v), label)
	case Breakpoints:
		for key, n := range map[string]int{"sm": v.SM, "md": v.MD, "lg": v.LG, "xl": v.XL} {
			if n != 0 {
				validateColumnCount(n, label+"."+key)
			}
		}
	}
	return value.SchemaValue()
}

func validateColumnCount(value int, label string) {
	if value < 1 || value > 8 {
		panic(fmt.Sprintf("schemas: invalid %s %d, must be between 1 and 8", label, value))
	}
}

package widgets

import (
	"go.feluqa.numerimondes.com/panel/dsl/wire"
)

// ParamField is the field contract consumed by chart and stat parameters.
type ParamField interface {
	wire.Node
	FieldName() string
	DefaultValue() any
}

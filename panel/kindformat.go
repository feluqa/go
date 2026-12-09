package panel

import (
	"time"

	supportformat "go.feluqa.numerimondes.com/support/format"
)

func applyKindFormat(ctx *Ctx, kind string, meta map[string]any, value any) any {
	var loc *time.Location
	if ctx != nil {
		loc = ctx.location()
	}
	return supportformat.ApplyKindFormat(kind, meta, value, loc)
}

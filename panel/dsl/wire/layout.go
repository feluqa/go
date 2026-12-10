package wire

import (
	"go.feluqa.numerimondes.com/panel/dsl/layout"
	"go.feluqa.numerimondes.com/panel/request"
)

// LayoutRenderer binds layout serialization to request services.
var LayoutRenderer = layout.Renderer[*request.Ctx]{
	Render:  RenderNode,
	Include: Includes,
	Text:    func(ctx *request.Ctx, text string) string { return ctx.Text(text) },
}

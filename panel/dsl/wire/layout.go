package wire

import (
	"feluqa.com/panel/dsl/layout"
	"feluqa.com/panel/request"
)

// LayoutRenderer binds layout serialization to request services.
var LayoutRenderer = layout.Renderer[*request.Ctx]{
	Render:  RenderNode,
	Include: Includes,
	Text:    func(ctx *request.Ctx, text string) string { return ctx.Text(text) },
}

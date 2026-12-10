package display

import (
	"go.feluqa.numerimondes.com/panel/dsl/node"
	"go.feluqa.numerimondes.com/support"
)

// Alert is an inline alert/callout; HiddenIf shows it only for some form state.
type Alert[C any] struct {
	render node.Renderer[C]
	node.Gate[C, *Alert[C]]
	node.Meta[C, *Alert[C]]
	message, color, title string
}

// NewAlert is an inline alert, tinted info by default.
func NewAlert[C any](render node.Renderer[C], message string) *Alert[C] {
	a := &Alert[C]{render: render, message: message, color: "info"}
	a.Gate.Bind(a)
	a.Meta.Bind(a)

	return a
}

// Title is the heading above the message.
func (a *Alert[C]) Title(title string) *Alert[C] {
	a.title = title

	return a
}

// Color is info, success, warning or danger.
func (a *Alert[C]) Color(color support.Color) *Alert[C] {
	a.color = string(color)

	return a
}

// Wire implements Node.
func (a *Alert[C]) Wire(ctx C) (any, error) {
	options := map[string]any{"message": a.message, "color": a.color}
	if a.title != "" {
		options["title"] = a.title
	}

	return a.render(ctx, "displayAlert", options, "", a.ResolvedMeta(ctx))
}

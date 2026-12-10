package layout

import "go.feluqa.numerimondes.com/panel/dsl/node"

// Renderer supplies the node operations needed to render a layout in a host.
type Renderer[C any] struct {
	Render  node.Renderer[C]
	Include func(ctx C, child any) bool
	Text    func(ctx C, text string) string
}

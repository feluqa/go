package page

import (
	"go.feluqa.numerimondes.com/panel/dsl/wire"
)

// MediaLibrary is the client-rendered media library block; it talks to the
// panel's media API (Panel.Media).
func (s *PageBuilder) MediaLibrary() *wire.RawNode {
	return wire.NewNamedNode("mediaLibrary", nil, "", nil)
}

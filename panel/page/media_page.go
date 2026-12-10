package page

import (
	"go.feluqa.numerimondes.com/panel/dsl/wire"

	"go.feluqa.numerimondes.com/panel/request"
)

// MediaLibraryPage is the package's media library page at media-library, in
// the Content nav group. It needs Panel.Media.
func MediaLibraryPage() *Page {
	title := func(ctx *request.Ctx) string { return ctx.Trans("media.library.title") }

	return &Page{
		Path:    "media-library",
		TitleFn: func(ctx *PageCtx) string { return title(ctx.Ctx) },
		Nav:     &NavEntry{LabelFn: title, Group: "Content", Order: 10},
		View: func(s *PageBuilder, _ *PageCtx) (wire.Node, error) {
			return s.MediaLibrary(), nil
		},
	}
}

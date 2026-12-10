package panel

// MediaLibraryPage is the package's media library page at media-library, in
// the Content nav group. It needs Panel.Media.
func MediaLibraryPage() *Page {
	title := func(ctx *Ctx) string { return ctx.Trans("media.library.title") }

	return &Page{
		Path:    "media-library",
		TitleFn: func(ctx *PageCtx) string { return title(ctx.Ctx) },
		Nav:     &NavEntry{LabelFn: title, Group: "Content", Order: 10},
		View: func(s *PageBuilder, _ *PageCtx) (Node, error) {
			return s.MediaLibrary(), nil
		},
	}
}

// MediaLibrary is the client-rendered media library block; it talks to the
// panel's media API (Panel.Media).
func (s *PageBuilder) MediaLibrary() *RawNode { return newNode("mediaLibrary", nil, "", nil) }

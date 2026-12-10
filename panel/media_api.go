package panel

import (
	"context"
	"errors"
	mediapkg "go.feluqa.numerimondes.com/media"
	librarypkg "go.feluqa.numerimondes.com/media/library"
)

// ImportMedia downloads a file into the media library the way the library's
// URL import does (Media.AllowedHosts, public addresses only, no redirects,
// MaxSize and Accept, variants), for a package's own endpoint such as the
// cms pages API. A refused file is an *uploads.Refusal; a store that failed is
// reported as download_failed, as the URL import does. It needs Panel.Media.
// It checks no permission: the caller authorizes the request first, as the
// library's own routes do (the cms API asks for its media ability).
func (p *Panel) ImportMedia(ctx context.Context, in mediapkg.MediaImport) (librarypkg.Item, error) {
	if p.Media == nil {
		return librarypkg.Item{}, errors.New("panel: ImportMedia needs Panel.Media")
	}

	return p.mediaIngestor().Import(ctx, in)
}

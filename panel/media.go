package panel

import (
	"context"
	"errors"
	mediapkg "go.feluqa.numerimondes.com/media"
	librarypkg "go.feluqa.numerimondes.com/media/library"
	uploadspkg "go.feluqa.numerimondes.com/media/uploads"
)

// AddMedia adds a local file to the media library with an upload's checks and
// processing (Media.MaxSize and Accept, SVG cleaning, variants). With a Key it
// first looks for the item added under that Key and returns it with Existed
// set, so re-running an import adds nothing twice. A refused file is a
// *uploads.Refusal; a file that cannot be read or stored is a plain error. It
// needs Panel.Media and checks no permission: it is for the host's own code.
func (p *Panel) AddMedia(ctx context.Context, in uploadspkg.File) (librarypkg.Item, error) {
	if p.Media == nil {
		return librarypkg.Item{}, errors.New("panel: AddMedia needs Panel.Media")
	}

	return p.mediaIngestor().Add(ctx, in)
}

// FindMedia is the item AddMedia added under key, with Existed set; found is
// false when there is none.
func (p *Panel) FindMedia(ctx context.Context, key string) (item librarypkg.Item, found bool, err error) {
	return p.mediaIngestor().FindByKey(ctx, key)
}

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

// mediaIngestor adapts panel configuration to the media package's ingestion service.
func (p *Panel) mediaIngestor() mediapkg.Ingestor {
	return mediapkg.Ingestor{Config: p.Media, Uploads: p.Uploads}
}

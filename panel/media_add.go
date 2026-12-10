package panel

import (
	"context"
	"errors"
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

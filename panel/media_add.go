package panel

import (
	"context"
	"errors"
	"fmt"
	librarypkg "go.feluqa.numerimondes.com/media/library"
	uploadspkg "go.feluqa.numerimondes.com/media/uploads"

	"go.laravel.com/db"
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
	if len(in.Key) > librarypkg.MaxKeyLength {
		return librarypkg.Item{}, fmt.Errorf("panel: AddMedia Key is longer than %d bytes", librarypkg.MaxKeyLength)
	}
	if in.Key != "" {
		if item, found, err := p.FindMedia(ctx, in.Key); err != nil || found {
			return item, err
		}
	}
	file, err := uploadspkg.ReadIncoming(in, p.Media.MaxBytes())
	if err != nil {
		return librarypkg.Item{}, err
	}
	row, err := p.createMedia(ctx, file, in.FolderID, file.Name, in.Alt, in.Key)
	if db.IsUniqueViolation(err) && in.Key != "" {
		// Another import added the same Key in the meantime.
		if item, found, ferr := p.FindMedia(ctx, in.Key); ferr != nil || found {
			return item, ferr
		}
	}
	var refusal *ingestError
	if errors.As(err, &refusal) && refusal.reason != reasonStoreFailed {
		return librarypkg.Item{}, uploadspkg.NewRefusal(refusal.reason, err)
	}
	if err != nil {
		return librarypkg.Item{}, err
	}

	return librarypkg.Item{ID: row.ID, URL: mediaURL(ctx, row)}, nil
}

// FindMedia is the item AddMedia added under key, with Existed set; found is
// false when there is none.
func (p *Panel) FindMedia(ctx context.Context, key string) (item librarypkg.Item, found bool, err error) {
	if key == "" {
		return librarypkg.Item{}, false, nil
	}
	id, err := librarypkg.MediaQuery().WhereEq(librarypkg.SourceKeyColumn, key).Value[int64](ctx, "id")
	if db.IsNotFound(err) {
		return librarypkg.Item{}, false, nil
	}
	if err != nil {
		return librarypkg.Item{}, false, fmt.Errorf("panel: find media by key (has the Feluqa media schema been migrated?): %w", err)
	}
	row, err := librarypkg.FindMedia(ctx, id)
	if err != nil {
		return librarypkg.Item{}, false, err
	}

	return librarypkg.Item{ID: row.ID, URL: mediaURL(ctx, row), Existed: true}, true, nil
}

// mediaURL is the URL of the row's original file.
func mediaURL(ctx context.Context, row librarypkg.Row) string {
	url, _ := mediaItem(ctx, row)["url"].(string)

	return url
}

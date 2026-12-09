package panel

import (
	"context"
	"errors"
	"fmt"
	mediapkg "go.feluqa.numerimondes.com/media"
	"io"
	stdmime "mime"
	"os"
	"path/filepath"

	"go.laravel.com/db"
)

// AddMedia adds a local file to the media library with an upload's checks and
// processing (Media.MaxSize and Accept, SVG cleaning, variants). With a Key it
// first looks for the item added under that Key and returns it with Existed
// set, so re-running an import adds nothing twice. A refused file is a
// *media.MediaRefusal; a file that cannot be read or stored is a plain error. It
// needs Panel.Media and checks no permission: it is for the host's own code.
func (p *Panel) AddMedia(ctx context.Context, in mediapkg.MediaFile) (mediapkg.MediaItem, error) {
	if p.Media == nil {
		return mediapkg.MediaItem{}, errors.New("panel: AddMedia needs Panel.Media")
	}
	if len(in.Key) > mediapkg.MaxKeyLength {
		return mediapkg.MediaItem{}, fmt.Errorf("panel: AddMedia Key is longer than %d bytes", mediapkg.MaxKeyLength)
	}
	if in.Key != "" {
		if item, found, err := p.FindMedia(ctx, in.Key); err != nil || found {
			return item, err
		}
	}
	file, err := p.readMediaFile(in)
	if err != nil {
		return mediapkg.MediaItem{}, err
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
		return mediapkg.MediaItem{}, mediapkg.NewMediaRefusal(refusal.reason, err)
	}
	if err != nil {
		return mediapkg.MediaItem{}, err
	}

	return mediapkg.MediaItem{ID: row.ID, URL: mediaURL(ctx, row)}, nil
}

// FindMedia is the item AddMedia added under key, with Existed set; found is
// false when there is none.
func (p *Panel) FindMedia(ctx context.Context, key string) (item mediapkg.MediaItem, found bool, err error) {
	if key == "" {
		return mediapkg.MediaItem{}, false, nil
	}
	id, err := mediapkg.MediaQuery().WhereEq(mediapkg.SourceKeyColumn, key).Value[int64](ctx, "id")
	if db.IsNotFound(err) {
		return mediapkg.MediaItem{}, false, nil
	}
	if err != nil {
		return mediapkg.MediaItem{}, false, fmt.Errorf("panel: find media by key (is media.KeyMigration listed?): %w", err)
	}
	row, err := mediapkg.FindMedia(ctx, id)
	if err != nil {
		return mediapkg.MediaItem{}, false, err
	}

	return mediapkg.MediaItem{ID: row.ID, URL: mediaURL(ctx, row), Existed: true}, true, nil
}

// readMediaFile reads Body or Path, one byte past MaxSize so vet refuses it.
func (p *Panel) readMediaFile(in mediapkg.MediaFile) (mediapkg.Incoming, error) {
	name := in.Name
	if name == "" {
		name = filepath.Base(in.Path)
	}
	if name == "" || name == "." || name == string(filepath.Separator) {
		return mediapkg.Incoming{}, errors.New("panel: AddMedia needs a Name or a Path")
	}
	body := in.Body
	if body == nil {
		if in.Path == "" {
			return mediapkg.Incoming{}, errors.New("panel: AddMedia needs a Body or a Path")
		}
		f, err := os.Open(in.Path)
		if err != nil {
			return mediapkg.Incoming{}, fmt.Errorf("panel: AddMedia: %w", err)
		}
		defer f.Close()
		body = f
	}
	data, err := io.ReadAll(io.LimitReader(body, p.Media.MaxBytes()+1))
	if err != nil {
		return mediapkg.Incoming{}, fmt.Errorf("panel: AddMedia: %w", err)
	}
	claimed := in.Mime
	if claimed == "" {
		claimed = stdmime.TypeByExtension(filepath.Ext(name))
	}

	return mediapkg.Incoming{Data: data, Name: name, Claimed: claimed}, nil
}

// mediaURL is the URL of the row's original file.
func mediaURL(ctx context.Context, row mediapkg.Row) string {
	url, _ := mediaItem(ctx, row)["url"].(string)

	return url
}

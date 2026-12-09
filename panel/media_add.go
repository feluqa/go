package panel

import (
	mediapkg "go.feluqa.numerimondes.com/media"
	"context"
	"errors"
	"fmt"
	"io"
	stdmime "mime"
	"os"
	"path/filepath"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// MediaFile is a file AddMedia adds to the library from the host's own code,
// such as an import of a folder of product photos.
type MediaFile struct {
	// Path is a file on the local disk to read; Body is read instead when set.
	Path string
	// Body is the file's content (bytes.NewReader for a []byte). AddMedia
	// reads it to the end, up to Media.MaxSize, and does not close it.
	Body io.Reader
	// Name is the file name: its extension types the file, and it is the
	// library name. "" takes Path's base name.
	Name string
	// Mime is the type the caller claims; "" takes Name's extension. The
	// content decides when it can be sniffed, as for an upload.
	Mime string
	// Key makes the add idempotent: an item added before with this Key is
	// returned as is, without reading the file. Use the source file name or
	// any id of the caller's, at most 191 bytes; "" always adds. Keys compare
	// by the database's collation (case-insensitive on MySQL's default).
	// Needs MediaKeyMigration.
	Key string
	// FolderID is the folder it goes in; nil for the root.
	FolderID *int64
	// Alt is the alt text; "" leaves it empty.
	Alt string
}

// MediaKeyMigration adds the source_key column AddMedia's Key is kept in: a
// nullable unique string, so items the library's own upload adds stay without
// one. List it after mediapkg.MediaMigration.
var MediaKeyMigration = db.Migration{Name: "2026_12_04_000001_add_source_key_to_feluqa_media", Run: addMediaKey}

const (
	mediaKeyColumn = "source_key"
	mediaKeyMax    = 191
)

func addMediaKey(ctx context.Context) error {
	exists, err := schema.HasColumn(ctx, mediapkg.TableName, mediaKeyColumn)
	if err != nil || exists {
		return err
	}

	return schema.Alter(ctx, mediapkg.TableName, func(t *schema.Blueprint) {
		t.String(mediaKeyColumn).Length(mediaKeyMax).Nullable().Unique()
	})
}

// AddMedia adds a local file to the media library with an upload's checks and
// processing (Media.MaxSize and Accept, SVG cleaning, variants). With a Key it
// first looks for the item added under that Key and returns it with Existed
// set, so re-running an import adds nothing twice. A refused file is a
// *MediaRefusal; a file that cannot be read or stored is a plain error. It
// needs Panel.Media and checks no permission: it is for the host's own code.
func (p *Panel) AddMedia(ctx context.Context, in MediaFile) (MediaItem, error) {
	if p.Media == nil {
		return MediaItem{}, errors.New("panel: AddMedia needs Panel.Media")
	}
	if len(in.Key) > mediaKeyMax {
		return MediaItem{}, fmt.Errorf("panel: AddMedia Key is longer than %d bytes", mediaKeyMax)
	}
	if in.Key != "" {
		if item, found, err := p.FindMedia(ctx, in.Key); err != nil || found {
			return item, err
		}
	}
	file, err := p.readMediaFile(in)
	if err != nil {
		return MediaItem{}, err
	}
	row, err := p.createMedia(ctx, file, in.FolderID, file.name, in.Alt, in.Key)
	if db.IsUniqueViolation(err) && in.Key != "" {
		// Another import added the same Key in the meantime.
		if item, found, ferr := p.FindMedia(ctx, in.Key); ferr != nil || found {
			return item, ferr
		}
	}
	var refusal *ingestError
	if errors.As(err, &refusal) && refusal.reason != reasonStoreFailed {
		return MediaItem{}, &MediaRefusal{Reason: refusal.reason, cause: err}
	}
	if err != nil {
		return MediaItem{}, err
	}

	return MediaItem{ID: row.ID, URL: mediaURL(ctx, row)}, nil
}

// FindMedia is the item AddMedia added under key, with Existed set; found is
// false when there is none.
func (p *Panel) FindMedia(ctx context.Context, key string) (item MediaItem, found bool, err error) {
	if key == "" {
		return MediaItem{}, false, nil
	}
	id, err := mediaQuery().WhereEq(mediaKeyColumn, key).Value[int64](ctx, "id")
	if db.IsNotFound(err) {
		return MediaItem{}, false, nil
	}
	if err != nil {
		return MediaItem{}, false, fmt.Errorf("panel: find media by key (is MediaKeyMigration listed?): %w", err)
	}
	row, err := findMedia(ctx, id)
	if err != nil {
		return MediaItem{}, false, err
	}

	return MediaItem{ID: row.ID, URL: mediaURL(ctx, row), Existed: true}, true, nil
}

// readMediaFile reads Body or Path, one byte past MaxSize so vet refuses it.
func (p *Panel) readMediaFile(in MediaFile) (incoming, error) {
	name := in.Name
	if name == "" {
		name = filepath.Base(in.Path)
	}
	if name == "" || name == "." || name == string(filepath.Separator) {
		return incoming{}, errors.New("panel: AddMedia needs a Name or a Path")
	}
	body := in.Body
	if body == nil {
		if in.Path == "" {
			return incoming{}, errors.New("panel: AddMedia needs a Body or a Path")
		}
		f, err := os.Open(in.Path)
		if err != nil {
			return incoming{}, fmt.Errorf("panel: AddMedia: %w", err)
		}
		defer f.Close()
		body = f
	}
	data, err := io.ReadAll(io.LimitReader(body, p.Media.MaxBytes()+1))
	if err != nil {
		return incoming{}, fmt.Errorf("panel: AddMedia: %w", err)
	}
	claimed := in.Mime
	if claimed == "" {
		claimed = stdmime.TypeByExtension(filepath.Ext(name))
	}

	return incoming{data: data, name: name, claimed: claimed}, nil
}

// mediaURL is the URL of the row's original file.
func mediaURL(ctx context.Context, row mediaRow) string {
	url, _ := mediaItem(ctx, row)["url"].(string)

	return url
}

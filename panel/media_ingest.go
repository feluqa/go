package panel

import (
	"context"
	"errors"
	mediapkg "go.feluqa.numerimondes.com/media"
	imagespkg "go.feluqa.numerimondes.com/media/images"
	librarypkg "go.feluqa.numerimondes.com/media/library"
	uploadspkg "go.feluqa.numerimondes.com/media/uploads"
	"log/slog"
	"path"
	"time"

	"go.laravel.com/db"
)

// Why an ingest was refused: the suffix of a media.errors.* message, plus
// store_failed, which has no user-facing copy.
const (
	reasonMimeNotAllowed = uploadspkg.ReasonMIMEForbidden
	reasonTooLarge       = uploadspkg.ReasonTooLarge
	reasonSVGInvalid     = uploadspkg.ReasonSVGInvalid
	reasonBlockedURL     = mediapkg.ReasonBlockedURL
	reasonDownloadFailed = mediapkg.ReasonDownload
	reasonStoreFailed    = mediapkg.ReasonStoreFailed
)

type ingestError struct {
	reason string
	cause  error
}

func (e *ingestError) Error() string {
	if e.cause != nil {
		return "panel: media " + e.reason + ": " + e.cause.Error()
	}

	return "panel: media " + e.reason
}

func (e *ingestError) Unwrap() error { return e.cause }

func refused(reason string) error { return &ingestError{reason: reason} }

func storeFailed(err error) error { return &ingestError{reason: reasonStoreFailed, cause: err} }

// storedMedia is a file written to the disk with its variants.
type storedMedia struct {
	disk, path, mime string
	size             int64
	width, height    *int64
	sizes            map[string]imagespkg.Variant
}

func (s storedMedia) files() []string {
	return append([]string{s.path}, imagespkg.VariantPaths(s.sizes)...)
}

func (s storedMedia) values() (db.Values, error) {
	sizes, err := librarypkg.JSONText(s.sizes)
	if err != nil {
		return nil, err
	}

	return db.Values{
		"disk": s.disk, "path": s.path, "mime": s.mime, "size": s.size,
		"width": s.width, "height": s.height, "sizes": sizes,
	}, nil
}

// vet checks size and type on the content and sanitizes SVG.
func (p *Panel) vet(file uploadspkg.Incoming) ([]byte, string, error) {
	return uploadspkg.ValidateUpload(file, p.Media, p.Uploads)
}

// store vets the file and writes it with its variants. A failure leaves nothing on the disk.
func (p *Panel) store(ctx context.Context, file uploadspkg.Incoming) (storedMedia, error) {
	data, mime, err := p.vet(file)
	if err != nil {
		return storedMedia{}, err
	}
	diskName := p.Media.DiskName()
	d, err := disk(diskName)
	if err != nil {
		return storedMedia{}, storeFailed(err)
	}
	stored := storedMedia{disk: diskName, path: path.Join(mediapkg.DirectoryName, hashName()+"."+uploadspkg.ExtensionFor(file.Name, mime)), mime: mime, size: int64(len(data))}
	if err := d.Put(ctx, stored.path, data); err != nil {
		return storedMedia{}, storeFailed(err)
	}
	if w, h, ok := imagespkg.ImageSize(data); ok {
		width, height := int64(w), int64(h)
		stored.width, stored.height = &width, &height
	}
	stored.sizes = map[string]imagespkg.Variant{}
	if img := imagespkg.DecodeImage(data); img != nil {
		if stored.sizes, err = imagespkg.WriteVariants(ctx, d, img, stored.path, p.Media.ProfilesWithDefaults(), p.Uploads.Images); err != nil {
			imagespkg.DeleteFiles(ctx, d, []string{stored.path})

			return storedMedia{}, storeFailed(err)
		}
	}

	return stored, nil
}

// discard deletes a stored file and its variants after a later step failed.
func discard(ctx context.Context, stored storedMedia) {
	if d, err := disk(stored.disk); err == nil {
		imagespkg.DeleteFiles(ctx, d, stored.files())
	}
}

// createMedia stores the file and inserts its row (alt and key "" leave them
// null); a failed insert removes the files.
func (p *Panel) createMedia(ctx context.Context, file uploadspkg.Incoming, folderID *int64, name, alt, key string) (librarypkg.Row, error) {
	stored, err := p.store(ctx, file)
	if err != nil {
		return librarypkg.Row{}, err
	}
	values, err := stored.values()
	if err != nil {
		discard(ctx, stored)

		return librarypkg.Row{}, err
	}
	now := time.Now().UTC()
	values["folder_id"] = folderID
	values["name"] = fallbackTo(name, file.Name)
	if alt != "" {
		values["alt"] = alt
	}
	if key != "" {
		values[librarypkg.SourceKeyColumn] = key
	}
	values["created_at"], values["updated_at"] = now, now
	id, err := librarypkg.MediaQuery().InsertGetID(ctx, values)
	if err == nil && id <= 0 {
		err = errors.New("panel: the media insert returned no id")
	}
	if err != nil {
		discard(ctx, stored)

		return librarypkg.Row{}, err
	}

	return librarypkg.FindMedia(ctx, id)
}

// replaceMedia stores the new file first, points the row at it, and only then
// removes the replaced file and variants: a refused or failed replacement keeps the current one.
func (p *Panel) replaceMedia(ctx context.Context, row librarypkg.Row, file uploadspkg.Incoming) (librarypkg.Row, error) {
	stored, err := p.store(ctx, file)
	if err != nil {
		return librarypkg.Row{}, err
	}
	values, err := stored.values()
	if err == nil {
		values["name"] = file.Name
		values["updated_at"] = time.Now().UTC()
		_, err = librarypkg.MediaQuery().WhereEq("id", row.ID).Update(ctx, values)
	}
	if err != nil {
		discard(ctx, stored)

		return librarypkg.Row{}, err
	}
	if d, derr := disk(row.Disk); derr == nil {
		imagespkg.DeleteFiles(ctx, d, row.Files())
	}

	return librarypkg.FindMedia(ctx, row.ID)
}

// deleteMedia deletes the row first, then its files. A database rollback cannot
// bring back a deleted file, so the files go only once no row points at them; a
// file that will not delete is logged and left as a harmless stray.
func deleteMedia(ctx context.Context, row librarypkg.Row) error {
	if _, err := librarypkg.MediaQuery().WhereEq("id", row.ID).Delete(ctx); err != nil {
		return err
	}
	d, err := disk(row.Disk)
	if err != nil {
		slog.WarnContext(ctx, "panel: media files left on an unknown disk", "id", row.ID, "disk", row.Disk, "error", err)

		return nil
	}
	for _, file := range row.Files() {
		if err := d.Delete(ctx, file); err != nil {
			slog.WarnContext(ctx, "panel: media file not deleted", "id", row.ID, "path", file, "error", err)
		}
	}

	return nil
}

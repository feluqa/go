package panel

import (
	"bytes"
	"context"
	"errors"
	mediapkg "go.feluqa.numerimondes.com/media"
	"log/slog"
	"path"
	"time"

	filemime "go.feluqa.numerimondes.com/support/mime"
	svg "go.feluqa.numerimondes.com/support/svg"
	"go.laravel.com/db"
)

// Why an ingest was refused: the suffix of a media.errors.* message, plus
// store_failed, which has no user-facing copy.
const (
	reasonMimeNotAllowed = "mime_not_allowed"
	reasonTooLarge       = "file_too_large"
	reasonSVGInvalid     = "svg_invalid"
	reasonBlockedURL     = "blocked_url"
	reasonDownloadFailed = "download_failed"
	reasonStoreFailed    = "store_failed"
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

// incoming is a file on its way into the library.
type incoming struct {
	data    []byte
	name    string
	claimed string
}

// storedMedia is a file written to the disk with its variants.
type storedMedia struct {
	disk, path, mime string
	size             int64
	width, height    *int64
	sizes            map[string]mediapkg.Variant
}

func (s storedMedia) files() []string { return append([]string{s.path}, variantPaths(s.sizes)...) }

func (s storedMedia) values() (db.Values, error) {
	sizes, err := mediapkg.JSONText(s.sizes)
	if err != nil {
		return nil, err
	}

	return db.Values{
		"disk": s.disk, "path": s.path, "mime": s.mime, "size": s.size,
		"width": s.width, "height": s.height, "sizes": sizes,
	}, nil
}

// vet checks size and type on the content and sanitizes SVG.
func (p *Panel) vet(file incoming) ([]byte, string, error) {
	m := p.Media
	if int64(len(file.data)) > m.MaxBytes() {
		return nil, "", refused(reasonTooLarge)
	}
	mime := filemime.BaseType(filemime.Sniff(file.data, file.claimed))
	if !filemime.Allows(mime, m.AcceptTypes()) {
		return nil, "", refused(reasonMimeNotAllowed)
	}
	if mime != "image/svg+xml" {
		if svg.IsSVGName(file.name) {
			return nil, "", refused(reasonSVGInvalid)
		}

		return file.data, mime, nil
	}
	clean, err := p.Uploads.SanitizeSVGBytes(file.data)
	if err != nil || !bytes.Contains(clean, []byte("<svg")) {
		return nil, "", refused(reasonSVGInvalid)
	}

	return clean, mime, nil
}

// store vets the file and writes it with its variants. A failure leaves nothing on the disk.
func (p *Panel) store(ctx context.Context, file incoming) (storedMedia, error) {
	data, mime, err := p.vet(file)
	if err != nil {
		return storedMedia{}, err
	}
	diskName := p.Media.DiskName()
	d, err := disk(diskName)
	if err != nil {
		return storedMedia{}, storeFailed(err)
	}
	stored := storedMedia{disk: diskName, path: path.Join(mediapkg.DirectoryName, hashName()+"."+extensionFor(file.name, mime)), mime: mime, size: int64(len(data))}
	if err := d.Put(ctx, stored.path, data); err != nil {
		return storedMedia{}, storeFailed(err)
	}
	if w, h, ok := mediapkg.ImageSize(data); ok {
		width, height := int64(w), int64(h)
		stored.width, stored.height = &width, &height
	}
	stored.sizes = map[string]mediapkg.Variant{}
	if img := mediapkg.DecodeImage(data); img != nil {
		if stored.sizes, err = p.writeVariants(ctx, d, img, stored.path, p.Media.ProfilesWithDefaults()); err != nil {
			deleteFiles(ctx, d, []string{stored.path})

			return storedMedia{}, storeFailed(err)
		}
	}

	return stored, nil
}

// discard deletes a stored file and its variants after a later step failed.
func discard(ctx context.Context, stored storedMedia) {
	if d, err := disk(stored.disk); err == nil {
		deleteFiles(ctx, d, stored.files())
	}
}

// createMedia stores the file and inserts its row (alt and key "" leave them
// null); a failed insert removes the files.
func (p *Panel) createMedia(ctx context.Context, file incoming, folderID *int64, name, alt, key string) (mediapkg.Row, error) {
	stored, err := p.store(ctx, file)
	if err != nil {
		return mediapkg.Row{}, err
	}
	values, err := stored.values()
	if err != nil {
		discard(ctx, stored)

		return mediapkg.Row{}, err
	}
	now := time.Now().UTC()
	values["folder_id"] = folderID
	values["name"] = fallbackTo(name, file.name)
	if alt != "" {
		values["alt"] = alt
	}
	if key != "" {
		values[mediapkg.SourceKeyColumn] = key
	}
	values["created_at"], values["updated_at"] = now, now
	id, err := mediapkg.MediaQuery().InsertGetID(ctx, values)
	if err == nil && id <= 0 {
		err = errors.New("panel: the media insert returned no id")
	}
	if err != nil {
		discard(ctx, stored)

		return mediapkg.Row{}, err
	}

	return mediapkg.FindMedia(ctx, id)
}

// replaceMedia stores the new file first, points the row at it, and only then
// removes the replaced file and variants: a refused or failed replacement keeps the current one.
func (p *Panel) replaceMedia(ctx context.Context, row mediapkg.Row, file incoming) (mediapkg.Row, error) {
	stored, err := p.store(ctx, file)
	if err != nil {
		return mediapkg.Row{}, err
	}
	values, err := stored.values()
	if err == nil {
		values["name"] = file.name
		values["updated_at"] = time.Now().UTC()
		_, err = mediapkg.MediaQuery().WhereEq("id", row.ID).Update(ctx, values)
	}
	if err != nil {
		discard(ctx, stored)

		return mediapkg.Row{}, err
	}
	if d, derr := disk(row.Disk); derr == nil {
		deleteFiles(ctx, d, row.Files())
	}

	return mediapkg.FindMedia(ctx, row.ID)
}

// deleteMedia deletes the row first, then its files. A database rollback cannot
// bring back a deleted file, so the files go only once no row points at them; a
// file that will not delete is logged and left as a harmless stray.
func deleteMedia(ctx context.Context, row mediapkg.Row) error {
	if _, err := mediapkg.MediaQuery().WhereEq("id", row.ID).Delete(ctx); err != nil {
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

package media

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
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
	reasonBlockedURL     = ReasonBlockedURL
	reasonDownloadFailed = ReasonDownload
	reasonStoreFailed    = ReasonStoreFailed
)

type IngestError struct {
	reason string
	cause  error
}

func (e *IngestError) Error() string {
	if e.cause != nil {
		return "media: " + e.reason + ": " + e.cause.Error()
	}

	return "media: " + e.reason
}

func (e *IngestError) Unwrap() error { return e.cause }

// Reason is the localized media refusal category.
func (e *IngestError) Reason() string { return e.reason }

func refused(reason string) error { return &IngestError{reason: reason} }

func storeFailed(err error) error { return &IngestError{reason: reasonStoreFailed, cause: err} }

// Ingestor validates, stores, and persists media library files.
type Ingestor struct {
	Config  *Config
	Uploads uploadspkg.Config
}

// Add adds a local file with the same checks and processing as an upload
// (Config.MaxSize and Accept, SVG cleaning, variants). With a Key it first
// looks for the item added under that Key and returns it with Existed set, so
// re-running an import adds nothing twice. A refused file is an
// *uploads.Refusal; a file that cannot be read or stored is a plain error.
func (m Ingestor) Add(ctx context.Context, in uploadspkg.File) (librarypkg.Item, error) {
	if len(in.Key) > librarypkg.MaxKeyLength {
		return librarypkg.Item{}, fmt.Errorf("media: Add Key is longer than %d bytes", librarypkg.MaxKeyLength)
	}
	if in.Key != "" {
		if item, found, err := m.FindByKey(ctx, in.Key); err != nil || found {
			return item, err
		}
	}
	file, err := uploadspkg.ReadIncoming(in, m.Config.MaxBytes())
	if err != nil {
		return librarypkg.Item{}, err
	}
	row, err := m.Create(ctx, file, in.FolderID, file.Name, in.Alt, in.Key)
	if db.IsUniqueViolation(err) && in.Key != "" {
		// Another import added the same Key in the meantime.
		if item, found, ferr := m.FindByKey(ctx, in.Key); ferr != nil || found {
			return item, ferr
		}
	}
	var refusal *IngestError
	if errors.As(err, &refusal) && refusal.Reason() != reasonStoreFailed {
		return librarypkg.Item{}, uploadspkg.NewRefusal(refusal.Reason(), err)
	}
	if err != nil {
		return librarypkg.Item{}, err
	}

	return Item(ctx, row, false), nil
}

// FindByKey is the item added under key, with Existed set; found is false when
// there is none.
func (m Ingestor) FindByKey(ctx context.Context, key string) (item librarypkg.Item, found bool, err error) {
	if key == "" {
		return librarypkg.Item{}, false, nil
	}
	id, err := librarypkg.MediaQuery().WhereEq(librarypkg.SourceKeyColumn, key).Value[int64](ctx, "id")
	if db.IsNotFound(err) {
		return librarypkg.Item{}, false, nil
	}
	if err != nil {
		return librarypkg.Item{}, false, fmt.Errorf("media: find item by key (has the Feluqa media schema been migrated?): %w", err)
	}
	row, err := librarypkg.FindMedia(ctx, id)
	if err != nil {
		return librarypkg.Item{}, false, err
	}

	return Item(ctx, row, true), true, nil
}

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
func (m Ingestor) vet(file uploadspkg.Incoming) ([]byte, string, error) {
	return uploadspkg.ValidateUpload(file, m.Config, m.Uploads)
}

// store vets the file and writes it with its variants. A failure leaves nothing on the disk.
func (m Ingestor) store(ctx context.Context, file uploadspkg.Incoming) (storedMedia, error) {
	data, mime, err := m.vet(file)
	if err != nil {
		return storedMedia{}, err
	}
	diskName := m.Config.DiskName()
	d, err := mediaDisk(diskName)
	if err != nil {
		return storedMedia{}, storeFailed(err)
	}
	stored := storedMedia{disk: diskName, path: path.Join(DirectoryName, randomName()+"."+uploadspkg.ExtensionFor(file.Name, mime)), mime: mime, size: int64(len(data))}
	if err := d.Put(ctx, stored.path, data); err != nil {
		return storedMedia{}, storeFailed(err)
	}
	if w, h, ok := imagespkg.ImageSize(data); ok {
		width, height := int64(w), int64(h)
		stored.width, stored.height = &width, &height
	}
	stored.sizes = map[string]imagespkg.Variant{}
	if img := imagespkg.DecodeImage(data); img != nil {
		if stored.sizes, err = imagespkg.WriteVariants(ctx, d, img, stored.path, m.Config.ProfilesWithDefaults(), m.Uploads.Images); err != nil {
			imagespkg.DeleteFiles(ctx, d, []string{stored.path})

			return storedMedia{}, storeFailed(err)
		}
	}

	return stored, nil
}

// discard deletes a stored file and its variants after a later step failed.
func discard(ctx context.Context, stored storedMedia) {
	if d, err := mediaDisk(stored.disk); err == nil {
		imagespkg.DeleteFiles(ctx, d, stored.files())
	}
}

// createMedia stores the file and inserts its row (alt and key "" leave them
// null); a failed insert removes the files.
func (m Ingestor) Create(ctx context.Context, file uploadspkg.Incoming, folderID *int64, name, alt, key string) (librarypkg.Row, error) {
	stored, err := m.store(ctx, file)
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
	values["name"] = fallbackName(name, file.Name)
	if alt != "" {
		values["alt"] = alt
	}
	if key != "" {
		values[librarypkg.SourceKeyColumn] = key
	}
	values["created_at"], values["updated_at"] = now, now
	id, err := librarypkg.MediaQuery().InsertGetID(ctx, values)
	if err == nil && id <= 0 {
		err = errors.New("media: the media insert returned no id")
	}
	if err != nil {
		discard(ctx, stored)

		return librarypkg.Row{}, err
	}

	return librarypkg.FindMedia(ctx, id)
}

// replaceMedia stores the new file first, points the row at it, and only then
// removes the replaced file and variants: a refused or failed replacement keeps the current one.
func (m Ingestor) Replace(ctx context.Context, row librarypkg.Row, file uploadspkg.Incoming) (librarypkg.Row, error) {
	stored, err := m.store(ctx, file)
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
	if d, derr := mediaDisk(row.Disk); derr == nil {
		imagespkg.DeleteFiles(ctx, d, row.Files())
	}

	return librarypkg.FindMedia(ctx, row.ID)
}

// deleteMedia deletes the row first, then its files. A database rollback cannot
// bring back a deleted file, so the files go only once no row points at them; a
// file that will not delete is logged and left as a harmless stray.
func (Ingestor) Delete(ctx context.Context, row librarypkg.Row) error {
	if _, err := librarypkg.MediaQuery().WhereEq("id", row.ID).Delete(ctx); err != nil {
		return err
	}
	d, err := mediaDisk(row.Disk)
	if err != nil {
		slog.WarnContext(ctx, "media: files left on an unknown disk", "id", row.ID, "disk", row.Disk, "error", err)

		return nil
	}
	for _, file := range row.Files() {
		if err := d.Delete(ctx, file); err != nil {
			slog.WarnContext(ctx, "media: file not deleted", "id", row.ID, "path", file, "error", err)
		}
	}

	return nil
}

func randomName() string {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	raw := make([]byte, 40)
	if _, err := rand.Read(raw); err != nil {
		panic("media: random filename: " + err.Error())
	}
	for i, b := range raw {
		raw[i] = alphabet[int(b)%len(alphabet)]
	}
	return string(raw)
}

func fallbackName(value, fallback string) string {
	if value != "" {
		return value
	}
	return fallback
}

package forms

import (
	formspkg "go.feluqa.numerimondes.com/forms"
	mediapkg "go.feluqa.numerimondes.com/media"
	"go.feluqa.numerimondes.com/panel/dsl/node"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/request"
	"go.feluqa.numerimondes.com/schemas"
	"mime/multipart"
	"strings"
)

// StoredFile is where an upload landed.
type StoredFile struct {
	Path string `json:"path"`
	URL  string `json:"url"`
}

// SaveUpload is custom storage for an upload: the file and its resolved config in, {path, url} out.
type SaveUpload func(ctx *request.Ctx, file *multipart.FileHeader, config map[string]any) (StoredFile, error)

// UploadField is a file upload to a storage disk.
type UploadField struct {
	FieldBase[*UploadField]
	formspkg.MultipleValues[*UploadField]
	saveFn SaveUpload
}

// SaveUsing replaces the default storage.
func (f *UploadField) SaveUsing(fn SaveUpload) *UploadField {
	f.saveFn = fn

	return f
}

// SaveClosure is the custom storage, nil for the default.
func (f *UploadField) SaveClosure() SaveUpload { return f.saveFn }

// Accept is the accepted MIME types or extensions ("image/*", ".pdf").
func (f *UploadField) Accept(accept ...string) *UploadField {
	return f.Set("accept", strings.Join(accept, ","))
}

// Disk is the storage disk name (default "public").
func (f *UploadField) Disk(disk string) *UploadField { return f.Set("disk", disk) }

// Directory is the subdirectory the file is stored under (default "uploads").
func (f *UploadField) Directory(dir string) *UploadField { return f.Set("directory", dir) }

// Visibility is "public" (default) or "private".
func (f *UploadField) Visibility(visibility string) *UploadField {
	return f.Set("visibility", schemas.OneOf(visibility, []string{"public", "private"}, "upload visibility"))
}

// MaxSize is the max upload size in bytes (default 5 MiB).
func (f *UploadField) MaxSize(bytes int64) *UploadField { return f.Set("maxSize", bytes) }

// ConvertTo converts the stored image: webp, jpeg or png.
func (f *UploadField) ConvertTo(format string) *UploadField {
	return f.setImage("convertTo", schemas.OneOf(format, []string{"webp", "jpeg", "png"}, "convertTo format"))
}

// Quality is the encoder quality (1-100) of the converted image.
func (f *UploadField) Quality(q int) *UploadField { return f.setImage("quality", q) }

// MaxFiles caps the file count when multiple.
func (f *UploadField) MaxFiles(max int) *UploadField { return f.Set("maxFiles", max) }

// Reorderable allows drag-to-reorder when multiple.
func (f *UploadField) Reorderable(state ...bool) *UploadField {
	return f.Set("reorderable", node.Enabled(state))
}

// Crop opens a crop dialog before an image uploads, locked to one aspect ("16:9") or free.
func (f *UploadField) Crop(aspect ...string) *UploadField {
	if len(aspect) == 0 {
		return f.CropAspects("free")
	}

	return f.CropAspects(aspect[0])
}

// CropAspects offers a choice of aspects in the crop dialog, the first preselected.
func (f *UploadField) CropAspects(aspects ...string) *UploadField {
	crop := wire.CopyMap(f.cropOptions())
	values, err := mediapkg.NormalizeCropAspects(aspects)
	if err != nil {
		panic("panel: Upload.CropAspects: " + err.Error())
	}
	crop["aspects"] = values

	return f.setImage("crop", crop)
}

// CropCircle is a round crop mask (avatars); it defaults the aspect to 1:1.
func (f *UploadField) CropCircle(state ...bool) *UploadField {
	on := node.Enabled(state)
	current := f.cropOptions()
	if current == nil && !on {
		return f
	}
	crop := wire.CopyMap(current)
	if current == nil {
		crop["aspects"] = []string{"1:1"}
	}
	crop["shape"] = map[bool]string{true: "round", false: "rect"}[on]

	return f.setImage("crop", crop)
}

func (f *UploadField) cropOptions() map[string]any {
	image, _ := f.Opts["image"].(map[string]any)
	crop, _ := image["crop"].(map[string]any)

	return crop
}

func (f *UploadField) setImage(key string, value any) *UploadField {
	image, _ := f.Opts["image"].(map[string]any)
	image = wire.CopyMap(image)
	image[key] = value

	return f.Set("image", image)
}

// NewUpload creates a file upload field.
func NewUpload(name string) *UploadField {
	f := &UploadField{}

	return build(f, &f.FieldBase, "upload", name, &f.MultipleValues)
}

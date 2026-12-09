package media

import (
	"context"
	"image"
	"path"
	"strings"

	"go.laravel.com/storage"
)

// WriteVariants stores a resized copy per profile next to the original
// (dir/stem-profile.ext). A width-only profile no narrower than the image is
// skipped. When a write fails, the variants already written are deleted.
func WriteVariants(ctx context.Context, d *storage.Disk, img image.Image, original string, profiles []Profile, uploads Uploads) (map[string]Variant, error) {
	out := map[string]Variant{}
	stem := strings.TrimSuffix(original, path.Ext(original))
	for _, profile := range profiles {
		resized, ok := FitInside(img, profile)
		if !ok {
			continue
		}
		data, mime, ext, err := EncodeVariant(resized, profile, uploads.Images)
		if err == nil {
			variantPath := stem + "-" + profile.Name + "." + ext
			err = d.Put(ctx, variantPath, data)
			out[profile.Name] = Variant{Path: variantPath, Width: resized.Bounds().Dx(), Height: resized.Bounds().Dy(), Mime: mime}
		}
		if err != nil {
			DeleteFiles(ctx, d, VariantPaths(out))

			return nil, err
		}
	}

	return out, nil
}

// VariantPaths returns the stored path of each variant.
func VariantPaths(variants map[string]Variant) []string {
	out := make([]string, 0, len(variants))
	for _, v := range variants {
		out = append(out, v.Path)
	}

	return out
}

// DeleteFiles removes paths from a disk, best effort. Cleanup must not hide
// the error that caused it.
func DeleteFiles(ctx context.Context, d *storage.Disk, paths []string) {
	for _, p := range paths {
		_ = d.Delete(ctx, p)
	}
}

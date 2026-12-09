package panel

import (
	"context"
	"image"
	"path"
	"strings"

	mediapkg "go.feluqa.numerimondes.com/media"
	"go.laravel.com/storage"
)

// writeVariants stores a resized copy per profile next to the original
// (dir/stem-profile.ext). A width-only profile no narrower than the image is
// skipped. When a write fails, the variants already written are deleted.
func (p *Panel) writeVariants(ctx context.Context, d *storage.Disk, img image.Image, original string, profiles []mediapkg.Profile) (map[string]mediapkg.Variant, error) {
	out := map[string]mediapkg.Variant{}
	stem := strings.TrimSuffix(original, path.Ext(original))
	for _, profile := range profiles {
		resized, ok := mediapkg.FitInside(img, profile)
		if !ok {
			continue
		}
		data, mime, ext, err := mediapkg.EncodeVariant(resized, profile, p.Uploads.Images)
		if err == nil {
			variantPath := stem + "-" + profile.Name + "." + ext
			err = d.Put(ctx, variantPath, data)
			out[profile.Name] = mediapkg.Variant{Path: variantPath, Width: resized.Bounds().Dx(), Height: resized.Bounds().Dy(), Mime: mime}
		}
		if err != nil {
			deleteFiles(ctx, d, variantPaths(out))

			return nil, err
		}
	}

	return out, nil
}

func variantPaths(variants map[string]mediapkg.Variant) []string {
	out := make([]string, 0, len(variants))
	for _, v := range variants {
		out = append(out, v.Path)
	}

	return out
}

// deleteFiles removes paths from the disk, best effort: a cleanup after a
// failure must not hide the failure.
func deleteFiles(ctx context.Context, d *storage.Disk, paths []string) {
	for _, p := range paths {
		_ = d.Delete(ctx, p)
	}
}

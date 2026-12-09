package panel

import (
	mediapkg "go.feluqa.numerimondes.com/media"
	"bytes"
	"context"
	"image"
	"image/jpeg"
	"image/png"
	"path"
	"strings"

	// Decoders for image.Decode: GIF, BMP and WebP originals get variants too.
	_ "image/gif"

	"github.com/HugoSmits86/nativewebp"
	_ "golang.org/x/image/bmp"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"go.laravel.com/storage"
)

// maxDecodePixels keeps a decompression bomb from being decoded: a larger image
// keeps its dimensions but gets no variants.
const maxDecodePixels = 50_000_000

const defaultJPEGQuality = 82

// imageSize is the raster image's width and height, false for anything else (SVG, PDF…).
func imageSize(data []byte) (int, int, bool) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 {
		return 0, 0, false
	}

	return cfg.Width, cfg.Height, true
}

// decodeImage is the decoded raster image, nil when it is not one or is too large.
func decodeImage(data []byte) image.Image {
	w, h, ok := imageSize(data)
	if !ok || w*h > maxDecodePixels {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}

	return img
}

// writeVariants stores a resized copy per profile next to the original
// (dir/stem-profile.ext). A width-only profile no narrower than the image is
// skipped. When a write fails, the variants already written are deleted.
func (p *Panel) writeVariants(ctx context.Context, d *storage.Disk, img image.Image, original string, profiles []mediapkg.Profile) (map[string]mediaVariant, error) {
	out := map[string]mediaVariant{}
	stem := strings.TrimSuffix(original, path.Ext(original))
	for _, profile := range profiles {
		resized, ok := fitInside(img, profile)
		if !ok {
			continue
		}
		data, mime, ext, err := p.encodeVariant(resized, profile)
		if err == nil {
			variantPath := stem + "-" + profile.Name + "." + ext
			err = d.Put(ctx, variantPath, data)
			out[profile.Name] = mediaVariant{Path: variantPath, Width: resized.Bounds().Dx(), Height: resized.Bounds().Dy(), Mime: mime}
		}
		if err != nil {
			deleteFiles(ctx, d, variantPaths(out))

			return nil, err
		}
	}

	return out, nil
}

func variantPaths(variants map[string]mediaVariant) []string {
	out := make([]string, 0, len(variants))
	for _, v := range variants {
		out = append(out, v.Path)
	}

	return out
}

// fitInside scales img to fit the profile's box, never up; false when a
// responsive profile would not make the image smaller.
func fitInside(img image.Image, profile mediapkg.Profile) (image.Image, bool) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if profile.Height == 0 && w <= profile.Width {
		return nil, false
	}
	scale := min(float64(profile.Width)/float64(w), 1)
	if profile.Height > 0 {
		scale = min(scale, float64(profile.Height)/float64(h))
	}
	newW := max(int(float64(w)*scale+0.5), 1)
	newH := max(int(float64(h)*scale+0.5), 1)
	dst := image.NewNRGBA(image.Rect(0, 0, newW, newH))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, img.Bounds(), draw.Src, nil)

	return dst, true
}

// encodeVariant encodes in the profile's format. WebP goes through the host's
// Uploads.Images converter when set, else the lossless pure-Go encoder; any
// failure falls back to PNG, like PHP when GD cannot encode a format.
func (p *Panel) encodeVariant(img image.Image, profile mediapkg.Profile) ([]byte, string, string, error) {
	var buf bytes.Buffer
	switch profile.Format {
	case "jpeg":
		quality := profile.Quality
		if quality <= 0 {
			quality = defaultJPEGQuality
		}
		if jpeg.Encode(&buf, img, &jpeg.Options{Quality: min(quality, 100)}) == nil {
			return buf.Bytes(), "image/jpeg", "jpg", nil
		}
	case "webp":
		if out, mime, ext, ok := p.convertWebP(img, profile.Quality); ok {
			return out, mime, ext, nil
		}
		if nativewebp.Encode(&buf, img, nil) == nil {
			return buf.Bytes(), "image/webp", "webp", nil
		}
	}
	buf.Reset()
	if err := png.Encode(&buf, img); err != nil {
		return nil, "", "", err
	}

	return buf.Bytes(), "image/png", "png", nil
}

func (p *Panel) convertWebP(img image.Image, quality int) ([]byte, string, string, bool) {
	convert := p.Uploads.Images
	if convert == nil {
		return nil, "", "", false
	}
	var source bytes.Buffer
	if png.Encode(&source, img) != nil {
		return nil, "", "", false
	}
	out, mime, ext, err := convert(source.Bytes(), "webp", quality)
	if err != nil || out == nil {
		return nil, "", "", false
	}

	return out, mime, ext, true
}

// deleteFiles removes paths from the disk, best effort: a cleanup after a
// failure must not hide the failure.
func deleteFiles(ctx context.Context, d *storage.Disk, paths []string) {
	for _, p := range paths {
		_ = d.Delete(ctx, p)
	}
}

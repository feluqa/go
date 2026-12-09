package media

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"

	"github.com/HugoSmits86/nativewebp"
	_ "golang.org/x/image/bmp"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
	_ "image/gif"
)

const maxDecodePixels = 50_000_000
const defaultJPEGQuality = 82

// ImageSize returns raster dimensions, false for non-raster or invalid data.
func ImageSize(data []byte) (int, int, bool) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 {
		return 0, 0, false
	}
	return cfg.Width, cfg.Height, true
}

// DecodeImage decodes a raster under the pixel limit; oversized images are not decoded.
func DecodeImage(data []byte) image.Image {
	w, h, ok := ImageSize(data)
	if !ok || int64(w)*int64(h) > maxDecodePixels {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	return img
}

// FitInside resizes img to fit a profile without upscaling.
func FitInside(img image.Image, profile Profile) (image.Image, bool) {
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

// EncodeVariant encodes an image in profile's format, using converter for custom WebP encoding.
func EncodeVariant(img image.Image, profile Profile, converter ImageConverter) ([]byte, string, string, error) {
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
		if converter != nil {
			var source bytes.Buffer
			if png.Encode(&source, img) == nil {
				out, mimeType, ext, err := converter(source.Bytes(), "webp", profile.Quality)
				if err == nil && out != nil {
					return out, mimeType, ext, nil
				}
			}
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

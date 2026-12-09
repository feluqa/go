package images

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestImagePipelineReportsSizeAndDoesNotUpscale(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 40, 20))
	source.Set(5, 5, color.RGBA{R: 255, A: 255})
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, source); err != nil {
		t.Fatal(err)
	}
	width, height, ok := ImageSize(encoded.Bytes())
	if !ok || width != 40 || height != 20 {
		t.Fatalf("ImageSize = %d x %d, %v", width, height, ok)
	}
	decoded := DecodeImage(encoded.Bytes())
	if decoded == nil {
		t.Fatal("DecodeImage returned nil")
	}
	if _, ok := FitInside(decoded, Profile{Width: 80}); ok {
		t.Fatal("responsive profile upscaled an image")
	}
	resized, ok := FitInside(decoded, Profile{Width: 20, Height: 20})
	if !ok || resized.Bounds().Dx() != 20 || resized.Bounds().Dy() != 10 {
		t.Fatalf("FitInside = %v, %v", resized, ok)
	}
}

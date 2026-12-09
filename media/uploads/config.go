package uploads

import (
	"go.feluqa.numerimondes.com/media/images"
	svgclean "go.feluqa.numerimondes.com/support/svg"
)

// Config sets upload-specific conversion and SVG sanitization behavior.
type Config struct {
	Images images.Converter
	// SanitizeSVG cleans an SVG upload (upload fields and the media library);
	// nil uses the built-in SanitizeSVG.
	SanitizeSVG func(svg []byte) ([]byte, error)
}

// sanitizeSVG is the host's SVG cleaner, else the built-in one.
func (u Config) SanitizeSVGBytes(svg []byte) ([]byte, error) {
	if u.SanitizeSVG != nil {
		return u.SanitizeSVG(svg)
	}

	return svgclean.SanitizeSVG(svg)
}

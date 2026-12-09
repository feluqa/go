package media

import svgclean "go.feluqa.numerimondes.com/support/svg"

// ImageConverter converts an uploaded image for ConvertTo; nil keeps the original.
type ImageConverter func(data []byte, format string, quality int) (out []byte, mimeType, ext string, err error)

// Uploads configures the upload endpoint. Disks are the host's storage disks,
// named by Upload.Disk ("public" by default).
type Uploads struct {
	Images ImageConverter
	// SanitizeSVG cleans an SVG upload (upload fields and the media library);
	// nil uses the built-in SanitizeSVG.
	SanitizeSVG func(svg []byte) ([]byte, error)
}

// sanitizeSVG is the host's SVG cleaner, else the built-in one.
func (u Uploads) SanitizeSVGBytes(svg []byte) ([]byte, error) {
	if u.SanitizeSVG != nil {
		return u.SanitizeSVG(svg)
	}

	return svgclean.SanitizeSVG(svg)
}

package images

// Profile describes a resized variant: the image is scaled to fit inside
// Width×Height, never upscaled. Height 0 is a width-only (responsive) profile,
// skipped for an image no wider than Width.
type Profile struct {
	Name    string
	Width   int
	Height  int
	Format  string
	Quality int
}

// Variant describes a stored resized copy.
type Variant struct {
	Path   string `json:"path"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Mime   string `json:"mime"`
}

// Converter converts an uploaded image for a requested format.
type Converter func(data []byte, format string, quality int) (out []byte, mimeType, ext string, err error)

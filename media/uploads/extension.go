package uploads

import (
	"path"
	"slices"
	"strings"
)

var knownExtensions = map[string]string{
	"image/png": "png", "image/jpeg": "jpg", "image/gif": "gif", "image/webp": "webp", "image/avif": "avif",
	"image/svg+xml": "svg", "application/pdf": "pdf", "application/zip": "zip", "application/gzip": "gz",
	"video/webm": "webm", "video/mp4": "mp4", "audio/mpeg": "mp3", "audio/ogg": "ogg", "audio/wav": "wav",
}

// ExtensionFor picks a stable storage extension from the detected MIME type,
// preserving a small set of safe document extensions when no MIME mapping exists.
func ExtensionFor(name, mime string) string {
	if ext, ok := knownExtensions[mime]; ok {
		return ext
	}
	claimed := strings.ToLower(strings.TrimPrefix(path.Ext(name), "."))
	if slices.Contains(safePassthroughExtensions, claimed) {
		return claimed
	}
	return "bin"
}

var safePassthroughExtensions = strings.Fields("txt csv tsv json md rtf doc docx xls xlsx ppt pptx odt ods odp epub heic mov m4a")

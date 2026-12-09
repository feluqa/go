package media

import "io"

// Incoming is file data after the HTTP or host API has read it and before the
// media package validates its claimed type and size.
type Incoming struct {
	Data    []byte
	Name    string
	Claimed string
}

const (
	ReasonMIMEForbidden = "mime_not_allowed"
	ReasonTooLarge      = "file_too_large"
	ReasonSVGInvalid    = "svg_invalid"
	ReasonBlockedURL    = "blocked_url"
	ReasonDownload      = "download_failed"
	ReasonStoreFailed   = "store_failed"
)

// Import describes a remote file to add to the media library.
type MediaImport struct {
	URL      string
	FolderID *int64
	Name     string
	Alt      string
}

// File describes a local file to add to the media library.
type MediaFile struct {
	Path     string
	Body     io.Reader
	Name     string
	Mime     string
	Key      string
	FolderID *int64
	Alt      string
}

// Item identifies a media library record and its original URL.
type MediaItem struct {
	ID      int64
	URL     string
	Existed bool
}

// Refusal describes a rejected media file and its translated reason key.
type MediaRefusal struct {
	Reason string
	cause  error
}

// NewRefusal creates a refusal with its underlying cause.
func NewMediaRefusal(reason string, cause error) *MediaRefusal {
	return &MediaRefusal{Reason: reason, cause: cause}
}

func (e *MediaRefusal) Error() string { return "media: file refused: " + e.Reason }
func (e *MediaRefusal) Unwrap() error { return e.cause }

// ImportError describes a failed remote media fetch. Refused input uses
// MediaRefusal; transport and response failures use the download_failed key.
type ImportError struct {
	Reason string
	cause  error
}

// NewImportError wraps the cause of a remote media import failure.
func NewImportError(reason string, cause error) *ImportError {
	return &ImportError{Reason: reason, cause: cause}
}

func (e *ImportError) Error() string { return "media: import failed: " + e.Reason }
func (e *ImportError) Unwrap() error { return e.cause }

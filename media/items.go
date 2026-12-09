package media

import "io"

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

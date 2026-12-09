package admin

import (
	"context"
	"errors"
)

// MediaImport is a file ImportMedia adds to the library.
type MediaImport struct {
	// URL is the file to download: http(s), on Media.AllowedHosts, public only.
	URL string
	// FolderID is the folder it goes in; nil for the root.
	FolderID *int64
	// Name is the library name; "" takes the URL's file name.
	Name string
	// Alt is the alt text; "" leaves it empty.
	Alt string
}

// MediaItem is a library item as ImportMedia and AddMedia return it: its id
// and the URL of the original file (relative when the disk's URL base is).
type MediaItem struct {
	ID  int64
	URL string
	// Existed: AddMedia found the item under its Key and added nothing.
	Existed bool
}

// MediaRefusal is a file the library refused. Reason is the key of its
// message under media.errors (mime_not_allowed, file_too_large, svg_invalid,
// blocked_url, download_failed): ctx.Trans("media.errors." + Reason).
type MediaRefusal struct {
	Reason string
	cause  error
}

// Error implements error.
func (e *MediaRefusal) Error() string { return "admin: media refused: " + e.Reason }

// Unwrap returns the cause of the refusal, such as a failed download.
func (e *MediaRefusal) Unwrap() error { return e.cause }

// ImportMedia downloads a file into the media library the way the library's
// URL import does (Media.AllowedHosts, public addresses only, no redirects,
// MaxSize and Accept, variants), for a package's own endpoint such as the
// cms pages API. A refused file is a *MediaRefusal; a store that failed is
// reported as download_failed, as the URL import does. It needs Panel.Media.
// It checks no permission: the caller authorizes the request first, as the
// library's own routes do (the cms API asks for its media ability).
func (p *Panel) ImportMedia(ctx context.Context, in MediaImport) (MediaItem, error) {
	if p.Media == nil {
		return MediaItem{}, errors.New("admin: ImportMedia needs Panel.Media")
	}
	file, err := p.download(ctx, in.URL)
	if err == nil {
		var row mediaRow
		if row, err = p.createMedia(ctx, file, in.FolderID, in.Name, in.Alt, ""); err == nil {
			return MediaItem{ID: row.ID, URL: mediaURL(ctx, row)}, nil
		}
	}
	var refusal *ingestError
	if !errors.As(err, &refusal) {
		return MediaItem{}, err
	}
	reason := refusal.reason
	if reason == reasonStoreFailed {
		reason = reasonDownloadFailed
	}

	return MediaItem{}, &MediaRefusal{Reason: reason, cause: err}
}

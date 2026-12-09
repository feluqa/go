package panel

import (
	"context"
	"errors"
	mediapkg "go.feluqa.numerimondes.com/media"
)

// ImportMedia downloads a file into the media library the way the library's
// URL import does (Media.AllowedHosts, public addresses only, no redirects,
// MaxSize and Accept, variants), for a package's own endpoint such as the
// cms pages API. A refused file is a *media.MediaRefusal; a store that failed is
// reported as download_failed, as the URL import does. It needs Panel.Media.
// It checks no permission: the caller authorizes the request first, as the
// library's own routes do (the cms API asks for its media ability).
func (p *Panel) ImportMedia(ctx context.Context, in mediapkg.MediaImport) (mediapkg.MediaItem, error) {
	if p.Media == nil {
		return mediapkg.MediaItem{}, errors.New("panel: ImportMedia needs Panel.Media")
	}
	file, err := p.download(ctx, in.URL)
	if err == nil {
		var row mediapkg.Row
		if row, err = p.createMedia(ctx, file, in.FolderID, in.Name, in.Alt, ""); err == nil {
			return mediapkg.MediaItem{ID: row.ID, URL: mediaURL(ctx, row)}, nil
		}
	}
	var refusal *ingestError
	if !errors.As(err, &refusal) {
		return mediapkg.MediaItem{}, err
	}
	reason := refusal.reason
	if reason == reasonStoreFailed {
		reason = reasonDownloadFailed
	}

	return mediapkg.MediaItem{}, mediapkg.NewMediaRefusal(reason, err)
}

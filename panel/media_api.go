package panel

import (
	"context"
	"errors"
	mediapkg "go.feluqa.numerimondes.com/media"
	librarypkg "go.feluqa.numerimondes.com/media/library"
	uploadspkg "go.feluqa.numerimondes.com/media/uploads"
)

// ImportMedia downloads a file into the media library the way the library's
// URL import does (Media.AllowedHosts, public addresses only, no redirects,
// MaxSize and Accept, variants), for a package's own endpoint such as the
// cms pages API. A refused file is an *uploads.Refusal; a store that failed is
// reported as download_failed, as the URL import does. It needs Panel.Media.
// It checks no permission: the caller authorizes the request first, as the
// library's own routes do (the cms API asks for its media ability).
func (p *Panel) ImportMedia(ctx context.Context, in mediapkg.MediaImport) (librarypkg.Item, error) {
	if p.Media == nil {
		return librarypkg.Item{}, errors.New("panel: ImportMedia needs Panel.Media")
	}
	file, err := p.download(ctx, in.URL)
	if err == nil {
		var row librarypkg.Row
		if row, err = p.createMedia(ctx, file, in.FolderID, in.Name, in.Alt, ""); err == nil {
			return librarypkg.Item{ID: row.ID, URL: mediaURL(ctx, row)}, nil
		}
	}
	var refusal *ingestError
	if !errors.As(err, &refusal) {
		return librarypkg.Item{}, err
	}
	reason := refusal.reason
	if reason == reasonStoreFailed {
		reason = reasonDownloadFailed
	}

	return librarypkg.Item{}, uploadspkg.NewRefusal(reason, err)
}

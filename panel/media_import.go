package panel

import (
	"context"

	mediapkg "go.feluqa.numerimondes.com/media"
	uploadspkg "go.feluqa.numerimondes.com/media/uploads"
)

// download adapts a validated media package result to the panel storage path.
func (p *Panel) download(ctx context.Context, raw string) (uploadspkg.Incoming, error) {
	file, err := mediapkg.Download(ctx, p.Media, raw)
	if err != nil {
		return uploadspkg.Incoming{}, err
	}
	return uploadspkg.Incoming{Data: file.Data, Name: file.Name, Claimed: file.Claimed}, nil
}

package panel

import (
	"context"

	mediapkg "go.feluqa.numerimondes.com/media"
)

// download adapts a validated media package result to the panel storage path.
func (p *Panel) download(ctx context.Context, raw string) (mediapkg.Incoming, error) {
	file, err := mediapkg.Download(ctx, p.Media, raw)
	if err != nil {
		return mediapkg.Incoming{}, err
	}
	return mediapkg.Incoming{Data: file.Data, Name: file.Name, Claimed: file.Claimed}, nil
}

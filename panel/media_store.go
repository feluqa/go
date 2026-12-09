package panel

import (
	"context"

	librarypkg "go.feluqa.numerimondes.com/media/library"
)

// mediaItem adapts a row to the API representation using its configured disk.
func mediaItem(ctx context.Context, row librarypkg.Row) map[string]any {
	link := func(path string) string {
		d, err := disk(row.Disk)
		if err != nil {
			return ""
		}
		url, err := d.URL(ctx, path)
		if err != nil {
			return ""
		}
		return url
	}
	return librarypkg.ItemData(row, link)
}

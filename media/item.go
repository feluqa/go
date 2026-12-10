package media

import (
	"context"

	librarypkg "go.feluqa.numerimondes.com/media/library"
)

// ItemData adapts a stored media row to the API representation using its disk.
func ItemData(ctx context.Context, row librarypkg.Row) map[string]any {
	link := func(path string) string {
		d, err := mediaDisk(row.Disk)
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

// Item returns the public library item corresponding to a stored media row.
func Item(ctx context.Context, row librarypkg.Row, existed bool) librarypkg.Item {
	url, _ := ItemData(ctx, row)["url"].(string)
	return librarypkg.Item{ID: row.ID, URL: url, Existed: existed}
}

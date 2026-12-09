package panel

import (
	"context"
	mediapkg "go.feluqa.numerimondes.com/media"
)

// mediaItem is the wire MediaItem; URLs come from the row's own disk.
func mediaItem(ctx context.Context, row mediapkg.Row) map[string]any {
	link := func(path string) string {
		d, err := disk(row.Disk)
		if err != nil {
			return ""
		}
		u, err := d.URL(ctx, path)
		if err != nil {
			return ""
		}

		return u
	}
	sizes := map[string]any{}
	for name, v := range row.Variants() {
		sizes[name] = map[string]any{"url": link(v.Path), "width": v.Width, "height": v.Height, "mime": v.Mime}
	}
	createdAt := ""
	if row.CreatedAt != nil {
		createdAt = row.CreatedAt.UTC().Format("2006-01-02T15:04:05+00:00")
	}

	return map[string]any{
		"id":          row.ID,
		"name":        row.Name,
		"folderId":    row.FolderID,
		"mime":        row.Mime,
		"size":        row.Size,
		"width":       row.Width,
		"height":      row.Height,
		"url":         link(row.Path),
		"sizes":       sizes,
		"alt":         row.Alt,
		"description": row.Description,
		"tags":        row.Tags(),
		"createdAt":   createdAt,
	}
}

package library

// ItemData returns the media library's client representation. link resolves a
// path on the row's disk to its public URL.
func ItemData(row Row, link func(string) string) map[string]any {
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

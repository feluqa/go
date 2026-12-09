package panel

import (
	mediapkg "go.feluqa.numerimondes.com/media"
	"context"
	"encoding/json"
	"errors"
	"time"

	"go.laravel.com/db"
)

type mediaRow struct {
	ID          int64      `db:"id"`
	FolderID    *int64     `db:"folder_id"`
	Name        string     `db:"name"`
	Disk        string     `db:"disk"`
	Path        string     `db:"path"`
	Mime        string     `db:"mime"`
	Size        int64      `db:"size"`
	Width       *int64     `db:"width"`
	Height      *int64     `db:"height"`
	Sizes       *string    `db:"sizes"`
	Alt         *string    `db:"alt"`
	Description *string    `db:"description"`
	Tags        *string    `db:"tags"`
	CreatedAt   *time.Time `db:"created_at"`
	UpdatedAt   *time.Time `db:"updated_at"`
}

type folderRow struct {
	ID       int64  `db:"id"`
	Name     string `db:"name"`
	ParentID *int64 `db:"parent_id"`
}

// mediaVariant is one stored conversion, as PHP keeps it in `sizes`.
type mediaVariant struct {
	Path   string `json:"path"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Mime   string `json:"mime"`
}

var errMediaMissing = errors.New("panel: media not found")

var mediaColumns = []string{
	"id", "folder_id", "name", "disk", "path", "mime", "size", "width", "height", "sizes", "alt",
	"description", "tags", "created_at", "updated_at",
}

func mediaQuery() *db.Query { return db.Table(mediapkg.TableName) }

func mediaRows() *db.Query { return mediaQuery().Select(mediaColumns...) }

func foldersQuery() *db.Query { return db.Table(mediapkg.FoldersTableName) }

func findMedia(ctx context.Context, id int64) (mediaRow, error) {
	rows, err := mediaRows().WhereEq("id", id).Limit(1).Get[mediaRow](ctx)
	if err != nil {
		return mediaRow{}, err
	}
	if len(rows) == 0 {
		return mediaRow{}, errMediaMissing
	}

	return rows[0], nil
}

func findFolder(ctx context.Context, id int64) (folderRow, bool, error) {
	rows, err := foldersQuery().Select("id", "name", "parent_id").WhereEq("id", id).Limit(1).Get[folderRow](ctx)
	if err != nil || len(rows) == 0 {
		return folderRow{}, false, err
	}

	return rows[0], true, nil
}

func folderExists(ctx context.Context, id int64) (bool, error) {
	return foldersQuery().WhereEq("id", id).Exists(ctx)
}

// variants reads the row's `sizes`; a malformed value is no variants.
func (row mediaRow) variants() map[string]mediaVariant {
	out := map[string]mediaVariant{}
	if row.Sizes != nil {
		_ = json.Unmarshal([]byte(*row.Sizes), &out)
	}

	return out
}

func (row mediaRow) tags() []string {
	out := []string{}
	if row.Tags != nil {
		_ = json.Unmarshal([]byte(*row.Tags), &out)
	}
	if out == nil {
		return []string{}
	}

	return out
}

// files are the original and every variant path, for deletion.
func (row mediaRow) files() []string {
	out := []string{}
	if row.Path != "" {
		out = append(out, row.Path)
	}
	for _, v := range row.variants() {
		if v.Path != "" {
			out = append(out, v.Path)
		}
	}

	return out
}

// mediaItem is the wire MediaItem; URLs come from the row's own disk.
func mediaItem(ctx context.Context, row mediaRow) map[string]any {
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
	for name, v := range row.variants() {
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
		"tags":        row.tags(),
		"createdAt":   createdAt,
	}
}

func folderItem(f folderRow) map[string]any {
	return map[string]any{"id": f.ID, "name": f.Name, "parentId": f.ParentID}
}

func folderItems(rows []folderRow) []any {
	out := make([]any, len(rows))
	for i, f := range rows {
		out[i] = folderItem(f)
	}

	return out
}

func jsonText(v any) (string, error) {
	raw, err := json.Marshal(v)

	return string(raw), err
}

package library

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"go.feluqa.numerimondes.com/data"
	"go.feluqa.numerimondes.com/media/images"
	"go.laravel.com/db"
)

// Row is one persisted media library item.
type Row struct {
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
	TagsValue   *string    `db:"tags"`
	CreatedAt   *time.Time `db:"created_at"`
	UpdatedAt   *time.Time `db:"updated_at"`
}

// Folder is one persisted media folder.
type Folder struct {
	ID       int64  `db:"id"`
	Name     string `db:"name"`
	ParentID *int64 `db:"parent_id"`
}

// Item identifies a media library record and its original URL.
type Item struct {
	ID      int64
	URL     string
	Existed bool
}

var ErrNotFound = errors.New("media: item not found")

var columns = []string{"id", "folder_id", "name", "disk", "path", "mime", "size", "width", "height", "sizes", "alt", "description", "tags", "created_at", "updated_at"}

// MediaColumnNames returns the columns needed to decode a full media row.
func MediaColumnNames() []string { return append([]string(nil), columns...) }

func MediaQuery() *db.Query   { return db.Table(TableName) }
func MediaRows() *db.Query    { return MediaQuery().Select(columns...) }
func FoldersQuery() *db.Query { return db.Table(FoldersTableName) }

// Listing is one bounded media library page with its root/current folders.
type Listing struct {
	Rows    []Row
	Folders []Folder
	Total   int
}

// List returns media in a folder, applying its search, stable sort and page window.
func List(ctx context.Context, folder, search, sort string, desc bool, page, perPage int) (Listing, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 24
	}
	if perPage > 200 {
		perPage = 200
	}
	if sort != "name" && sort != "size" && sort != "created_at" {
		sort = "created_at"
	}
	files := inFolder(MediaQuery(), "folder_id", folder)
	if search != "" {
		files = data.Contains(files, "name", search)
	}
	total, err := files.Count(ctx)
	if err != nil {
		return Listing{}, err
	}
	direction := db.Asc
	if desc {
		direction = db.Desc
	}
	rows, err := files.Select(columns...).OrderByDirection(sort, direction).OrderByDirection("id", direction).
		Offset((page - 1) * perPage).Limit(perPage).Get[Row](ctx)
	if err != nil {
		return Listing{}, err
	}
	folders, err := inFolder(FoldersQuery(), "parent_id", folder).Select("id", "name", "parent_id").OrderBy("name").Get[Folder](ctx)
	if err != nil {
		return Listing{}, err
	}
	return Listing{Rows: rows, Folders: folders, Total: total}, nil
}

func inFolder(q *db.Query, column, folder string) *db.Query {
	if folder == "" {
		return q.WhereNull(column)
	}
	id, err := strconv.ParseInt(folder, 10, 64)
	if err != nil {
		id = 0
	}
	return q.WhereEq(column, id)
}

func FindMedia(ctx context.Context, id int64) (Row, error) {
	rows, err := MediaRows().WhereEq("id", id).Limit(1).Get[Row](ctx)
	if err != nil {
		return Row{}, err
	}
	if len(rows) == 0 {
		return Row{}, ErrNotFound
	}
	return rows[0], nil
}

func FindFolder(ctx context.Context, id int64) (Folder, bool, error) {
	rows, err := FoldersQuery().Select("id", "name", "parent_id").WhereEq("id", id).Limit(1).Get[Folder](ctx)
	if err != nil || len(rows) == 0 {
		return Folder{}, false, err
	}
	return rows[0], true, nil
}

func FolderExists(ctx context.Context, id int64) (bool, error) {
	return FoldersQuery().WhereEq("id", id).Exists(ctx)
}

func (row Row) Variants() map[string]images.Variant {
	out := map[string]images.Variant{}
	if row.Sizes != nil {
		_ = json.Unmarshal([]byte(*row.Sizes), &out)
	}
	return out
}

func (row Row) Tags() []string {
	out := []string{}
	if row.TagsValue != nil {
		_ = json.Unmarshal([]byte(*row.TagsValue), &out)
	}
	if out == nil {
		return []string{}
	}
	return out
}

func (row Row) Files() []string {
	out := []string{}
	if row.Path != "" {
		out = append(out, row.Path)
	}
	for _, variant := range row.Variants() {
		if variant.Path != "" {
			out = append(out, variant.Path)
		}
	}
	return out
}

// FolderItem converts a folder to its frontend representation.
func FolderItem(folder Folder) map[string]any {
	return map[string]any{"id": folder.ID, "name": folder.Name, "parentId": folder.ParentID}
}

// FolderItems converts folders to frontend representations.
func FolderItems(rows []Folder) []any {
	out := make([]any, len(rows))
	for i, folder := range rows {
		out[i] = FolderItem(folder)
	}
	return out
}

// JSONText encodes a JSON value for database text columns.
func JSONText(value any) (string, error) {
	raw, err := json.Marshal(value)
	return string(raw), err
}

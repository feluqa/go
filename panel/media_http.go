package panel

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	formspkg "go.feluqa.numerimondes.com/forms"
	mediapkg "go.feluqa.numerimondes.com/media"
	librarypkg "go.feluqa.numerimondes.com/media/library"
	uploadspkg "go.feluqa.numerimondes.com/media/uploads"
	"io"
	stdmime "mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"go.feluqa.numerimondes.com/data"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

// mediaCall is one media API request.
type mediaCall struct {
	p   *Panel
	r   *web.Request
	ctx *Ctx
}

// mediaRoute is the media library's API under {prefix}/api/media, the same
// routes and JSON as PHP's MediaController family.
func (p *Panel) mediaRoute(r *web.Request, path string) *web.Response {
	parts := strings.Split(path, "/")
	if len(parts) < 2 || parts[0] != "api" || parts[1] != "media" || p.Media == nil {
		return nil
	}
	if p.user(r) == nil && (p.loginPath() != "" || !p.AllowGuests) {
		return jsonStatus(http.StatusUnauthorized, "Unauthenticated.")
	}
	ctx, err := p.requestCtx(r)
	if err != nil {
		return web.Fail(err)
	}
	c := &mediaCall{p: p, r: r, ctx: ctx}
	if gate := p.Media.Gate; gate != "" && !c.ctx.can(gate, nil) {
		return jsonStatus(http.StatusForbidden, "This action is unauthorized.")
	}
	run := c.handler(parts[2:])
	if run == nil {
		return jsonStatus(http.StatusNotFound, "Not Found")
	}
	res, err := run()
	if err != nil {
		return c.fail(err)
	}

	return res
}

// handler picks the route; nil is a 404.
func (c *mediaCall) handler(rest []string) func() (*web.Response, error) {
	method := c.r.Method
	if method == http.MethodHead {
		method = http.MethodGet
	}
	first, second := part(rest, 0), part(rest, 1)
	if len(rest) > 2 || (first == "" && len(rest) > 1) {
		return nil
	}
	if first == "folders" {
		return c.folderHandler(method, second)
	}
	if first == "" || first == "upload" || first == "import-url" {
		switch {
		case first == "" && method == http.MethodGet:
			return c.index
		case first == "upload" && second == "" && method == http.MethodPost:
			return c.upload
		case first == "import-url" && second == "" && method == http.MethodPost:
			return c.importURL
		}

		return nil
	}
	id, err := strconv.ParseInt(first, 10, 64)
	if err != nil || !digits.MatchString(first) {
		return nil
	}
	switch {
	case second == "" && method == http.MethodGet:
		return func() (*web.Response, error) { return c.show(id) }
	case second == "" && method == http.MethodPatch:
		return func() (*web.Response, error) { return c.update(id) }
	case second == "" && method == http.MethodDelete:
		return func() (*web.Response, error) { return c.destroy(id) }
	case second == "download" && method == http.MethodGet:
		return func() (*web.Response, error) { return c.downloadFile(id) }
	case second == "replace" && method == http.MethodPost:
		return func() (*web.Response, error) { return c.replace(id) }
	}

	return nil
}

func (c *mediaCall) folderHandler(method, idText string) func() (*web.Response, error) {
	if idText == "" {
		switch method {
		case http.MethodGet:
			return c.folders
		case http.MethodPost:
			return c.createFolder
		}

		return nil
	}
	id, err := strconv.ParseInt(idText, 10, 64)
	if err != nil || !digits.MatchString(idText) {
		return nil
	}
	switch method {
	case http.MethodPatch:
		return func() (*web.Response, error) { return c.updateFolder(id) }
	case http.MethodDelete:
		return func() (*web.Response, error) { return c.deleteFolder(id) }
	}

	return nil
}

// fail answers a refused ingest with its message (422), a store failure of an
// upload with 500, a missing row with 404, anything else as a server error.
func (c *mediaCall) fail(err error) *web.Response {
	var refusal *ingestError
	var mediaRefusal *uploadspkg.Refusal
	var importFailure *mediapkg.ImportError
	switch {
	case errors.As(err, &refusal) && refusal.reason == reasonStoreFailed:
		return web.Fail(err)
	case errors.As(err, &refusal):
		message := c.ctx.Trans("media.errors." + refusal.reason)

		return web.JSON(map[string]any{"message": message, "errors": map[string]any{"file": []string{message}}}).
			WithStatus(http.StatusUnprocessableEntity)
	case errors.As(err, &mediaRefusal):
		message := c.ctx.Trans("media.errors." + mediaRefusal.Reason)

		return web.JSON(map[string]any{"message": message, "errors": map[string]any{"file": []string{message}}}).
			WithStatus(http.StatusUnprocessableEntity)
	case errors.As(err, &importFailure):
		message := c.ctx.Trans("media.errors." + importFailure.Reason)

		return web.JSON(map[string]any{"message": message, "errors": map[string]any{"file": []string{message}}}).
			WithStatus(http.StatusUnprocessableEntity)
	case errors.Is(err, librarypkg.ErrNotFound):
		return jsonStatus(http.StatusNotFound, "Media not found.")
	}

	return errorResponse(err)
}

const mediaIndexDefault, mediaIndexMax = 24, 200

func (c *mediaCall) index() (*web.Response, error) {
	q := c.r.URL.Query()
	perPage := queryInt(q.Get("perPage"), mediaIndexDefault)
	perPage = max(1, min(mediaIndexMax, perPage))
	page := max(1, queryInt(q.Get("page"), 1))
	column, desc := "created_at", strings.ToLower(q.Get("dir")) != "asc"
	if sort := q.Get("sort"); sort == "name" || sort == "size" || sort == "created_at" {
		column = sort
	}
	folder := q.Get("folder")
	files := inFolder(librarypkg.MediaQuery(), "folder_id", folder)
	if search := q.Get("search"); search != "" {
		files = data.Contains(files, "name", search)
	}
	total, err := files.Count(c.ctx)
	if err != nil {
		return nil, err
	}
	direction := db.Asc
	if desc {
		direction = db.Desc
	}
	rows, err := files.Select(librarypkg.MediaColumnNames()...).OrderByDirection(column, direction).OrderByDirection("id", direction).
		Offset((page - 1) * perPage).Limit(perPage).Get[librarypkg.Row](c.ctx)
	if err != nil {
		return nil, err
	}
	children, err := inFolder(librarypkg.FoldersQuery(), "parent_id", folder).Select("id", "name", "parent_id").OrderBy("name").Get[librarypkg.Folder](c.ctx)
	if err != nil {
		return nil, err
	}
	data := make([]any, len(rows))
	for i, row := range rows {
		data[i] = mediaItem(c.ctx, row)
	}

	return web.JSON(map[string]any{"data": data, "folders": librarypkg.FolderItems(children), "total": total, "page": page, "perPage": perPage}), nil
}

// inFolder narrows to the root ("" folder) or one folder; a non-numeric folder matches nothing.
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

func queryInt(raw string, fallback int) int {
	n, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}

	return n
}

func (c *mediaCall) show(id int64) (*web.Response, error) {
	row, err := librarypkg.FindMedia(c.ctx, id)
	if err != nil {
		return nil, err
	}

	return web.JSON(mediaItem(c.ctx, row)), nil
}

// validate runs Laravel-style rules over the JSON body (or the given data).
func (c *mediaCall) validate(data map[string]any, rules map[string][]string) (map[string]any, error) {
	exists := formspkg.DatabaseHostRules()["exists"]
	out, errs, err := formspkg.Validate(c.ctx, data, rules, formspkg.ValidateOptions{HostRules: map[string]formspkg.HostRule{"exists": exists}})
	if err != nil {
		return nil, err
	}
	if len(errs) > 0 {
		return nil, invalid(errs)
	}

	return out, nil
}

var folderIDRule = []string{"nullable", "integer", "exists:" + librarypkg.FoldersTableName + ",id"}

func (c *mediaCall) update(id int64) (*web.Response, error) {
	row, err := librarypkg.FindMedia(c.ctx, id)
	if err != nil {
		return nil, err
	}
	data, err := c.validate(c.p.readInput(c.r), map[string][]string{
		"name":        {"sometimes", "string", "max:255"},
		"alt":         {"sometimes", "nullable", "string", "max:500"},
		"description": {"sometimes", "nullable", "string", "max:2000"},
		"tags":        {"sometimes", "nullable", "array", "max:30"},
		"tags.*":      {"string", "max:50"},
		"folderId":    append([]string{"sometimes"}, folderIDRule...),
	})
	if err != nil {
		return nil, err
	}
	values := db.Values{}
	for key, column := range map[string]string{"name": "name", "alt": "alt", "description": "description"} {
		if v, ok := data[key]; ok {
			values[column] = v
		}
	}
	if tags, ok := data["tags"]; ok {
		values["tags"] = nil
		if tags != nil {
			if values["tags"], err = librarypkg.JSONText(tags); err != nil {
				return nil, err
			}
		}
	}
	if folder, ok := data["folderId"]; ok {
		values["folder_id"] = optionalID(folder)
	}
	if len(values) > 0 {
		values["updated_at"] = time.Now().UTC()
		if _, err := librarypkg.MediaQuery().WhereEq("id", row.ID).Update(c.ctx, values); err != nil {
			return nil, err
		}
	}

	return c.show(id)
}

// optionalID is a validated integer value (JSON number or digit string), nil for null.
func optionalID(v any) *int64 {
	var id int64
	switch n := v.(type) {
	case float64:
		id = int64(n)
	case json.Number:
		id, _ = n.Int64()
	case string:
		parsed, err := strconv.ParseInt(strings.TrimSpace(n), 10, 64)
		if err != nil {
			return nil
		}
		id = parsed
	case int:
		id = int64(n)
	case int64:
		id = n
	default:
		return nil
	}

	return &id
}

func (c *mediaCall) destroy(id int64) (*web.Response, error) {
	row, err := librarypkg.FindMedia(c.ctx, id)
	if err != nil {
		return nil, err
	}
	if err := deleteMedia(c.ctx, row); err != nil {
		return nil, err
	}

	return web.NoContent(), nil
}

func (c *mediaCall) downloadFile(id int64) (*web.Response, error) {
	row, err := librarypkg.FindMedia(c.ctx, id)
	if err != nil {
		return nil, err
	}
	d, err := disk(row.Disk)
	if err != nil {
		return nil, err
	}
	data, err := d.Get(c.ctx, row.Path)
	if err != nil {
		return jsonStatus(http.StatusNotFound, "File not found."), nil
	}

	return web.Attachment(row.Name, bytes.NewReader(data)).
		WithHeader("Content-Type", row.Mime).
		WithHeader("X-Content-Type-Options", "nosniff"), nil
}

// uploadForm is the multipart body of upload and replace.
type uploadForm struct {
	File     *web.Upload `json:"file"`
	FolderID string      `json:"folderId"`
}

// uploaded reads the "file" part and the form's folderId.
func (c *mediaCall) uploaded() (uploadspkg.Incoming, map[string]any, error) {
	required := invalid(formspkg.ValidationErrors{"file": {"The file field is required."}})
	form, err := c.r.Bind[uploadForm]()
	if err != nil || form.File == nil {
		return uploadspkg.Incoming{}, nil, required
	}
	if form.File.Size > c.p.Media.MaxBytes() {
		return uploadspkg.Incoming{}, nil, refused(reasonTooLarge)
	}
	file, err := form.File.Open()
	if err != nil {
		return uploadspkg.Incoming{}, nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, c.p.Media.MaxBytes()+1))
	if err != nil {
		return uploadspkg.Incoming{}, nil, err
	}
	fields := map[string]any{}
	if form.FolderID != "" && form.FolderID != "null" {
		fields["folderId"] = form.FolderID
	}

	return uploadspkg.Incoming{Data: data, Name: form.File.Name, Claimed: stdmime.TypeByExtension(path.Ext(form.File.Name))}, fields, nil
}

func (c *mediaCall) upload() (*web.Response, error) {
	file, fields, err := c.uploaded()
	if err != nil {
		return nil, err
	}
	data, err := c.validate(fields, map[string][]string{"folderId": folderIDRule})
	if err != nil {
		return nil, err
	}
	row, err := c.p.createMedia(c.ctx, file, optionalID(data["folderId"]), "", "", "")
	if err != nil {
		return nil, err
	}

	return web.JSON(mediaItem(c.ctx, row)).WithStatus(http.StatusCreated), nil
}

func (c *mediaCall) replace(id int64) (*web.Response, error) {
	row, err := librarypkg.FindMedia(c.ctx, id)
	if err != nil {
		return nil, err
	}
	file, _, err := c.uploaded()
	if err != nil {
		return nil, err
	}
	if row, err = c.p.replaceMedia(c.ctx, row, file); err != nil {
		return nil, err
	}

	return web.JSON(mediaItem(c.ctx, row)), nil
}

func (c *mediaCall) importURL() (*web.Response, error) {
	data, err := c.validate(c.p.readInput(c.r), map[string][]string{
		"url":      {"required", "string"},
		"name":     {"nullable", "string", "max:255"},
		"folderId": folderIDRule,
	})
	if err != nil {
		return nil, err
	}
	file, err := c.p.download(c.ctx, data["url"].(string))
	if err != nil {
		return nil, err
	}
	name, _ := data["name"].(string)
	row, err := c.p.createMedia(c.ctx, file, optionalID(data["folderId"]), name, "", "")
	var refusal *ingestError
	if errors.As(err, &refusal) && refusal.reason == reasonStoreFailed {
		// PHP's import reports a failed store as a failed download.
		return nil, &ingestError{reason: reasonDownloadFailed, cause: err}
	}
	if err != nil {
		return nil, err
	}

	return web.JSON(mediaItem(c.ctx, row)).WithStatus(http.StatusCreated), nil
}

func (c *mediaCall) folders() (*web.Response, error) {
	rows, err := librarypkg.FoldersQuery().Select("id", "name", "parent_id").OrderBy("name").OrderBy("id").Get[librarypkg.Folder](c.ctx)
	if err != nil {
		return nil, err
	}

	return web.JSON(librarypkg.FolderItems(rows)), nil
}

func (c *mediaCall) createFolder() (*web.Response, error) {
	data, err := c.validate(c.p.readInput(c.r), map[string][]string{
		"name":     {"required", "string", "max:255"},
		"parentId": folderIDRule,
	})
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	id, err := librarypkg.FoldersQuery().InsertGetID(c.ctx, db.Values{
		"name": data["name"], "parent_id": optionalID(data["parentId"]), "created_at": now, "updated_at": now,
	})
	if err == nil && id <= 0 {
		err = errors.New("panel: the folder insert returned no id")
	}
	if err != nil {
		return nil, err
	}
	folder, found, err := librarypkg.FindFolder(c.ctx, id)
	if err != nil || !found {
		return nil, errors.Join(err, errors.New("panel: the new folder is gone"))
	}

	return web.JSON(librarypkg.FolderItem(folder)).WithStatus(http.StatusCreated), nil
}

func (c *mediaCall) updateFolder(id int64) (*web.Response, error) {
	if _, found, err := librarypkg.FindFolder(c.ctx, id); err != nil || !found {
		return c.missingFolder(err)
	}
	data, err := c.validate(c.p.readInput(c.r), map[string][]string{
		"name":     {"sometimes", "string", "max:255"},
		"parentId": append([]string{"sometimes"}, folderIDRule...),
	})
	if err != nil {
		return nil, err
	}
	values := db.Values{}
	if name, ok := data["name"]; ok {
		values["name"] = name
	}
	if parent, ok := data["parentId"]; ok {
		parentID := optionalID(parent)
		cycle, err := ownAncestor(c.ctx, id, parentID)
		if err != nil {
			return nil, err
		}
		if cycle {
			return nil, invalid(formspkg.ValidationErrors{"parentId": {c.ctx.Trans("media.errors.folder_cycle")}})
		}
		values["parent_id"] = parentID
	}
	if len(values) > 0 {
		values["updated_at"] = time.Now().UTC()
		if _, err := librarypkg.FoldersQuery().WhereEq("id", id).Update(c.ctx, values); err != nil {
			return nil, err
		}
	}
	folder, _, err := librarypkg.FindFolder(c.ctx, id)
	if err != nil {
		return nil, err
	}

	return web.JSON(librarypkg.FolderItem(folder)), nil
}

func (c *mediaCall) missingFolder(err error) (*web.Response, error) {
	if err != nil {
		return nil, err
	}

	return jsonStatus(http.StatusNotFound, "Folder not found."), nil
}

// ownAncestor is whether parent is the folder itself or one of its descendants:
// moving there would cut the subtree off the root in a cycle.
func ownAncestor(ctx context.Context, id int64, parent *int64) (bool, error) {
	seen := map[int64]bool{}
	for parent != nil && !seen[*parent] {
		if *parent == id {
			return true, nil
		}
		seen[*parent] = true
		folder, found, err := librarypkg.FindFolder(ctx, *parent)
		if err != nil || !found {
			return false, err
		}
		parent = folder.ParentID
	}

	return false, nil
}

var errFolderNotEmpty = errors.New("panel: folder not empty")

// deleteFolder refuses a folder with files or subfolders (409); the check and the
// delete share a transaction, so nothing lands in it between them.
func (c *mediaCall) deleteFolder(id int64) (*web.Response, error) {
	if _, found, err := librarypkg.FindFolder(c.ctx, id); err != nil || !found {
		return c.missingFolder(err)
	}
	err := db.Transaction(c.ctx, func(ctx context.Context) error {
		files, err := librarypkg.MediaQuery().WhereEq("folder_id", id).Exists(ctx)
		if err != nil {
			return err
		}
		children, err := librarypkg.FoldersQuery().WhereEq("parent_id", id).Exists(ctx)
		if err != nil {
			return err
		}
		if files || children {
			return errFolderNotEmpty
		}
		_, err = librarypkg.FoldersQuery().WhereEq("id", id).Delete(ctx)

		return err
	})
	if errors.Is(err, errFolderNotEmpty) {
		return jsonStatus(http.StatusConflict, c.ctx.Trans("media.errors.folder_not_empty")), nil
	}
	if err != nil {
		return nil, err
	}

	return web.NoContent(), nil
}

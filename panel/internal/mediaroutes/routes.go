package mediaroutes

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	formspkg "go.feluqa.numerimondes.com/forms"
	mediapkg "go.feluqa.numerimondes.com/media"
	librarypkg "go.feluqa.numerimondes.com/media/library"
	uploadspkg "go.feluqa.numerimondes.com/media/uploads"
	"go.feluqa.numerimondes.com/panel/internal/httpkit"
	"go.laravel.com/db"
	"go.laravel.com/storage"
	"go.laravel.com/web"
)

// Context supplies validation data and translations for media responses.
type Context interface {
	formspkg.Context
	Trans(string, ...string) string
}

// Handler binds media routes to a panel's configuration and request services.
type Handler struct {
	Ingestor      mediapkg.Ingestor
	Authorize     func(*web.Request) (Context, *web.Response)
	ReadInput     func(*web.Request) map[string]any
	Disk          func(string) (*storage.Disk, error)
	Invalid       func(formspkg.ValidationErrors) error
	ErrorResponse func(error) *web.Response
}

type mediaCall struct {
	h   Handler
	r   *web.Request
	ctx Context
}

// Serve dispatches media API requests. Other paths return nil.
func (h Handler) Serve(r *web.Request, path string) *web.Response {
	parts := strings.Split(path, "/")
	if len(parts) < 2 || parts[0] != "api" || parts[1] != "media" || h.Ingestor.Config == nil {
		return nil
	}
	ctx, denied := h.Authorize(r)
	if denied != nil {
		return denied
	}
	c := &mediaCall{h: h, r: r, ctx: ctx}
	run := c.handler(parts[2:])
	if run == nil {
		return httpkit.JSONStatus(http.StatusNotFound, "Not Found")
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
	first, second := httpkit.Part(rest, 0), httpkit.Part(rest, 1)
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
	if err != nil || !httpkit.IsDigits(first) {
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
	if err != nil || !httpkit.IsDigits(idText) {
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
	var refusal *mediapkg.IngestError
	var mediaRefusal *uploadspkg.Refusal
	var importFailure *mediapkg.ImportError
	switch {
	case errors.As(err, &refusal) && refusal.Reason() == mediapkg.ReasonStoreFailed:
		return web.Fail(err)
	case errors.As(err, &refusal):
		message := c.ctx.Trans("media.errors." + refusal.Reason())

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
		return httpkit.JSONStatus(http.StatusNotFound, "Media not found.")
	}

	return c.h.ErrorResponse(err)
}

const mediaIndexDefault, mediaIndexMax = 24, 200

func (c *mediaCall) index() (*web.Response, error) {
	q := c.r.URL.Query()
	perPage := queryInt(q.Get("perPage"), mediaIndexDefault)
	perPage = max(1, min(mediaIndexMax, perPage))
	page := max(1, queryInt(q.Get("page"), 1))
	listing, err := librarypkg.List(c.ctx, q.Get("folder"), q.Get("search"), q.Get("sort"), strings.ToLower(q.Get("dir")) != "asc", page, perPage)
	if err != nil {
		return nil, err
	}
	data := make([]any, len(listing.Rows))
	for i, row := range listing.Rows {
		data[i] = mediapkg.ItemData(c.ctx, row)
	}

	return web.JSON(map[string]any{"data": data, "folders": librarypkg.FolderItems(listing.Folders), "total": listing.Total, "page": page, "perPage": perPage}), nil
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

	return web.JSON(mediapkg.ItemData(c.ctx, row)), nil
}

// validate runs Laravel-style rules over the JSON body (or the given data).
func (c *mediaCall) validate(data map[string]any, rules map[string][]string) (map[string]any, error) {
	exists := formspkg.DatabaseHostRules()["exists"]
	out, errs, err := formspkg.Validate(c.ctx, data, rules, formspkg.ValidateOptions{HostRules: map[string]formspkg.HostRule{"exists": exists}})
	if err != nil {
		return nil, err
	}
	if len(errs) > 0 {
		return nil, c.h.Invalid(errs)
	}

	return out, nil
}

var folderIDRule = []string{"nullable", "integer", "exists:" + librarypkg.FoldersTableName + ",id"}

func (c *mediaCall) update(id int64) (*web.Response, error) {
	row, err := librarypkg.FindMedia(c.ctx, id)
	if err != nil {
		return nil, err
	}
	data, err := c.validate(c.h.ReadInput(c.r), map[string][]string{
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
	if err := c.h.Ingestor.Delete(c.ctx, row); err != nil {
		return nil, err
	}

	return web.NoContent(), nil
}

func (c *mediaCall) downloadFile(id int64) (*web.Response, error) {
	row, err := librarypkg.FindMedia(c.ctx, id)
	if err != nil {
		return nil, err
	}
	d, err := c.h.Disk(row.Disk)
	if err != nil {
		return nil, err
	}
	data, err := d.Get(c.ctx, row.Path)
	if err != nil {
		return httpkit.JSONStatus(http.StatusNotFound, "File not found."), nil
	}

	return web.Attachment(row.Name, bytes.NewReader(data)).
		WithHeader("Content-Type", row.Mime).
		WithHeader("X-Content-Type-Options", "nosniff"), nil
}

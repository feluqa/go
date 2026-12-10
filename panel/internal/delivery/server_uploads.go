package delivery

import formsview "go.feluqa.numerimondes.com/panel/dsl/forms"
import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	formspkg "go.feluqa.numerimondes.com/forms"
	mcppkg "go.feluqa.numerimondes.com/mcp"
	uploadspkg "go.feluqa.numerimondes.com/media/uploads"
	"go.feluqa.numerimondes.com/panel/internal/httpkit"

	"go.feluqa.numerimondes.com/panel/request"
	filemime "go.feluqa.numerimondes.com/support/mime"
	"go.laravel.com/storage"
	"go.laravel.com/urls"
	"go.laravel.com/web"
	"io"
	stdmime "mime"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	issuedSession    = "feluqa-panel.issued-uploads"
	issuedRule       = "feluqa_issued_upload"
	maxIssued        = 20
	defaultMaxSize   = 5 * 1024 * 1024
	signedURLTimeout = 5 * time.Minute
)

func uploadEndpoints() []httpkit.Endpoint[*endpointCtx] {
	return []httpkit.Endpoint[*endpointCtx]{
		{Method: http.MethodPost, Pattern: []string{"uploads", ":field"}, Run: uploadFile},
		{Method: http.MethodGet, Pattern: []string{"uploads", ":field", "view"}, Run: viewUpload},
	}
}

// uploadConfig is the field's inline DSL config; the client cannot override it.
type uploadConfig struct {
	disk, directory, visibility string
	maxSize                     int64
	accept                      []string
	convertTo                   string
	quality                     int
}

func configOf(field *formsview.UploadField) uploadConfig {
	opts := field.CoreState().Opts
	cfg := uploadConfig{disk: "public", directory: "uploads", visibility: "public", maxSize: defaultMaxSize}
	if v, ok := opts["disk"].(string); ok && v != "" {
		cfg.disk = v
	}
	if v, ok := opts["directory"].(string); ok && v != "" {
		cfg.directory = strings.Trim(v, "/")
	}
	if opts["visibility"] == "private" {
		cfg.visibility = "private"
	}
	switch v := opts["maxSize"].(type) {
	case int64:
		cfg.maxSize = v
	case int:
		cfg.maxSize = int64(v)
	}
	switch v := opts["accept"].(type) {
	case string:
		for _, part := range strings.Split(v, ",") {
			if p := strings.TrimSpace(part); p != "" {
				cfg.accept = append(cfg.accept, p)
			}
		}
	case []string:
		cfg.accept = v
	}
	if image, ok := opts["image"].(map[string]any); ok {
		cfg.convertTo, _ = image["convertTo"].(string)
		cfg.quality = toInt(image["quality"])
	}

	return cfg
}

func disk(name string) (d *storage.Disk, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panel: upload disk %q: %v", name, r)
		}
	}()

	return storage.Use(name), nil
}

func (c *endpointCtx) uploadField() (*formsview.UploadField, uploadConfig, error) {
	field, ok := c.res.s.FindUpload(c.arg(0))
	if !ok {
		return nil, uploadConfig{}, request.NotFound(fmt.Sprintf("Upload field %q is not defined on this page.", c.arg(0)))
	}

	return field, configOf(field), nil
}

var uploadsTail = regexp.MustCompile(`/uploads/[^/]+(/view)?/?$`)

// uploadFile is POST uploads/{field}: size and type checks on the content, SVG
// sanitizing, optional conversion, one write; the path is remembered as issued
// to this session, and a private file answers with a signed URL.
func uploadFile(c *endpointCtx) (any, error) {
	field, cfg, err := c.uploadField()
	if err != nil {
		return nil, err
	}
	data, name, claimed, err := c.uploadedFile()
	if err != nil {
		return nil, err
	}
	var stored formsview.StoredFile
	if saver := field.SaveClosure(); saver != nil {
		header, herr := mcppkg.MultipartFileHeader(name, filemime.Sniff(data, claimed), data)
		if herr != nil {
			return nil, herr
		}
		stored, err = saver(c.ctx(), header, map[string]any{"disk": cfg.disk, "directory": cfg.directory, "visibility": cfg.visibility, "maxSize": cfg.maxSize, "accept": cfg.accept})
	} else {
		stored, err = c.storeUpload(bytes.NewReader(data), name, claimed, int64(len(data)), cfg)
	}
	if err != nil {
		return nil, err
	}
	c.rememberIssued(field.FieldName(), stored.Path)
	if cfg.visibility == "private" {
		if stored.URL, err = c.signedViewURL(field.FieldName(), stored.Path); err != nil {
			return nil, err
		}
	}

	return map[string]any{"data": stored}, nil
}

// uploadedFile is the request's "file" part: the router has already parsed the
// multipart body into uploads, so it is read through Bind, not FormFile. The
// claimed type comes from the extension; the content decides in sniffMime.
func (c *endpointCtx) uploadedFile() ([]byte, string, string, error) {
	required := request.Invalid(formspkg.ValidationErrors{"file": {"The file field is required."}})
	input, err := c.r.Bind[struct {
		File *web.Upload `json:"file"`
	}]()
	if err != nil || input.File == nil {
		return nil, "", "", required
	}
	file, err := input.File.Open()
	if err != nil {
		return nil, "", "", err
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, "", "", err
	}

	return data, input.File.Name, stdmime.TypeByExtension(path.Ext(input.File.Name)), nil
}

func (c *endpointCtx) storeUpload(file io.Reader, name, claimed string, size int64, cfg uploadConfig) (formsview.StoredFile, error) {
	ctx := c.ctx()
	if size > cfg.maxSize {
		return formsview.StoredFile{}, request.Unprocessable(ctx.Trans("media.errors.file_too_large"))
	}
	data, err := io.ReadAll(io.LimitReader(file, cfg.maxSize+1))
	if err != nil {
		return formsview.StoredFile{}, err
	}
	if int64(len(data)) > cfg.maxSize {
		return formsview.StoredFile{}, request.Unprocessable(ctx.Trans("media.errors.file_too_large"))
	}
	cleaned, mime, err := uploadspkg.ValidateUpload(uploadspkg.Incoming{Data: data, Name: name, Claimed: claimed}, uploadspkg.Limits{MaxSize: cfg.maxSize, Accept: cfg.accept}, c.panel.Services.Uploads())
	if err != nil {
		var refusal *uploadspkg.Refusal
		if errors.As(err, &refusal) {
			switch refusal.Reason {
			case uploadspkg.ReasonTooLarge:
				return formsview.StoredFile{}, request.Unprocessable(ctx.Trans("media.errors.file_too_large"))
			case uploadspkg.ReasonSVGInvalid:
				return formsview.StoredFile{}, request.Unprocessable(ctx.Trans("media.errors.svg_invalid"))
			case uploadspkg.ReasonMIMEForbidden:
				return formsview.StoredFile{}, request.Unprocessable(fmt.Sprintf("File type %s is not allowed.", filemime.Sniff(data, claimed)))
			}
		}
		return formsview.StoredFile{}, err
	}
	data = cleaned
	ext := uploadspkg.ExtensionFor(name, mime)
	if convert := c.panel.Services.Uploads().Images; convert != nil && cfg.convertTo != "" && strings.HasPrefix(mime, "image/") {
		out, outMime, outExt, err := convert(data, cfg.convertTo, cfg.quality)
		if err != nil {
			return formsview.StoredFile{}, err
		}
		if out != nil {
			data, mime, ext = out, outMime, outExt
		}
	}
	d, err := disk(cfg.disk)
	if err != nil {
		return formsview.StoredFile{}, err
	}
	stored := path.Join(cfg.directory, hashName()+"."+ext)
	if err := d.Put(ctx, stored, data); err != nil {
		return formsview.StoredFile{}, err
	}
	link, err := d.URL(ctx, stored)
	if err != nil && cfg.visibility != "private" {
		return formsview.StoredFile{}, err
	}

	return formsview.StoredFile{Path: stored, URL: link}, nil
}

func hashName() string {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	raw := make([]byte, 40)
	_, _ = rand.Read(raw)
	for i, b := range raw {
		raw[i] = alphabet[int(b)%len(alphabet)]
	}

	return string(raw)
}

// pagePath is the page URL path an upload route hangs under.
func (c *endpointCtx) pagePath() string { return uploadsTail.ReplaceAllString(c.r.URL.Path, "") }

func (c *endpointCtx) signedViewURL(field, stored string) (string, error) {
	return urls.TemporarySignedURL(c.r, c.pagePath()+"/uploads/"+field+"/view", signedURLTimeout, url.Values{"path": {stored}})
}

// viewUpload is GET uploads/{field}/view?path=…: a private file behind a signed URL,
// inside the field's own directory only.
func viewUpload(c *endpointCtx) (any, error) {
	_, cfg, err := c.uploadField()
	if err != nil {
		return nil, err
	}
	if cfg.visibility != "private" {
		return nil, request.NotFound("Public uploads have no view route.")
	}
	if !c.r.HasValidSignature() {
		return nil, &request.HTTPError{Status: http.StatusForbidden, Message: "Invalid signature."}
	}
	stored := c.r.URL.Query().Get("path")
	if strings.Contains(stored, "..") || cfg.directory == "" || !strings.HasPrefix(stored, cfg.directory+"/") {
		return nil, &request.HTTPError{Status: http.StatusForbidden, Message: "This action is unauthorized."}
	}
	d, err := disk(cfg.disk)
	if err != nil {
		return nil, err
	}
	data, err := d.Get(c.ctx(), stored)
	if err != nil {
		return nil, request.NotFound("File not found.")
	}

	return web.Attachment(path.Base(stored), bytes.NewReader(data)).
		WithHeader("Content-Type", filemime.Sniff(data, "")).
		WithHeader("Content-Disposition", "inline").
		WithHeader("X-Content-Type-Options", "nosniff"), nil
}

// rememberIssued keeps, per field, the last paths the endpoint issued to this session.
func (c *endpointCtx) rememberIssued(field, stored string) {
	if !c.r.HasSession() {
		if c.issuedHere == nil {
			c.issuedHere = map[string][]string{}
		}
		c.issuedHere[field] = append(c.issuedHere[field], stored)

		return
	}
	all := c.issued()
	all[field] = append(all[field], stored)
	if len(all[field]) > maxIssued {
		all[field] = all[field][len(all[field])-maxIssued:]
	}
	c.r.Session().Put(issuedSession, all)
}

func (c *endpointCtx) issued() map[string][]string {
	out := map[string][]string{}
	for k, v := range c.issuedHere {
		out[k] = slices.Clone(v)
	}
	if !c.r.HasSession() {
		return out
	}
	stored, _ := c.r.Session().Value[map[string][]string](issuedSession)
	for k, v := range stored {
		out[k] = append(out[k], v...)
	}

	return out
}

// bindUploads makes every upload value key also check that its path was issued to
// this session or is already stored on the records: anything else points at
// someone else's file, and rendering would mint a URL for it.
func (c *endpointCtx) bindUploads(rules map[string][]string, children []any, records []any, hostRules map[string]formspkg.HostRule) map[string][]string {
	found := false
	for key, field := range formsview.FieldsByKey(children, "") {
		up, ok := field.(*formsview.UploadField)
		if !ok {
			continue
		}
		found = true
		for _, valueKey := range c.valueKeys(field, key) {
			target := valueKey
			if up.IsMultiple() {
				target += ".*"
			}
			rules[target] = append(rules[target], issuedRule+":"+field.FieldName())
		}
	}
	if found {
		own := c.issued()
		hostRules[issuedRule] = formspkg.HostRule{
			Message: "The selected :attribute is invalid.",
			Check: func(_ formspkg.Context, value any, params []string, _ string) (bool, string, error) {
				s, ok := value.(string)
				if !ok || s == "" {
					return true, "", nil
				}
				field := first(params)

				return slices.Contains(storedUnder(records, field), s) || slices.Contains(own[field], s), "", nil
			},
		}
	}

	return rules
}

// storedUnder is every path stored under the field's name, at any depth.
func storedUnder(records []any, field string) []string {
	out := []string{}
	for _, value := range valuesUnder(records, field) {
		out = append(out, pathsIn(value)...)
	}

	return out
}

func pathsIn(value any) []string {
	if p, ok := pathOf(value); ok {
		return []string{p}
	}
	out := []string{}
	switch v := value.(type) {
	case map[string]any:
		for _, child := range v {
			out = append(out, pathsIn(child)...)
		}
	case []any:
		for _, child := range v {
			out = append(out, pathsIn(child)...)
		}
	}

	return out
}

// pathOf reads a bare stored path or a {path, url} envelope.
func pathOf(value any) (string, bool) {
	switch v := value.(type) {
	case string:
		return v, true
	case map[string]any:
		p, ok := v["path"].(string)

		return p, ok
	case formsview.StoredFile:
		return v.Path, true
	}

	return "", false
}

// withUploadURLs turns stored upload paths into {path, url} envelopes, per locale and per file.
func (p *Server) withUploadURLs(res *resolved, record map[string]any, fields []formsview.Field) map[string]any {
	out := map[string]any{}
	for k, v := range record {
		out[k] = v
	}
	c := &endpointCtx{panel: p, r: res.ctx.Request, res: res}
	for _, field := range fields {
		up, ok := field.(*formsview.UploadField)
		if !ok {
			continue
		}
		name := up.FieldName()
		envelope := func(stored string) any { return c.envelope(up, stored) }
		value := out[name]
		if up.CoreState().IsTranslatable() {
			if m, isMap := value.(map[string]any); isMap {
				if _, single := pathOf(m); !single {
					locales := map[string]any{}
					for locale, v := range m {
						locales[locale] = normalizeUpload(v, up.IsMultiple(), envelope)
					}
					out[name] = locales

					continue
				}
			}
		}
		out[name] = normalizeUpload(value, up.IsMultiple(), envelope)
	}

	return out
}

func (c *endpointCtx) envelope(field *formsview.UploadField, stored string) any {
	cfg := configOf(field)
	var link string
	var err error
	if cfg.visibility == "private" {
		link, err = c.signedViewURL(field.FieldName(), stored)
	} else if d, derr := disk(cfg.disk); derr == nil {
		link, err = d.URL(c.ctx(), stored)
	}
	if err != nil {
		link = ""
	}

	return map[string]any{"path": stored, "url": link}
}

func normalizeUpload(value any, multiple bool, envelope func(string) any) any {
	if p, ok := pathOf(value); ok {
		return envelope(p)
	}
	list, isList := value.([]any)
	if !multiple || !isList {
		return value
	}
	out := []any{}
	for _, item := range list {
		if p, ok := pathOf(item); ok {
			out = append(out, envelope(p))
		}
	}

	return out
}

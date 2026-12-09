package panel

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"io"
	stdmime "mime"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	formspkg "go.feluqa.numerimondes.com/forms"
	mcppkg "go.feluqa.numerimondes.com/mcp"
	filemime "go.feluqa.numerimondes.com/support/mime"
	svg "go.feluqa.numerimondes.com/support/svg"
	"go.laravel.com/storage"
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

const (
	issuedSession    = "feluqa-panel.issued-uploads"
	issuedRule       = "feluqa_issued_upload"
	maxIssued        = 20
	defaultMaxSize   = 5 * 1024 * 1024
	signedURLTimeout = 5 * time.Minute
)

func uploadEndpoints() []endpoint {
	return []endpoint{
		{method: http.MethodPost, pattern: []string{"uploads", ":field"}, run: uploadFile},
		{method: http.MethodGet, pattern: []string{"uploads", ":field", "view"}, run: viewUpload},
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

func configOf(field *UploadField) uploadConfig {
	opts := field.core().opts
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

func (c *endpointCtx) uploadField() (*UploadField, uploadConfig, error) {
	field, ok := c.res.s.findUpload(c.arg(0))
	if !ok {
		return nil, uploadConfig{}, notFound(fmt.Sprintf("Upload field %q is not defined on this page.", c.arg(0)))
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
	var stored StoredFile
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
	required := invalid(formspkg.ValidationErrors{"file": {"The file field is required."}})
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

func (c *endpointCtx) storeUpload(file io.Reader, name, claimed string, size int64, cfg uploadConfig) (StoredFile, error) {
	ctx := c.ctx()
	if size > cfg.maxSize {
		return StoredFile{}, unprocessable(ctx.Trans("media.errors.file_too_large"))
	}
	data, err := io.ReadAll(io.LimitReader(file, cfg.maxSize+1))
	if err != nil {
		return StoredFile{}, err
	}
	if int64(len(data)) > cfg.maxSize {
		return StoredFile{}, unprocessable(ctx.Trans("media.errors.file_too_large"))
	}
	mime := filemime.Sniff(data, claimed)
	if !filemime.Allows(mime, cfg.accept) {
		return StoredFile{}, unprocessable(fmt.Sprintf("File type %s is not allowed.", mime))
	}
	if mime != "image/svg+xml" && svg.IsSVGName(name) {
		return StoredFile{}, unprocessable(ctx.Trans("media.errors.svg_invalid"))
	}
	if mime == "image/svg+xml" {
		if data, err = c.panel.Uploads.SanitizeSVGBytes(data); err != nil || !bytes.Contains(data, []byte("<svg")) {
			return StoredFile{}, unprocessable(ctx.Trans("media.errors.svg_invalid"))
		}
	}
	ext := extensionFor(name, mime)
	if convert := c.panel.Uploads.Images; convert != nil && cfg.convertTo != "" && strings.HasPrefix(mime, "image/") {
		out, outMime, outExt, err := convert(data, cfg.convertTo, cfg.quality)
		if err != nil {
			return StoredFile{}, err
		}
		if out != nil {
			data, mime, ext = out, outMime, outExt
		}
	}
	d, err := disk(cfg.disk)
	if err != nil {
		return StoredFile{}, err
	}
	stored := path.Join(cfg.directory, hashName()+"."+ext)
	if err := d.Put(ctx, stored, data); err != nil {
		return StoredFile{}, err
	}
	link, err := d.URL(ctx, stored)
	if err != nil && cfg.visibility != "private" {
		return StoredFile{}, err
	}

	return StoredFile{Path: stored, URL: link}, nil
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
		return nil, notFound("Public uploads have no view route.")
	}
	if !c.r.HasValidSignature() {
		return nil, &HTTPError{Status: http.StatusForbidden, Message: "Invalid signature."}
	}
	stored := c.r.URL.Query().Get("path")
	if strings.Contains(stored, "..") || cfg.directory == "" || !strings.HasPrefix(stored, cfg.directory+"/") {
		return nil, &HTTPError{Status: http.StatusForbidden, Message: "This action is unauthorized."}
	}
	d, err := disk(cfg.disk)
	if err != nil {
		return nil, err
	}
	data, err := d.Get(c.ctx(), stored)
	if err != nil {
		return nil, notFound("File not found.")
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
	for key, field := range FieldsByKey(children, "") {
		up, ok := field.(*UploadField)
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
	case StoredFile:
		return v.Path, true
	}

	return "", false
}

// withUploadURLs turns stored upload paths into {path, url} envelopes, per locale and per file.
func (p *Panel) withUploadURLs(res *resolved, record map[string]any, fields []Field) map[string]any {
	out := map[string]any{}
	for k, v := range record {
		out[k] = v
	}
	c := &endpointCtx{panel: p, r: res.ctx.Request, res: res}
	for _, field := range fields {
		up, ok := field.(*UploadField)
		if !ok {
			continue
		}
		name := up.FieldName()
		envelope := func(stored string) any { return c.envelope(up, stored) }
		value := out[name]
		if up.core().IsTranslatable() {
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

func (c *endpointCtx) envelope(field *UploadField, stored string) any {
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

var extensions = map[string]string{
	"image/png": "png", "image/jpeg": "jpg", "image/gif": "gif", "image/webp": "webp", "image/avif": "avif",
	"image/svg+xml": "svg", "application/pdf": "pdf", "application/zip": "zip", "application/gzip": "gz",
	"video/webm": "webm", "video/mp4": "mp4", "audio/mpeg": "mp3", "audio/ogg": "ogg", "audio/wav": "wav",
}

// passthrough are custom field values retained for types the sniffer cannot name; none a browser runs.
var passthrough = strings.Fields("txt csv tsv json md rtf doc docx xls xlsx ppt pptx odt ods odp epub heic mov m4a")

func extensionFor(name, mime string) string {
	if ext, ok := extensions[mime]; ok {
		return ext
	}
	claimed := strings.ToLower(strings.TrimPrefix(path.Ext(name), "."))
	if slices.Contains(passthrough, claimed) {
		return claimed
	}

	return "bin"
}

package panel

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	querydata "go.feluqa.numerimondes.com/data"
	formspkg "go.feluqa.numerimondes.com/forms"
	mcppkg "go.feluqa.numerimondes.com/mcp"
	filemime "go.feluqa.numerimondes.com/support/mime"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"path"
	"strconv"
	"strings"
)

/* {url} uploads over MCP: an upload field takes {"url": "https://…"}, which the
host's FetchRemote downloads and the field stores as its upload endpoint would. */

// maxRemotePerCall caps the downloads one execute() may trigger, counted before the first starts.
const maxRemotePerCall = 20

// FetchRemote downloads a {url} an agent sent for an upload field. It owns the SSRF
// policy: refuse private and loopback addresses, follow redirects with the same check.
type FetchRemote func(ctx context.Context, url string) (*http.Response, error)

// excludesKind is whether a field of kind stays out of MCP: a file field, unless
// the host fetches URLs and it is an upload.
func excludesKind(kind string, files bool) bool {
	if kind != "upload" && kind != "media" {
		return false
	}

	return !(files && kind == "upload")
}

// isRemote is a {url: "https://…"} reference, with an optional name and nothing else.
func isRemote(value any) bool {
	ref, ok := value.(map[string]any)
	if !ok {
		return false
	}
	if _, ok := ref["url"].(string); !ok {
		return false
	}
	for key, part := range ref {
		if _, isString := part.(string); !isString || (key != "url" && key != "name") {
			return false
		}
	}

	return true
}

// sentAt is every input value at the rule key pattern, by concrete path.
func sentAt(pattern string, input map[string]any) [][2]any {
	out := [][2]any{}
	for _, at := range formspkg.ExpandKey(input, pattern) {
		if !strings.Contains(at, "*") && formspkg.DataHas(input, at) {
			out = append(out, [2]any{at, querydata.Get(input, at)})
		}
	}

	return out
}

type remoteTarget struct {
	field    *UploadField
	path     string
	multiple bool
}

// fetchInto replaces every {url} in the form's upload fields by the stored path,
// issued to this call so the upload rule passes.
func (c *endpointCtx) fetchInto(form *FormBuilder, input map[string]any) error {
	if !mcpFiles(c.r.Context()) {
		return nil
	}
	fields, _ := c.formShape(form)
	targets := []remoteTarget{}
	values := []any{}
	for _, key := range sortedKeys(fields) {
		up, ok := fields[key].(*UploadField)
		if !ok {
			continue
		}
		for _, at := range sentAt(key, input) {
			target := remoteTarget{field: up, path: at[0].(string), multiple: up.IsMultiple()}
			if err := assertPlaced(target, at[1]); err != nil {
				return err
			}
			targets = append(targets, target)
			values = append(values, at[1])
		}
	}
	count := 0
	for _, value := range values {
		count += references(value)
	}
	if count > maxRemotePerCall {
		return agentErr("At most %d files may be sent as {url} in one call; this one has %d.", maxRemotePerCall, count)
	}
	for i, target := range targets {
		resolved, err := c.resolveRemote(target, values[i])
		if err != nil {
			return err
		}
		querydata.Set(input, target.path, resolved)
	}

	return nil
}

func assertPlaced(at remoteTarget, value any) error {
	if at.multiple && isRemote(value) {
		return agentErr("%s: a multiple field takes a list; send [{url}].", at.path)
	}
	if !placed(value, at.multiple, at.field.core().IsTranslatable()) {
		return agentErr("%s: send {url} as the value, in a list when the field is multiple, or per locale when it is translatable.", at.path)
	}

	return nil
}

// placed is whether value has the field's shape: a value, a list (multiple) or
// one per locale (translatable); {url} only as a value.
func placed(value any, multiple, translatable bool) bool {
	if isRemote(value) {
		return !(multiple || translatable)
	}
	switch v := value.(type) {
	case []any:
		if len(v) == 0 {
			return translatable || multiple
		}
		if !multiple {
			return false
		}
		for _, entry := range v {
			if !isRemote(entry) && !notContainer(entry) {
				return false
			}
		}

		return true
	case map[string]any:
		if len(v) == 0 {
			return translatable
		}
		if !translatable {
			return false
		}
		for _, entry := range v {
			if !placed(entry, multiple, false) {
				return false
			}
		}

		return true
	}

	return true
}

func notContainer(value any) bool {
	switch value.(type) {
	case []any, map[string]any:
		return false
	}

	return true
}

func references(value any) int {
	if isRemote(value) {
		return 1
	}
	count := 0
	switch v := value.(type) {
	case []any:
		for _, entry := range v {
			count += references(entry)
		}
	case map[string]any:
		for _, entry := range v {
			count += references(entry)
		}
	}

	return count
}

func (c *endpointCtx) resolveRemote(at remoteTarget, value any) (any, error) {
	if isRemote(value) {
		return c.uploadRemote(at, value.(map[string]any))
	}
	switch v := value.(type) {
	case []any:
		out := make([]any, len(v))
		for i, entry := range v {
			resolved, err := c.resolveRemote(at, entry)
			if err != nil {
				return nil, err
			}
			out[i] = resolved
		}

		return out, nil
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, entry := range v {
			resolved, err := c.resolveRemote(at, entry)
			if err != nil {
				return nil, err
			}
			out[key] = resolved
		}

		return out, nil
	}

	return value, nil
}

func (c *endpointCtx) uploadRemote(at remoteTarget, ref map[string]any) (string, error) {
	cfg := configOf(at.field)
	data, mime, name, err := c.fetchRemote(at, ref, cfg)
	if err != nil {
		return "", err
	}
	var stored StoredFile
	if saver := at.field.SaveClosure(); saver != nil {
		header, herr := memoryFileHeader(name, mime, data)
		if herr != nil {
			return "", herr
		}
		stored, err = saver(c.ctx(), header, map[string]any{"disk": cfg.disk, "directory": cfg.directory, "visibility": cfg.visibility, "maxSize": cfg.maxSize, "accept": cfg.accept})
	} else {
		stored, err = c.storeUpload(bytes.NewReader(data), name, mime, int64(len(data)), cfg)
	}
	var httpErr *HTTPError
	if asHTTP(err, &httpErr) {
		return "", agentErr("%s: %s", at.path, httpErr.Message)
	}
	if err != nil {
		return "", err
	}
	c.rememberIssued(at.field.FieldName(), stored.Path)

	return stored.Path, nil
}

// fetchRemote is the download over the host's FetchRemote: http(s) only, a 2xx
// answer, within the size cap, of a type the field accepts.
func (c *endpointCtx) fetchRemote(at remoteTarget, ref map[string]any, cfg uploadConfig) ([]byte, string, string, error) {
	refuse := func(key string) error {
		return agentErr("%s: %s", at.path, c.ctx().Trans("media.errors."+key))
	}
	link, err := url.Parse(ref["url"].(string))
	if err != nil || (link.Scheme != "http" && link.Scheme != "https") || link.Host == "" {
		return nil, "", "", refuse("blocked_url")
	}
	res, err := mcppkg.SettingsOf(c.r.Context()).FetchRemote(c.r.Context(), link.String())
	if err != nil {
		reportAgentFailure(c.r.Context(), err)

		return nil, "", "", refuse("download_failed")
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return nil, "", "", refuse("download_failed")
	}
	if length, _ := strconv.ParseInt(res.Header.Get("Content-Length"), 10, 64); length > cfg.maxSize {
		return nil, "", "", refuse("file_too_large")
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, cfg.maxSize+1))
	switch {
	case err != nil, len(data) == 0:
		return nil, "", "", refuse("download_failed")
	case int64(len(data)) > cfg.maxSize:
		return nil, "", "", refuse("file_too_large")
	}
	claimed, _, _ := strings.Cut(res.Header.Get("Content-Type"), ";")
	mime := filemime.Sniff(data, strings.TrimSpace(claimed))
	if !filemime.Allows(mime, cfg.accept) {
		return nil, "", "", refuse("mime_not_allowed")
	}
	name, _ := ref["name"].(string)
	if name == "" {
		name = downloadName(link)
	}

	return data, mime, name, nil
}

// downloadName is the URL's last path segment, as a browser names a download.
func downloadName(link *url.URL) string {
	if name := path.Base(link.Path); name != "" && name != "/" && name != "." {
		return name
	}

	return "download"
}

// memoryFileHeader is an in-memory multipart file, for SaveUsing closures.
func memoryFileHeader(name, mime string, data []byte) (*multipart.FileHeader, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	head := textproto.MIMEHeader{}
	head.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename=%q`, name))
	head.Set("Content-Type", mime)
	part, err := writer.CreatePart(head)
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(data); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	form, err := multipart.NewReader(&body, writer.Boundary()).ReadForm(int64(len(data)) + 1<<20)
	if err != nil {
		return nil, err
	}
	files := form.File["file"]
	if len(files) == 0 {
		return nil, errors.New("panel: in-memory upload lost its file")
	}

	return files[0], nil
}

package delivery

import support "go.feluqa.numerimondes.com/support"
import formsview "go.feluqa.numerimondes.com/panel/dsl/forms"
import (
	"bytes"
	"errors"
	querydata "go.feluqa.numerimondes.com/data"
	mcppkg "go.feluqa.numerimondes.com/mcp"
	"go.feluqa.numerimondes.com/panel/internal/mcpsurface"

	"go.feluqa.numerimondes.com/panel/request"
)

type remoteTarget struct {
	field    *formsview.UploadField
	path     string
	multiple bool
}

// fetchInto replaces every {url} in the form's upload fields by the stored path,
// issued to this call so the upload rule passes.
func (c *endpointCtx) fetchInto(form *formsview.FormBuilder, input map[string]any) error {
	if !mcpsurface.AllowsFiles(c.r.Context()) {
		return nil
	}
	fields, _ := c.formShape(form)
	targets := []remoteTarget{}
	values := []any{}
	for _, key := range support.SortedKeys(fields) {
		up, ok := fields[key].(*formsview.UploadField)
		if !ok {
			continue
		}
		for _, at := range mcppkg.ValuesAt(key, input) {
			target := remoteTarget{field: up, path: at.Path, multiple: up.IsMultiple()}
			if err := assertPlaced(target, at.Value); err != nil {
				return err
			}
			targets = append(targets, target)
			values = append(values, at.Value)
		}
	}
	count := 0
	for _, value := range values {
		count += mcppkg.RemoteReferenceCount(value)
	}
	if count > mcppkg.MaxRemotePerCall {
		return mcppkg.AgentErrorf("At most %d files may be sent as {url} in one call; this one has %d.", mcppkg.MaxRemotePerCall, count)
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
	if at.multiple && mcppkg.IsRemoteReference(value) {
		return mcppkg.AgentErrorf("%s: a multiple field takes a list; send [{url}].", at.path)
	}
	if !mcppkg.PlacedRemoteValue(value, at.multiple, at.field.CoreState().IsTranslatable()) {
		return mcppkg.AgentErrorf("%s: send {url} as the value, in a list when the field is multiple, or per locale when it is translatable.", at.path)
	}

	return nil
}

// placed is whether value has the field's shape: a value, a list (multiple) or
// one per locale (translatable); {url} only as a value.
func (c *endpointCtx) resolveRemote(at remoteTarget, value any) (any, error) {
	if mcppkg.IsRemoteReference(value) {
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
	var stored formsview.StoredFile
	if saver := at.field.SaveClosure(); saver != nil {
		header, herr := mcppkg.MultipartFileHeader(name, mime, data)
		if herr != nil {
			return "", herr
		}
		stored, err = saver(c.ctx(), header, map[string]any{"disk": cfg.disk, "directory": cfg.directory, "visibility": cfg.visibility, "maxSize": cfg.maxSize, "accept": cfg.accept})
	} else {
		stored, err = c.storeUpload(bytes.NewReader(data), name, mime, int64(len(data)), cfg)
	}
	var httpErr *request.HTTPError
	if asHTTP(err, &httpErr) {
		return "", mcppkg.AgentErrorf("%s: %s", at.path, httpErr.Message)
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
		return mcppkg.AgentErrorf("%s: %s", at.path, c.ctx().Trans("media.errors."+key))
	}
	name, _ := ref["name"].(string)
	file, err := mcppkg.FetchRemoteFile(c.r.Context(), ref["url"].(string), mcppkg.SettingsOf(c.r.Context()).FetchRemote, cfg.maxSize, cfg.accept, name)
	if err != nil {
		var downloadErr *mcppkg.RemoteFileError
		if errors.As(err, &downloadErr) {
			if downloadErr.Cause != nil {
				mcpsurface.ReportFailure(c.r.Context(), downloadErr.Cause)
			}
			return nil, "", "", refuse(downloadErr.Reason)
		}
		return nil, "", "", err
	}
	return file.Data, file.MIME, file.Name, nil
}

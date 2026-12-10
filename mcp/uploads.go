package mcp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"path"
	"strconv"
	"strings"

	"go.feluqa.numerimondes.com/data"
	"go.feluqa.numerimondes.com/forms"
	filemime "go.feluqa.numerimondes.com/support/mime"
)

// MaxRemotePerCall caps remote file references accepted by one tool call.
const MaxRemotePerCall = 20

// ValueAt is one concrete form input path selected by ValuesAt.
type ValueAt struct {
	Path  string
	Value any
}

// ValuesAt returns the values at a form rule path, expanded over repeater and
// translatable wildcards.
func ValuesAt(pattern string, input map[string]any) []ValueAt {
	values := []ValueAt{}
	for _, path := range forms.ExpandKey(input, pattern) {
		if !strings.Contains(path, "*") && forms.DataHas(input, path) {
			values = append(values, ValueAt{Path: path, Value: data.Get(input, path)})
		}
	}
	return values
}

// IsRemoteReference recognizes a {url, name?} input object and nothing else.
func IsRemoteReference(value any) bool {
	reference, ok := value.(map[string]any)
	if !ok {
		return false
	}
	if _, ok := reference["url"].(string); !ok {
		return false
	}
	for key, part := range reference {
		if _, ok := part.(string); !ok || (key != "url" && key != "name") {
			return false
		}
	}
	return true
}

// PlacedRemoteValue checks the supported upload input shape for a field.
func PlacedRemoteValue(value any, multiple, translatable bool) bool {
	if IsRemoteReference(value) {
		return !(multiple || translatable)
	}
	switch entries := value.(type) {
	case []any:
		if len(entries) == 0 {
			return translatable || multiple
		}
		if !multiple {
			return false
		}
		for _, entry := range entries {
			if !IsRemoteReference(entry) && !notContainer(entry) {
				return false
			}
		}
		return true
	case map[string]any:
		if len(entries) == 0 {
			return translatable
		}
		if !translatable {
			return false
		}
		for _, entry := range entries {
			if !PlacedRemoteValue(entry, multiple, false) {
				return false
			}
		}
		return true
	default:
		return true
	}
}

func notContainer(value any) bool {
	switch value.(type) {
	case []any, map[string]any:
		return false
	default:
		return true
	}
}

// RemoteReferenceCount counts {url} references in nested values.
func RemoteReferenceCount(value any) int {
	if IsRemoteReference(value) {
		return 1
	}
	count := 0
	switch entries := value.(type) {
	case []any:
		for _, entry := range entries {
			count += RemoteReferenceCount(entry)
		}
	case map[string]any:
		for _, entry := range entries {
			count += RemoteReferenceCount(entry)
		}
	}
	return count
}

// RemoteFile is a validated response ready for an upload field's storage path.
type RemoteFile struct {
	Data []byte
	MIME string
	Name string
}

// RemoteFileError reports a stable translation key and the underlying failure.
type RemoteFileError struct {
	Reason string
	Cause  error
}

// Error describes a rejected or failed remote file fetch.
func (e *RemoteFileError) Error() string {
	if e.Cause != nil {
		return e.Cause.Error()
	}
	return e.Reason
}

// Unwrap returns the fetch error that caused this failure, when available.
func (e *RemoteFileError) Unwrap() error { return e.Cause }

// FetchRemoteFile downloads and validates a remote URL before it is handed to
// an upload field. The supplied fetcher owns the network destination policy.
func FetchRemoteFile(ctx context.Context, rawURL string, fetch FetchRemote, maxSize int64, accept []string, name string) (RemoteFile, error) {
	link, err := url.Parse(rawURL)
	if err != nil || (link.Scheme != "http" && link.Scheme != "https") || link.Host == "" {
		return RemoteFile{}, &RemoteFileError{Reason: "blocked_url"}
	}
	if fetch == nil {
		return RemoteFile{}, &RemoteFileError{Reason: "download_failed"}
	}
	response, err := fetch(ctx, link.String())
	if err != nil {
		return RemoteFile{}, &RemoteFileError{Reason: "download_failed", Cause: err}
	}
	if response == nil || response.Body == nil {
		return RemoteFile{}, &RemoteFileError{Reason: "download_failed"}
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode > 299 {
		return RemoteFile{}, &RemoteFileError{Reason: "download_failed"}
	}
	if length, _ := strconv.ParseInt(response.Header.Get("Content-Length"), 10, 64); length > maxSize {
		return RemoteFile{}, &RemoteFileError{Reason: "file_too_large"}
	}
	content, err := io.ReadAll(io.LimitReader(response.Body, maxSize+1))
	if err != nil || len(content) == 0 {
		return RemoteFile{}, &RemoteFileError{Reason: "download_failed", Cause: err}
	}
	if int64(len(content)) > maxSize {
		return RemoteFile{}, &RemoteFileError{Reason: "file_too_large"}
	}
	claimed, _, _ := strings.Cut(response.Header.Get("Content-Type"), ";")
	mime := filemime.Sniff(content, strings.TrimSpace(claimed))
	if !filemime.Allows(mime, accept) {
		return RemoteFile{}, &RemoteFileError{Reason: "mime_not_allowed"}
	}
	if name == "" {
		name = DownloadName(link)
	}
	return RemoteFile{Data: content, MIME: mime, Name: name}, nil
}

// DownloadName derives a filename from the last URL path segment.
func DownloadName(link *url.URL) string {
	if name := path.Base(link.Path); name != "" && name != "/" && name != "." {
		return name
	}
	return "download"
}

// MultipartFileHeader creates an in-memory multipart file for upload callbacks.
func MultipartFileHeader(name, mime string, content []byte) (*multipart.FileHeader, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename=%q`, name))
	header.Set("Content-Type", mime)
	part, err := writer.CreatePart(header)
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(content); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	form, err := multipart.NewReader(&body, writer.Boundary()).ReadForm(int64(len(content)) + 1<<20)
	if err != nil {
		return nil, err
	}
	files := form.File["file"]
	if len(files) == 0 {
		return nil, errors.New("mcp: in-memory upload lost its file")
	}
	return files[0], nil
}

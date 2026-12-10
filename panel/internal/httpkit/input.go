package httpkit

import (
	"encoding/json"
	"io"
	"strings"

	"go.laravel.com/web"
)

// ReadInput reads the JSON body. Only a JSON body
// is read, since a cross-site form cannot post application/json.
func ReadInput(r *web.Request) map[string]any {
	if !strings.Contains(r.Header.Get("Content-Type"), "json") || r.Body == nil {
		return map[string]any{}
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 16<<20))
	if err != nil {
		return map[string]any{}
	}
	var body map[string]any
	if json.Unmarshal(raw, &body) != nil || body == nil {
		return map[string]any{}
	}

	return body
}

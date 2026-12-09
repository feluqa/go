package mcp

import (
	"net/url"
	"regexp"
	"strings"

	supportformat "go.feluqa.numerimondes.com/support/format"
)

var pathParameter = regexp.MustCompile(`\{([^}/]+)\}`)

// PageParams lists route parameter names from a page path.
func PageParams(path string) []string {
	params := []string{}
	for _, match := range pathParameter.FindAllStringSubmatch(path, -1) {
		params = append(params, match[1])
	}
	return params
}

// RouteParams selects required route values from an agent argument map.
func RouteParams(path string, args map[string]any) (map[string]string, error) {
	names := PageParams(path)
	values := make(map[string]string, len(names))
	for _, name := range names {
		value, ok := supportformat.ScalarString(args[name])
		if _, isBool := args[name].(bool); !ok || isBool || value == "" {
			return nil, AgentErrorf("Page %q needs params: %s.", path, strings.Join(names, ", "))
		}
		values[name] = value
	}
	return values, nil
}

// FillPath escapes route values into a parameterized page path.
func FillPath(path string, params map[string]string) string {
	return pathParameter.ReplaceAllStringFunc(path, func(match string) string {
		return url.PathEscape(params[strings.Trim(match, "{}")])
	})
}

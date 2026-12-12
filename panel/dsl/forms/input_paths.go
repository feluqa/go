package forms

import (
	"fmt"
	"sort"
	"strings"
)

// CheckInputPaths rejects ambiguous input paths within each form or row scope.
func CheckInputPaths(nodes []any) error {
	fields := SubmittedFields(nodes)
	paths := make(map[string]bool, len(fields))
	keys := make([]string, 0, len(fields))
	for _, field := range fields {
		path := field.FieldName()
		if path == "" || paths[path] {
			return fmt.Errorf("panel: duplicate or empty form field %q", path)
		}
		paths[path] = true
		keys = append(keys, path)
		if err := CheckInputPaths(field.CoreState().ChildFields()); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	sort.Strings(keys)
	for _, path := range keys {
		for i := strings.IndexByte(path, '.'); i >= 0; {
			if paths[path[:i]] {
				return fmt.Errorf("panel: form field %q overlaps %q", path, path[:i])
			}
			next := strings.IndexByte(path[i+1:], '.')
			if next < 0 {
				break
			}
			i += next + 1
		}
	}
	return nil
}

package mcp

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"go.feluqa.numerimondes.com/support/format"
)

// CheckPerPage validates an MCP page size against the table's advertised options.
func CheckPerPage(perPage any, size int, options []int) error {
	if perPage == nil {
		return nil
	}
	if value, ok := perPage.(string); ok && value == "" {
		return nil
	}
	if value, ok := perPage.(map[string]any); ok && len(value) == 0 {
		return nil
	}
	allowed := append([]int{size}, options...)
	sort.Ints(allowed)
	allowed = slices.Compact(allowed)
	if n, ok := perPage.(float64); ok && slices.Contains(allowed, int(n)) && n == float64(int(n)) {
		return nil
	}
	list := make([]string, len(allowed))
	for i, value := range allowed {
		list[i] = fmt.Sprint(value)
	}
	return AgentErrorf("perPage %s is not one of %s.", format.ToString(perPage), strings.Join(list, ", "))
}

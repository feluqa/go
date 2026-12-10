package page

import (
	"go.feluqa.numerimondes.com/panel/internal/httpkit"
	"strings"
)

// routeName is the page's name within its panel: Page.Name, else its path's
// literal segments joined by dots, ".show" when it ends in a {param}, and
// "home" for the panel's root page.
func (page *Page) ResolvedRouteName() string {
	if page.Name != "" {
		return page.Name
	}
	parts := []string{}
	last := ""
	for _, segment := range httpkit.SplitPath(page.Path) {
		last = segment
		if !httpkit.IsPathParameter(segment) {
			parts = append(parts, segment)
		}
	}
	switch {
	case len(parts) == 0 && last == "":
		return "home"
	case httpkit.IsPathParameter(last):
		parts = append(parts, "show")
	}

	return strings.Join(parts, ".")
}

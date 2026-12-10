package page

import (
	"go.feluqa.numerimondes.com/panel/request"
	"go.feluqa.numerimondes.com/support"
)

// NavEntry is a page's sidebar entry.
type NavEntry struct {
	Label   string
	LabelFn func(ctx *request.Ctx) string
	// Group is the key of a sidebar group; declare its label and icon in Panel.NavigationGroups.
	Group string
	// Section is a section key within the group.
	Section string
	// Parent is the path of the page this one nests under.
	Parent string
	Icon   string
	Order  int
	Badge  string
	// BadgeFn resolves the badge per request (a count query); it wins over Badge.
	BadgeFn    func(ctx *request.Ctx) (string, error)
	BadgeColor support.Color
}

// Crumb is one breadcrumb; the current page has no URL.
type Crumb struct {
	Label string `json:"label"`
	URL   string `json:"url,omitempty"`
}

// NavGroup is the meta of a sidebar group that pages name in NavEntry.Group.
type NavGroup struct {
	Key         string
	Label       string
	LabelFn     func(ctx *request.Ctx) string
	Description string
	Icon        string
	Collapsible bool
	Collapsed   bool
	// Sections are the group's named sections in order: key, label pairs.
	Sections [][2]string
}

// NavLink is a sidebar or profile-menu link with no page.
type NavLink struct {
	Label   string
	LabelFn func(ctx *request.Ctx) string
	URL     string
	// Authorize hides the link when it returns false.
	Authorize func(ctx *PageCtx) bool
	Icon      string
	NewTab    bool
	Group     string
	Section   string
	Sort      int
}

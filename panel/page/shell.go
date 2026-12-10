package page

import (
	"go.feluqa.numerimondes.com/panel/dsl/wire"

	"go.feluqa.numerimondes.com/support"
)

// Appearance is what CSS alone can't say about the shell.
type Appearance struct {
	DisableDarkMode bool
	// DefaultThemeMode is the theme before the visitor picks one; ThemeSystem by default.
	DefaultThemeMode support.ThemeMode
	// MaxContentWidth centers the page content: SizeSm … Size7xl, SizeFull, SizeProse.
	MaxContentWidth support.Size
	Density         support.Density
	// StylePreset is the shadcn style; StyleVega by default.
	StylePreset support.StylePreset
}

// PaletteCommand is a ⌘K palette entry: a URL, or a client handler.
type PaletteCommand struct {
	Label    string
	URL      string
	Handler  string
	Icon     string
	Group    string
	NewTab   bool
	Keywords []string
}

// Palette configures the ⌘K command palette.
type Palette struct {
	Disabled    bool
	Placeholder string
	Hotkey      string
	ExcludeNav  bool
	Commands    []PaletteCommand
}

// EnvironmentBadge is the header's environment indicator.
type EnvironmentBadge struct {
	Label string        `json:"label"`
	Color support.Color `json:"color"`
}

// Chrome is the shell in the DSL; nil areas keep the stock shell.
type Chrome struct {
	Header       func(s *PageBuilder) wire.Node
	Sidebar      func(s *PageBuilder) wire.Node
	Footer       func(s *PageBuilder) wire.Node
	HeaderItems  func(s *PageBuilder, defaults []wire.Node) []wire.Node
	SidebarItems func(s *PageBuilder, defaults []wire.Node) []wire.Node
}

// ViewEdit changes a page's tree for one request; see Page.EditView.
type ViewEdit func(s *PageBuilder, ctx *PageCtx, v *View) error

// AuthPageLayout configures the visual slots around authentication pages.
type AuthPageLayout struct {
	Layout      string
	Image       string
	ImageAlt    string
	Title       string
	Description string
}

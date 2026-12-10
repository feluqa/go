package page

import (
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/schemas"
)

// NavMenu is the sidebar navigation from the panel pages.
func (s *PageBuilder) NavMenu() *wire.RawNode { return wire.NewNamedNode("navMenu", nil, "", nil) }

// UserMenu is the profile dropdown.
func (s *PageBuilder) UserMenu() *wire.RawNode { return wire.NewNamedNode("userMenu", nil, "", nil) }

// UserMenuWithoutLocales is the profile dropdown without its language section.
func (s *PageBuilder) UserMenuWithoutLocales() *wire.RawNode {
	return wire.NewNamedNode("userMenu", map[string]any{"locales": false}, "", nil)
}

// Logo is the panel brand.
func (s *PageBuilder) Logo() *wire.RawNode { return wire.NewNamedNode("logo", nil, "", nil) }

// LocaleSwitcher switches the UI locale: "buttons" (default) or "dropdown".
func (s *PageBuilder) LocaleSwitcher(variant ...string) *wire.RawNode {
	options := map[string]any{}
	if len(variant) > 0 {
		options["variant"] = schemas.OneOf(variant[0], []string{"buttons", "dropdown"}, "locale switcher variant")
	}

	return wire.NewNamedNode("localeSwitcher", options, "", nil)
}

// Spacer pushes the following siblings to the far edge.
func (s *PageBuilder) Spacer() *wire.RawNode { return wire.NewNamedNode("spacer", nil, "", nil) }

// UnsavedIndicator marks the enclosing form's unsaved changes.
func (s *PageBuilder) UnsavedIndicator(label ...string) *wire.RawNode {
	options := map[string]any{}
	if len(label) > 0 {
		options["label"] = label[0]
	}

	return wire.NewNamedNode("unsavedIndicator", options, "", nil)
}

// Notifications is the header notifications bell.
func (s *PageBuilder) Notifications() *wire.RawNode {
	return wire.NewNamedNode("notifications", nil, "", nil)
}

// ThemeToggle cycles light, dark and system.
func (s *PageBuilder) ThemeToggle() *wire.RawNode {
	return wire.NewNamedNode("themeToggle", nil, "", nil)
}

// DisplayDivider is a horizontal rule.
func (s *PageBuilder) DisplayDivider() *wire.RawNode {
	return wire.NewNamedNode("displayDivider", nil, "", nil)
}

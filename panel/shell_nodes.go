package panel

import "go.feluqa.numerimondes.com/schemas"

// NavMenu is the sidebar navigation from the panel pages.
func (s *PageBuilder) NavMenu() *RawNode { return newNode("navMenu", nil, "", nil) }

// UserMenu is the profile dropdown.
func (s *PageBuilder) UserMenu() *RawNode { return newNode("userMenu", nil, "", nil) }

// UserMenuWithoutLocales is the profile dropdown without its language section.
func (s *PageBuilder) UserMenuWithoutLocales() *RawNode {
	return newNode("userMenu", map[string]any{"locales": false}, "", nil)
}

// Logo is the panel brand.
func (s *PageBuilder) Logo() *RawNode { return newNode("logo", nil, "", nil) }

// LocaleSwitcher switches the UI locale: "buttons" (default) or "dropdown".
func (s *PageBuilder) LocaleSwitcher(variant ...string) *RawNode {
	options := map[string]any{}
	if len(variant) > 0 {
		options["variant"] = schemas.OneOf(variant[0], []string{"buttons", "dropdown"}, "locale switcher variant")
	}

	return newNode("localeSwitcher", options, "", nil)
}

// Spacer pushes the following siblings to the far edge.
func (s *PageBuilder) Spacer() *RawNode { return newNode("spacer", nil, "", nil) }

// UnsavedIndicator marks the enclosing form's unsaved changes.
func (s *PageBuilder) UnsavedIndicator(label ...string) *RawNode {
	options := map[string]any{}
	if len(label) > 0 {
		options["label"] = label[0]
	}

	return newNode("unsavedIndicator", options, "", nil)
}

// Notifications is the header notifications bell.
func (s *PageBuilder) Notifications() *RawNode { return newNode("notifications", nil, "", nil) }

// ThemeToggle cycles light, dark and system.
func (s *PageBuilder) ThemeToggle() *RawNode { return newNode("themeToggle", nil, "", nil) }

// DisplayDivider is a horizontal rule.
func (s *PageBuilder) DisplayDivider() *RawNode { return newNode("displayDivider", nil, "", nil) }

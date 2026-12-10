package panel

// ActionGroup is a button group (default) or dropdown of actions.
func (s *PageBuilder) ActionGroup(label string, actions ...*ActionBuilder) *RawNode {
	return newNode("actionGroup", map[string]any{"label": label, "children": actions}, "", nil)
}

// Dropdown is an action group always rendered as a menu.
func (s *PageBuilder) Dropdown(label string, actions ...*ActionBuilder) *RawNode {
	return newNode("actionGroup", map[string]any{"label": label, "children": actions, "as": "dropdown"}, "", nil)
}

// ActionsRow is a row of standalone action buttons.
func (s *PageBuilder) ActionsRow(actions ...*ActionBuilder) *RawNode {
	return newNode("row", map[string]any{"children": actions}, "", nil)
}

// ActionsGrid lays the actions out as cards.
func (s *PageBuilder) ActionsGrid(actions ...*ActionBuilder) *RawNode {
	return newNode("row", map[string]any{"children": actions, "variant": "grid"}, "", nil)
}

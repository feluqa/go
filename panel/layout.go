package panel

import (
	"fmt"
	"go.feluqa.numerimondes.com/schemas"
)

// Container is a layout node: stack, row, grid, aside or collapsible.
type Container struct {
	Meta[*Container]
	Gate[*Container]
	kind     string
	children []any
	opts     map[string]any
}

func newContainer(kind string, children []any) *Container {
	c := &Container{kind: kind, children: children, opts: map[string]any{}}
	c.Meta.bind(c)
	c.Gate.bind(c)

	return c
}

// Stack is a vertical flex container.
func (s *S) Stack(children ...Node) *Container { return newContainer("stack", toAnyList(children)) }

// Row is a horizontal flex container.
func (s *S) Row(children ...Node) *Container { return newContainer("row", toAnyList(children)) }

// Grid lays its children out in Cols columns.
func (s *S) Grid(cols schemas.Columns, children ...Node) *Container {
	c := newContainer("grid", toAnyList(children))
	if cols != nil {
		c.opts["cols"] = schemas.ValidateColumns(cols, "grid cols")
	}

	return c
}

// Aside is a fixed-width side column, a sibling of the main content in a row.
func (s *S) Aside(children ...Node) *Container { return newContainer("aside", toAnyList(children)) }

// Collapsible is a section with a chevron toggle.
func (s *S) Collapsible(label string, children ...Node) *Container {
	c := newContainer("collapsible", toAnyList(children))
	c.opts["label"] = label
	c.opts["collapsed"] = false

	return c
}

// Collapsed starts a collapsible closed.
func (c *Container) Collapsed(collapsed ...bool) *Container {
	c.only("Collapsed", "collapsible")
	c.opts["collapsed"] = flag(collapsed)

	return c
}

// Gap is the 0-12 gap scale of a stack, row or grid.
func (c *Container) Gap(gap int) *Container {
	c.only("Gap", "stack", "row", "grid")
	c.opts["gap"] = schemas.ValidateGap(gap, c.kind+" gap")

	return c
}

// Class adds CSS classes to the container.
func (c *Container) Class(class string) *Container {
	c.opts["class"] = class

	return c
}

// ColSpan is the container's span inside a parent grid.
func (c *Container) ColSpan(span schemas.Columns) *Container {
	c.opts["colSpan"] = schemas.ValidateColumns(span, "colSpan")

	return c
}

// ColStart is the container's start column inside a parent grid.
func (c *Container) ColStart(start schemas.Columns) *Container {
	c.opts["colStart"] = schemas.ValidateColumns(start, "colStart")

	return c
}

func (c *Container) only(method string, kinds ...string) {
	for _, kind := range kinds {
		if kind == c.kind {
			return
		}
	}
	panic(fmt.Sprintf("panel: %s() is not available on %s", method, c.kind))
}

// Wire implements Node.
func (c *Container) Wire(ctx *Ctx) (any, error) {
	options := copyMap(c.opts)
	options["children"] = c.children

	return newNode(c.kind, options, "", c.bag.resolved(ctx)).Wire(ctx)
}

// childList exposes the children to the tree walk.
func (c *Container) childList() []any { return c.children }

// Flex is a flex container with explicit direction and alignment.
type Flex struct {
	Meta[*Flex]
	Gate[*Flex]
	children []any
	opts     map[string]any
}

// Flex lays children out in a row (default) or a column.
func (s *S) Flex(children ...Node) *Flex {
	f := &Flex{children: toAnyList(children), opts: map[string]any{"direction": "row"}}
	f.Meta.bind(f)
	f.Gate.bind(f)

	return f
}

// Direction is "row" or "col".
func (f *Flex) Direction(direction string) *Flex {
	f.opts["direction"] = schemas.OneOf(direction, []string{"row", "col"}, "flex direction")

	return f
}

// Justify is start, center, end, between, around or evenly.
func (f *Flex) Justify(justify string) *Flex {
	f.opts["justify"] = schemas.OneOf(justify, []string{"start", "center", "end", "between", "around", "evenly"}, "flex justify")

	return f
}

// Align is start, center, end, stretch or baseline.
func (f *Flex) Align(align string) *Flex {
	f.opts["align"] = schemas.OneOf(align, []string{"start", "center", "end", "stretch", "baseline"}, "flex align")

	return f
}

// Gap is the 0-12 gap scale.
func (f *Flex) Gap(gap int) *Flex {
	f.opts["gap"] = schemas.ValidateGap(gap, "flex gap")

	return f
}

// Wrap lets the children wrap onto more lines.
func (f *Flex) Wrap() *Flex {
	f.opts["wrap"] = true

	return f
}

// Card renders the flex inside a card.
func (f *Flex) Card() *Flex {
	f.opts["variant"] = "card"

	return f
}

// Class adds CSS classes.
func (f *Flex) Class(class string) *Flex {
	f.opts["class"] = class

	return f
}

func (f *Flex) childList() []any { return f.children }

// Wire implements Node.
func (f *Flex) Wire(ctx *Ctx) (any, error) {
	options := copyMap(f.opts)
	options["children"] = f.children

	return newNode("flex", options, "", f.bag.resolved(ctx)).Wire(ctx)
}

// Section is a card section: title, description, icon, aside, actions, link.
type Section struct {
	Meta[*Section]
	Gate[*Section]
	children []any
	opts     map[string]any
	actions  []any
	newTab   bool
}

// Section is a card around its children; give it a Title.
func (s *S) Section(children ...Node) *Section {
	sec := &Section{children: toAnyList(children), opts: map[string]any{}}
	sec.Meta.bind(sec)
	sec.Gate.bind(sec)

	return sec
}

func (s *Section) set(key string, value any) *Section {
	s.opts[key] = value

	return s
}

// Title is the section heading.
func (s *Section) Title(title string) *Section { return s.set("title", title) }

// Description is muted text under the title.
func (s *Section) Description(text string) *Section { return s.set("description", text) }

// Icon beside the title, left (default) or right.
func (s *Section) Icon(name string, position ...string) *Section {
	return s.set("icon", schemas.IconValue(name, position))
}

// Aside is a display node beside the section body.
func (s *Section) Aside(node any) *Section { return s.set("aside", node) }

// Collapsible adds a chevron toggle.
func (s *Section) Collapsible(collapsible ...bool) *Section {
	return s.set("collapsible", flag(collapsible))
}

// Collapsed starts the section closed.
func (s *Section) Collapsed(collapsed ...bool) *Section { return s.set("collapsed", flag(collapsed)) }

// Columns lays the body out in a grid.
func (s *Section) Columns(columns schemas.Columns) *Section {
	return s.set("columns", schemas.ValidateColumns(columns, "section columns"))
}

// Actions are buttons in the section header.
func (s *Section) Actions(actions ...*ActionBuilder) *Section {
	s.actions = s.actions[:0]
	for _, action := range actions {
		s.actions = append(s.actions, action)
	}

	return s
}

// URL makes the title a link.
func (s *Section) URL(url string) *Section {
	if url == "" {
		panic("panel: section URL must be a non-empty string")
	}

	return s.set("url", url)
}

// OpenURLInNewTab opens URL in a new tab.
func (s *Section) OpenURLInNewTab(newTab ...bool) *Section {
	s.newTab = flag(newTab)

	return s
}

// Variant is "card" (default) or "plain".
func (s *Section) Variant(variant string) *Section {
	return s.set("variant", schemas.OneOf(variant, []string{"card", "plain"}, "section variant"))
}

// Class adds CSS classes.
func (s *Section) Class(class string) *Section { return s.set("class", class) }

// ColSpan is the section's span inside a parent grid.
func (s *Section) ColSpan(span schemas.Columns) *Section {
	return s.set("colSpan", schemas.ValidateColumns(span, "colSpan"))
}

// ColStart is the section's start column inside a parent grid.
func (s *Section) ColStart(start schemas.Columns) *Section {
	return s.set("colStart", schemas.ValidateColumns(start, "colStart"))
}

func (s *Section) childList() []any { return s.children }

// Wire implements Node.
func (s *Section) Wire(ctx *Ctx) (any, error) {
	options := copyMap(s.opts)
	if _, ok := options["url"]; ok && s.newTab {
		options["newTab"] = true
	}
	if actions := includedList(ctx, s.actions); len(actions) > 0 {
		options["actions"] = actions
	}
	options["children"] = s.children

	return newNode("section", options, "", s.bag.resolved(ctx)).Wire(ctx)
}

// TabSpec is one tab of S.Tabs: a Body, or Children optionally in columns.
type TabSpec struct {
	name, label string
	body        any
	children    []any
	hasChildren bool
	columns     schemas.Columns
	icon        map[string]any
	badge       *string
	active      bool
}

// Tab starts a layout tab; name it to make a named tabs block addressable.
func (s *S) Tab(label string) *TabSpec { return &TabSpec{label: label} }

// Name is the tab's key in a named tabs block.
func (t *TabSpec) Name(name string) *TabSpec {
	t.name = name

	return t
}

// Body is the tab's single content node.
func (t *TabSpec) Body(body any) *TabSpec {
	t.body = body

	return t
}

// Children are the tab's content, stacked or in columns.
func (t *TabSpec) Children(children ...Node) *TabSpec {
	t.children = toAnyList(children)
	t.hasChildren = true

	return t
}

// Columns lays the children out in a grid.
func (t *TabSpec) Columns(columns schemas.Columns) *TabSpec {
	t.columns = columns

	return t
}

// Icon beside the label.
func (t *TabSpec) Icon(name string, position ...string) *TabSpec {
	t.icon = schemas.IconValue(name, position)

	return t
}

// Badge after the label.
func (t *TabSpec) Badge(badge any) *TabSpec {
	text := fmt.Sprint(badge)
	t.badge = &text

	return t
}

// Active opens this tab first.
func (t *TabSpec) Active() *TabSpec {
	t.active = true

	return t
}

// Tabs is a tab container.
type Tabs struct {
	Meta[*Tabs]
	Gate[*Tabs]
	tabs []*TabSpec
	name string
	opts map[string]any
}

// Tabs builds a tab container; Name makes it addressable (every tab then needs a name).
func (s *S) Tabs(tabs ...*TabSpec) *Tabs {
	t := &Tabs{tabs: tabs, opts: map[string]any{}}
	t.Meta.bind(t)
	t.Gate.bind(t)

	return t
}

// Name makes the tabs block addressable by URL.
func (t *Tabs) Name(name string) *Tabs {
	if name == "" {
		panic("panel: a named tabs block needs a non-empty name")
	}
	t.name = name

	return t
}

// Class adds CSS classes.
func (t *Tabs) Class(class string) *Tabs {
	t.opts["class"] = class

	return t
}

func (t *Tabs) childList() []any {
	out := []any{}
	for _, tab := range t.tabs {
		out = append(out, t.tabBody(tab))
	}

	return out
}

// Wire implements Node.
func (t *Tabs) Wire(ctx *Ctx) (any, error) {
	seen := map[string]bool{}
	items := []any{}
	for _, tab := range t.tabs {
		if t.name != "" {
			if tab.name == "" {
				panic(fmt.Sprintf("panel: every tab in the named tabs block %q needs a name", t.name))
			}
			if seen[tab.name] {
				panic(fmt.Sprintf("panel: duplicate tab name %q on tabs block %q", tab.name, t.name))
			}
			seen[tab.name] = true
		}
		items = append(items, t.tabWire(ctx, tab))
	}
	options := copyMap(t.opts)
	options["tabs"] = items

	return newNode("tabs", options, t.name, t.bag.resolved(ctx)).Wire(ctx)
}

func (t *Tabs) tabWire(ctx *Ctx, tab *TabSpec) schemas.Tab {
	label := tab.label
	if label == "" {
		label = tab.name
	}
	if label == "" {
		panic("panel: a tab needs a label or a name")
	}
	body := t.tabBody(tab)
	if !includes(ctx, body) {
		body = newContainer("stack", nil)
	}
	return schemas.Tab{
		Name: tab.name, Label: ctx.Text(label), Body: body,
		Icon: tab.icon, Badge: tab.badge, Active: tab.active,
	}
}

func (t *Tabs) tabBody(tab *TabSpec) any {
	if tab.body != nil {
		if tab.hasChildren || tab.columns != nil {
			panic(fmt.Sprintf("panel: tab %q cannot combine Body with Children/Columns", tab.label))
		}

		return tab.body
	}
	if !tab.hasChildren {
		panic(fmt.Sprintf("panel: tab %q needs a Body or Children", tab.label))
	}
	if tab.columns != nil {
		grid := newContainer("grid", tab.children)
		grid.opts["cols"] = schemas.ValidateColumns(tab.columns, "grid cols")

		return grid
	}

	return newContainer("stack", tab.children)
}

// ActionGroup is a button group (default) or dropdown of actions.
func (s *S) ActionGroup(label string, actions ...*ActionBuilder) *RawNode {
	return newNode("actionGroup", map[string]any{"label": label, "children": actions}, "", nil)
}

// Dropdown is an action group always rendered as a menu.
func (s *S) Dropdown(label string, actions ...*ActionBuilder) *RawNode {
	return newNode("actionGroup", map[string]any{"label": label, "children": actions, "as": "dropdown"}, "", nil)
}

// ActionsRow is a row of standalone action buttons.
func (s *S) ActionsRow(actions ...*ActionBuilder) *RawNode {
	return newNode("row", map[string]any{"children": actions}, "", nil)
}

// ActionsGrid lays the actions out as cards.
func (s *S) ActionsGrid(actions ...*ActionBuilder) *RawNode {
	return newNode("row", map[string]any{"children": actions, "variant": "grid"}, "", nil)
}

// NavMenu is the sidebar navigation from the panel pages.
func (s *S) NavMenu() *RawNode { return newNode("navMenu", nil, "", nil) }

// UserMenu is the profile dropdown.
func (s *S) UserMenu() *RawNode { return newNode("userMenu", nil, "", nil) }

// UserMenuWithoutLocales is the profile dropdown without its language section.
func (s *S) UserMenuWithoutLocales() *RawNode {
	return newNode("userMenu", map[string]any{"locales": false}, "", nil)
}

// Logo is the panel brand.
func (s *S) Logo() *RawNode { return newNode("logo", nil, "", nil) }

// LocaleSwitcher switches the UI locale: "buttons" (default) or "dropdown".
func (s *S) LocaleSwitcher(variant ...string) *RawNode {
	options := map[string]any{}
	if len(variant) > 0 {
		options["variant"] = schemas.OneOf(variant[0], []string{"buttons", "dropdown"}, "locale switcher variant")
	}

	return newNode("localeSwitcher", options, "", nil)
}

// Spacer pushes the following siblings to the far edge.
func (s *S) Spacer() *RawNode { return newNode("spacer", nil, "", nil) }

// UnsavedIndicator marks the enclosing form's unsaved changes.
func (s *S) UnsavedIndicator(label ...string) *RawNode {
	options := map[string]any{}
	if len(label) > 0 {
		options["label"] = label[0]
	}

	return newNode("unsavedIndicator", options, "", nil)
}

// Notifications is the header notifications bell.
func (s *S) Notifications() *RawNode { return newNode("notifications", nil, "", nil) }

// ThemeToggle cycles light, dark and system.
func (s *S) ThemeToggle() *RawNode { return newNode("themeToggle", nil, "", nil) }

// DisplayDivider is a horizontal rule.
func (s *S) DisplayDivider() *RawNode { return newNode("displayDivider", nil, "", nil) }

func copyMap(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for key, value := range in {
		out[key] = value
	}

	return out
}

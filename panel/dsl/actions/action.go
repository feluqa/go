package actions

import (
	"errors"
	"fmt"
	actionspkg "go.feluqa.numerimondes.com/actions"
	"go.feluqa.numerimondes.com/panel/dsl/node"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/request"
	"go.feluqa.numerimondes.com/schemas"
	"go.feluqa.numerimondes.com/support"
	supportformat "go.feluqa.numerimondes.com/support/format"
	tablepkg "go.feluqa.numerimondes.com/tables"
	"go.laravel.com/web"
)

var (
	modalSizes  = []string{"sm", "md", "lg", "xl", "2xl", "3xl", "4xl", "5xl", "6xl", "7xl", "full"}
	buttonSizes = []string{"sm", "md", "lg"}
	specMethods = map[string]string{"visit": "URL", "submit": "Submit", "server": "Handle", "modal": "Modal", "custom": "Custom"}
)

// ActionHandler runs a server action or a form submit.
type ActionHandler func(ctx *ActionCtx) (actionspkg.Outcome, error)

// ModalQuery loads a modal's data when it opens.
type ModalQuery func(ctx *ActionCtx) (map[string]any, error)

// ActionCtx is what a handler receives.
type ActionCtx struct {
	*request.Ctx
	// Request is the framework request, as PageCtx.Request: session, auth and the client
	// IP live in its state, so a submit can sign the user in (auth.Attempt(ctx.Request, ...)).
	// Its *http.Request is ctx.Request.Request.
	Request *web.Request
	// Form is the validated form payload (declared keys only) when the action needs actionspkg.NeedForm.
	Form map[string]any
	// Row is the clicked table row when the action needs actionspkg.NeedRow.
	Row tablepkg.Row
	// Selection is the checked keys when the action needs actionspkg.NeedSelection.
	Selection []any
	// Params are the page's route params plus the payload's params.
	Params map[string]string
	// AllMatching is true when the user picked every row matching the table's state.
	AllMatching bool
	LoadRecords func() (any, error)
}

// ErrNoRecords is returned by Records outside a table's bulk action.
var ErrNoRecords = errors.New("panel: ActionCtx.Records is only available to a table's bulk actions")

// Records is the selected records as a fresh query of the table's driver: the checked
// keys, or every matching row when AllMatching. Bulk actions only.
func (c *ActionCtx) Records() (any, error) {
	if c.LoadRecords == nil {
		return nil, ErrNoRecords
	}

	return c.LoadRecords()
}

// Key is the clicked row's key: _key, then id; nil without a row.
func (c *ActionCtx) Key() any {
	if key, ok := c.Row["_key"]; ok && key != nil {
		return key
	}

	return c.Row["id"]
}

// ActionBuilder is one action; exactly one spec: URL, Submit, Handle, Modal or Custom.
type ActionBuilder struct {
	node.Meta[*request.Ctx, *ActionBuilder]
	node.Gate[*request.Ctx, *ActionBuilder]
	name         string
	opts, tail   map[string]any
	spec         map[string]any
	handler      ActionHandler
	queryFn      ModalQuery
	queryNeeds   []actionspkg.Need
	modalSize    string
	slideOver    bool
	skipValidate bool
	newTab       bool
	ability      string
	abilityArgs  []any
	mcp          bool
	// recordCheck is a RecordCheck[T] from AuthorizeRecord, nil for none.
	recordCheck any
}

// NewAction is an unregistered action (a page registers it through PageBuilder.Action).
func NewAction(name string) *ActionBuilder {
	a := &ActionBuilder{name: name, opts: map[string]any{}, tail: map[string]any{}, mcp: true}
	a.Meta.Bind(a)
	a.Gate.Bind(a)

	return a
}

// Name is the action's name.
func (a *ActionBuilder) Name() string { return a.name }

func (a *ActionBuilder) opt(key string, value any) *ActionBuilder {
	a.opts[key] = value

	return a
}

// Label is the button or link text.
func (a *ActionBuilder) Label(label string) *ActionBuilder { return a.opt("label", label) }

// Color tints the trigger, e.g. "danger" for a destructive action.
func (a *ActionBuilder) Color(color support.Color) *ActionBuilder {
	return a.opt("color", string(color))
}

// Badge is a count after the label, optionally tinted.
func (a *ActionBuilder) Badge(count any, color ...support.Color) *ActionBuilder {
	a.opts["badge"] = supportformat.ToString(count)
	if len(color) > 0 {
		a.opts["badgeColor"] = string(color[0])
	}

	return a
}

// Keybinding is a keyboard shortcut, e.g. "mod+s".
func (a *ActionBuilder) Keybinding(keys string) *ActionBuilder { return a.opt("keybinding", keys) }

// URL is the navigation spec; {row.*} templates resolve per row.
func (a *ActionBuilder) URL(href string) *ActionBuilder {
	return a.setSpec(map[string]any{"type": "visit", "href": href})
}

// OpenURLInNewTab opens URL in a new tab.
func (a *ActionBuilder) OpenURLInNewTab(state ...bool) *ActionBuilder {
	a.newTab = node.Enabled(state)

	return a
}

// Submit is the submit spec: the enclosing form, or another form by name.
func (a *ActionBuilder) Submit(form ...string) *ActionBuilder {
	spec := map[string]any{"type": "submit"}
	if len(form) > 0 && form[0] != "" {
		spec["form"] = form[0]
	}

	return a.setSpec(spec)
}

// Handle is the server spec: the handler gets the declared payloads.
func (a *ActionBuilder) Handle(handler ActionHandler, needs ...actionspkg.Need) *ActionBuilder {
	a.handler = handler
	if needs == nil {
		needs = []actionspkg.Need{}
	}

	return a.setSpec(map[string]any{"type": "server", "needs": needs})
}

// WithoutValidation keeps the enclosing form's rules as a key filter but stops them blocking.
func (a *ActionBuilder) WithoutValidation(state ...bool) *ActionBuilder {
	a.skipValidate = node.Enabled(state)

	return a
}

// Confirm shows a confirmation dialog before the action fires; it composes with any spec.
func (a *ActionBuilder) Confirm(title string, description ...string) *ActionBuilder {
	confirm := map[string]any{"title": title}
	if len(description) > 0 && description[0] != "" {
		confirm["description"] = description[0]
	}

	return a.opt("confirm", confirm)
}

// Modal is the modal spec: a body (a form collects input), nil for none.
func (a *ActionBuilder) Modal(title string, body wire.Node, description ...string) *ActionBuilder {
	spec := map[string]any{"type": "modal", "title": title}
	if len(description) > 0 && description[0] != "" {
		spec["description"] = description[0]
	}
	if body != nil && wire.Includes(nil, body) {
		spec["body"] = body
	}

	return a.setSpec(spec)
}

// ModalWidth is the modal width: sm … 7xl, full.
func (a *ActionBuilder) ModalWidth(width support.Size) *ActionBuilder {
	a.modalSize = schemas.OneOf(string(width), modalSizes, "modal width")

	return a
}

// SlideOver renders the modal as a right-anchored slide-over.
func (a *ActionBuilder) SlideOver(state ...bool) *ActionBuilder {
	a.slideOver = node.Enabled(state)

	return a
}

// Authorize is a gate check: a failing ability drops the action and is re-checked on dispatch.
func (a *ActionBuilder) Authorize(ability string, args ...any) *ActionBuilder {
	a.ability = ability
	a.abilityArgs = args

	return a
}

// Size is the trigger size: sm, md, lg.
func (a *ActionBuilder) Size(size support.Size) *ActionBuilder {
	return a.opt("size", schemas.OneOf(string(size), buttonSizes, "button size"))
}

// Outlined is an outlined trigger.
func (a *ActionBuilder) Outlined(state ...bool) *ActionBuilder {
	return a.opt("outlined", node.Enabled(state))
}

// Link styles the trigger as a link.
func (a *ActionBuilder) Link() *ActionBuilder { return a.opt("as", "link") }

// Button styles the trigger as a button (the default).
func (a *ActionBuilder) Button() *ActionBuilder { return a.opt("as", "button") }

// Custom is a client handler registered with defineCustomAction().
func (a *ActionBuilder) Custom(handler string, params ...map[string]any) *ActionBuilder {
	p := map[string]any{}
	if len(params) > 0 && params[0] != nil {
		p = params[0]
	}

	return a.setSpec(map[string]any{"type": "custom", "handler": handler, "params": p})
}

// Query is the modal data source, run when the modal opens (needs default to actionspkg.NeedRow).
func (a *ActionBuilder) Query(fn ModalQuery, needs ...actionspkg.Need) *ActionBuilder {
	a.queryFn = fn
	if len(needs) == 0 {
		needs = []actionspkg.Need{actionspkg.NeedRow}
	}
	a.queryNeeds = needs

	return a
}

// Icon is a Lucide icon name, left (default) or right of the label.
func (a *ActionBuilder) Icon(name string, position ...string) *ActionBuilder {
	a.tail["icon"] = schemas.IconValue(name, position)

	return a
}

// Tooltip is shown on hover.
func (a *ActionBuilder) Tooltip(text string) *ActionBuilder {
	a.tail["tooltip"] = text

	return a
}

// MCP hides the action from the panel's MCP server when false.
func (a *ActionBuilder) MCP(enabled bool) *ActionBuilder {
	a.mcp = enabled

	return a
}

// IsAuthorized reports the Authorize check for the request.
func (a *ActionBuilder) IsAuthorized(ctx *request.Ctx) bool {
	return a.ability == "" || (ctx != nil && ctx.Allows(a.ability, a.abilityArgs))
}

// Included reports whether the node participates in the current request.
func (a *ActionBuilder) Included(ctx *request.Ctx) bool {
	if !a.Gate.Included(ctx) {
		return false
	}

	return ctx == nil || a.IsAuthorized(ctx)
}

// MCPEnabled is false when MCP(false) hid the action from the panel's MCP server.
func (a *ActionBuilder) MCPEnabled() bool { return a.mcp }

// specMap is the action's spec type: visit, submit, server, modal, custom.
func (a *ActionBuilder) SpecMap() map[string]any { return a.spec }

// handlerFn is the server handler, nil for other specs.
func (a *ActionBuilder) HandlerFn() ActionHandler { return a.handler }

// QueryClosure is the modal data source, nil when unset.
func (a *ActionBuilder) QueryClosure() ModalQuery { return a.queryFn }

// QueryNeeds are the payloads the modal query reads.
func (a *ActionBuilder) QueryNeeds() []actionspkg.Need { return a.queryNeeds }

// Needs are the declared payloads of a server action.
func (a *ActionBuilder) Needs() []actionspkg.Need {
	needs, _ := a.spec["needs"].([]actionspkg.Need)

	return needs
}

// SkipsFormValidation reports WithoutValidation on an action that consumes its form.
func (a *ActionBuilder) SkipsFormValidation() bool {
	return a.skipValidate && a.spec != nil && actionspkg.ConsumesForm(a.spec)
}

// ModalBody is the modal's body, nil for none.
func (a *ActionBuilder) ModalBody() any {
	if a.spec == nil {
		return nil
	}

	return a.spec["body"]
}

// ActionChildren returns nested action nodes for traversal and editing.
func (a *ActionBuilder) ActionChildren() []any {
	if body := a.ModalBody(); body != nil {
		return []any{body}
	}

	return nil
}

// Wire implements Node.
func (a *ActionBuilder) Wire(ctx *request.Ctx) (any, error) {
	if a.spec == nil {
		return nil, fmt.Errorf("action %q needs one of URL/Submit/Handle/Modal/Custom", a.name)
	}
	spec, err := a.finalSpec()
	if err != nil {
		return nil, err
	}
	options := wire.CopyMap(a.opts)
	for key, value := range a.tail {
		options[key] = value
	}
	options["spec"] = spec

	return wire.NewNamedNode("action", options, a.name, a.ResolvedMeta(ctx)).Wire(ctx)
}

func (a *ActionBuilder) finalSpec() (map[string]any, error) {
	spec := wire.CopyMap(a.spec)
	modalOnly := func(what string) error {
		if spec["type"] != "modal" {
			return fmt.Errorf("%s is only valid on modal actions (action %q)", what, a.name)
		}

		return nil
	}
	if a.modalSize != "" {
		if err := modalOnly("ModalWidth"); err != nil {
			return nil, err
		}
		spec["size"] = a.modalSize
	}
	if a.slideOver {
		if err := modalOnly("SlideOver"); err != nil {
			return nil, err
		}
		spec["slideOver"] = true
	}
	if a.queryFn != nil {
		if err := modalOnly("Query"); err != nil {
			return nil, err
		}
		if err := assertNoQueryModalSecret(spec["body"], a.name); err != nil {
			return nil, err
		}
		spec["query"] = true
		spec["queryNeeds"] = a.queryNeeds
	}
	if a.newTab && spec["type"] == "visit" {
		spec["newTab"] = true
	}
	if a.skipValidate && actionspkg.ConsumesForm(spec) {
		spec["validate"] = false
	}

	return spec, nil
}

func (a *ActionBuilder) setSpec(spec map[string]any) *ActionBuilder {
	if a.spec != nil {
		panic(fmt.Sprintf("panel: action %q already has a spec (%s)", a.name, specMethods[a.spec["type"].(string)]))
	}
	a.spec = spec

	return a
}

// RecordCheck authorizes one record before a typed action runs; an error
// (auth.Deny, a *Denial from auth.Authorize) answers instead of the handler.
type RecordCheck[T any] func(ctx *ActionCtx, record T) error

func assertNoQueryModalSecret(body any, action string) error {
	if !wire.Includes(nil, body) {
		return nil
	}
	if field, ok := body.(interface {
		IsSecret() bool
		FieldName() string
	}); ok && field.IsSecret() {
		return fmt.Errorf("password %q: Secret does not work in a modal form loaded by Query (action %q)", field.FieldName(), action)
	}
	if parent, ok := body.(interface{ ChildList() []any }); ok {
		for _, child := range parent.ChildList() {
			if err := assertNoQueryModalSecret(child, action); err != nil {
				return err
			}
		}
	}
	return nil
}

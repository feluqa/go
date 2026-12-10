package panel

import (
	actionspkg "go.feluqa.numerimondes.com/actions"
	querydata "go.feluqa.numerimondes.com/data"
	formspkg "go.feluqa.numerimondes.com/forms"
	supportformat "go.feluqa.numerimondes.com/support/format"
	"net/http"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/web"
)

const embedAction = "__embed"

func formEndpoints() []endpoint {
	return []endpoint{
		{method: http.MethodPost, pattern: []string{"forms", ":name"}, run: submitForm},
		{method: http.MethodPost, pattern: []string{"actions", ":name"}, run: runAction},
		{method: http.MethodPost, pattern: []string{"actions", ":name", "data"}, run: actionData},
	}
}

// formRules are a form's rules and labels: upload keys also check the path was
// issued or is stored, richtext embeds validate per kind, apply narrows them.
type formRules struct {
	rules      map[string][]string
	attributes map[string]string
	hostRules  map[string]formspkg.HostRule
	apply      func(map[string]any) map[string]any
}

func (c *endpointCtx) rulesFor(children []any, records []any) formRules {
	ctx := c.ctx()
	rules := CollectRules(ctx, children)
	hostRules := c.panel.hostRules()
	rules = c.bindUploads(rules, children, records, hostRules)
	apply := c.bindEmbeds(rules, children, records, hostRules)
	bindSources(ctx, rules, children, records, hostRules)

	return formRules{rules: rules, attributes: CollectAttributes(ctx, children), hostRules: hostRules, apply: apply}
}

func (c *endpointCtx) formRules(form *FormBuilder, loaded []any) (formRules, error) {
	if err := form.SeedSecrets(); err != nil {
		return formRules{}, err
	}
	records := append([]any{form.RecordData(c.ctx())}, loaded...)

	return c.rulesFor(form.IncludedChildren(), records), nil
}

func (c *endpointCtx) validate(input map[string]any, fr formRules) (map[string]any, formspkg.ValidationErrors, error) {
	return formspkg.Validate(c.ctx(), input, fr.rules, formspkg.ValidateOptions{Attributes: fr.attributes, HostRules: fr.hostRules})
}

// validated validates or answers Laravel's 422.
func (c *endpointCtx) validated(input map[string]any, fr formRules) (map[string]any, error) {
	data, errs, err := c.validate(input, fr)
	if err != nil {
		return nil, err
	}
	if len(errs) > 0 {
		return nil, invalid(errs)
	}
	if fr.apply != nil {
		data = fr.apply(data)
	}

	return data, nil
}

func (c *endpointCtx) baseActionCtx(payload map[string]any) *ActionCtx {
	params := map[string]string{}
	for k, v := range bag(payload["params"]) {
		if s, ok := scalarString(v); ok {
			params[k] = s
		}
	}
	for k, v := range c.res.ctx.Params {
		params[k] = v
	}
	selection, _ := payload["selection"].([]any)

	return &ActionCtx{
		Ctx:       c.ctx(),
		Request:   c.r,
		Form:      bag(payload["form"]),
		Row:       bag(payload["row"]),
		Selection: selection,
		Params:    params,
	}
}

// FormOutcome is what a form submit came to: errors, a redirect, or effects.
type FormOutcome struct {
	Errors   formspkg.ValidationErrors
	Redirect string
	Effects  any
}

func (c *endpointCtx) submitFormOutcome(name string, body map[string]any) (*FormOutcome, error) {
	form, ok := c.res.s.ReachableForm(c.ctx(), name)
	if !ok || form.SubmitHandler() == nil {
		return nil, notFound(`Form "` + name + `" is not submittable on this page.`)
	}
	fr, err := c.formRules(form, nil)
	if err != nil {
		return nil, err
	}
	children := form.IncludedChildren()
	input := normalizeDatetimeInput(c.ctx(), form.ApplySecretInput(bag(formspkg.EmptyToNull(body))), children)
	data, errs, err := c.validate(input, fr)
	if err != nil {
		return nil, err
	}
	if len(errs) > 0 {
		return &FormOutcome{Errors: errs}, nil
	}
	actx := c.baseActionCtx(map[string]any{})
	actx.Form = fr.apply(data)
	outcome, err := form.SubmitHandler()(actx)
	if errs, ok := fieldErrors(err); ok {
		return &FormOutcome{Errors: errs}, nil
	}
	if err != nil {
		return nil, err
	}
	if redirect, ok := outcome.(actionspkg.Redirect); ok {
		return &FormOutcome{Redirect: string(redirect)}, nil
	}
	effects, _ := outcome.(*actionspkg.Effects)
	if effects == nil {
		effects = actionspkg.NewEffects()
	}
	wired, err := Materialize(c.ctx(), effects)
	if err != nil {
		return nil, err
	}

	return &FormOutcome{Effects: wired}, nil
}

var formsTail = regexp.MustCompile(`/forms/[^/]+/?$`)

// submitForm is POST forms/{name}: an Inertia visit; errors and effects travel
// through the session, then the client follows the redirect back.
func submitForm(c *endpointCtx) (any, error) {
	outcome, err := c.submitFormOutcome(c.arg(0), c.body())
	if err != nil {
		return nil, err
	}
	page := formsTail.ReplaceAllString(c.r.URL.Path, "")
	switch {
	case outcome.Errors != nil:
		flashErrors(c.r, outcome.Errors)
	case outcome.Redirect != "":
		return redirectVisit(outcome.Redirect), nil
	default:
		flashEffects(c.r, outcome.Effects)
	}

	return backTo(c.r, page), nil
}

func flashEffects(r *web.Request, effects any) {
	if r.HasSession() {
		flashInertia(r, "feluqa.effects", effects)
	}
}

func effectsBody(outcome actionspkg.Outcome, fallback *actionspkg.Effects) map[string]any {
	if effects, ok := outcome.(*actionspkg.Effects); ok && effects != nil {
		return map[string]any{"effects": effects}
	}
	if redirect, ok := outcome.(actionspkg.Redirect); ok {
		return map[string]any{"effects": actionspkg.NewEffects().Redirect(string(redirect))}
	}

	return map[string]any{"effects": fallback}
}

// runAction is POST actions/{name}: the enclosing form validates payload.form
// unless the action skips validation.
func runAction(c *endpointCtx) (any, error) {
	return c.runActionWith(c.arg(0), bag(c.body()["payload"]))
}

func (c *endpointCtx) runActionWith(name string, payload map[string]any) (any, error) {
	if name == embedAction {
		return c.applyEmbed(payload)
	}
	action, ok := c.res.s.ReachableAction(c.ctx(), name)
	if !ok || action.handlerFn() == nil {
		return nil, notFound(`Action "` + name + `" has no server handler on this page.`)
	}
	actx, err := c.actionCtx(name, payload)
	if err != nil {
		return nil, err
	}
	form, err := c.actionForm(name, payload, !action.SkipsFormValidation())
	if err != nil {
		return nil, err
	}
	if form != nil {
		actx.Form = form
	}
	outcome, err := action.handlerFn()(actx)
	if err != nil {
		return nil, err
	}

	return effectsBody(outcome, actionspkg.NewEffects()), nil
}

func (c *endpointCtx) actionCtx(name string, payload map[string]any) (*ActionCtx, error) {
	return c.withBulkSelection(name, payload, c.baseActionCtx(payload))
}

func (c *endpointCtx) actionForm(name string, payload map[string]any, gate bool) (map[string]any, error) {
	form := c.enclosingForm(name)
	if form == nil {
		return nil, nil
	}
	var loaded []any
	if gate {
		var err error
		if loaded, err = c.modalRecord(name, payload); err != nil {
			return nil, err
		}
	}
	fr, err := c.formRules(form, loaded)
	if err != nil {
		return nil, err
	}
	if len(fr.rules) == 0 {
		return nil, nil
	}
	input := normalizeDatetimeInput(c.ctx(), form.ApplySecretInput(bag(formspkg.EmptyToNull(bag(payload["form"])))), form.IncludedChildren())
	if !gate {
		return declaredKeysOnly(input, fr.rules), nil
	}

	return c.validated(input, fr)
}

// modalRecord is the record a modal form was loaded with, its query re-run for
// this submit, so stored upload paths pass.
func (c *endpointCtx) modalRecord(name string, payload map[string]any) ([]any, error) {
	action := c.enclosingQueryAction(name)
	if action == nil || action.QueryClosure() == nil {
		return nil, nil
	}
	for _, need := range action.QueryNeeds() {
		value := payload[string(need)]
		if value == nil || value == "" {
			return nil, nil
		}
		if list, ok := value.([]any); ok && len(list) == 0 {
			return nil, nil
		}
	}
	actx, err := c.actionCtx(action.Name(), payload)
	if err != nil {
		return nil, err
	}
	data, err := action.QueryClosure()(actx)
	if err != nil || data == nil {
		return nil, err
	}

	return []any{data}, nil
}

// actionData is POST actions/{name}/data: a modal's query with the row/selection.
func actionData(c *endpointCtx) (any, error) {
	name := c.arg(0)
	action, ok := c.res.s.ReachableAction(c.ctx(), name)
	if !ok || action.QueryClosure() == nil {
		return nil, notFound(`Action "` + name + `" has no data query on this page.`)
	}
	actx, err := c.actionCtx(name, bag(c.body()["payload"]))
	if err != nil {
		return nil, err
	}
	data, err := action.QueryClosure()(actx)
	if err != nil {
		return nil, err
	}

	return map[string]any{"data": ModalData(c.ctx(), data, action)}, nil
}

// declaredKeysOnly keeps the keys the rules declare, values as-is.
func declaredKeysOnly(input map[string]any, rules map[string][]string) map[string]any {
	keys := []string{}
	for pattern := range rules {
		keys = append(keys, formspkg.ExpandKey(input, pattern)...)
	}
	containers := map[string]bool{}
	for _, key := range keys {
		parts := strings.Split(key, ".")
		for i := 1; i < len(parts); i++ {
			containers[strings.Join(parts[:i], ".")] = true
		}
	}
	picked := map[string]any{}
	for _, key := range keys {
		if !formspkg.DataHas(input, key) {
			continue
		}
		if !containers[key] {
			querydata.Set(picked, key, querydata.Get(input, key))
		} else if !formspkg.DataHas(picked, key) {
			querydata.Set(picked, key, map[string]any{})
		}
	}

	return formspkg.FinishLists(picked, input).(map[string]any)
}

// enclosing finds, in the materialized page, the closest form above an action
// that reads its form, and the closest query-loading modal above it.
type enclosing struct{ form, query string }

func (c *endpointCtx) enclosingFor(actionName string) *enclosing {
	ctx := c.ctx()
	for _, root := range []any{c.res.tree, c.res.headerActions} {
		tree, err := Materialize(ctx, root)
		if err != nil {
			continue
		}
		if found := searchEnclosing(tree, actionName, enclosing{}); found != nil {
			return found
		}
	}

	return nil
}

func searchEnclosing(value any, actionName string, outer enclosing) *enclosing {
	switch v := value.(type) {
	case []any:
		for _, child := range v {
			if found := searchEnclosing(child, actionName, outer); found != nil {
				return found
			}
		}
	case map[string]any:
		name, _ := v["name"].(string)
		spec := bag(bag(v["options"])["spec"])
		if v["kind"] == "action" && name == actionName {
			// A need is a Need after materialize, or its string after a JSON round-trip.
			needs, _ := spec["needs"].([]any)
			for _, need := range needs {
				if isFormNeed(need) && outer.form != "" {
					return &outer
				}
			}

			return nil
		}
		inner := outer
		if v["kind"] == "form" && name != "" {
			inner.form = name
		}
		if v["kind"] == "action" && name != "" && spec["query"] == true {
			inner.query = name
		}
		for _, child := range v {
			if found := searchEnclosing(child, actionName, inner); found != nil {
				return found
			}
		}
	}

	return nil
}

// isFormNeed reports actionspkg.NeedForm, as a Need or as the plain string a JSON
// round-trip makes of it.
func isFormNeed(need any) bool {
	switch n := need.(type) {
	case actionspkg.Need:
		return n == actionspkg.NeedForm
	case string:
		return n == string(actionspkg.NeedForm)
	}

	return false
}

func (c *endpointCtx) enclosingForm(actionName string) *FormBuilder {
	found := c.enclosingFor(actionName)
	if found == nil {
		return nil
	}
	form, _ := c.res.s.ReachableForm(c.ctx(), found.form)

	return form
}

func (c *endpointCtx) enclosingQueryAction(actionName string) *ActionBuilder {
	found := c.enclosingFor(actionName)
	if found == nil || found.query == "" {
		return nil
	}
	action, _ := c.res.s.ReachableAction(c.ctx(), found.query)

	return action
}

var instant = regexp.MustCompile(`(?i)^\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}(:\d{2}(\.\d+)?)?\s*(Z|[+-]\d{2}:?\d{2})$`)

// normalizeDatetimeInput turns every submitted datetime instant (UTC from the
// client) into its wall clock in the app timezone before validation.
func normalizeDatetimeInput(ctx *Ctx, input map[string]any, children []any) map[string]any {
	for key, field := range FieldsByKey(children, "") {
		if _, ok := field.(*DatetimeField); ok && !field.core().IsTranslatable() {
			mapAt(input, strings.Split(key, "."), func(v any) any { return toAppTime(ctx, v) })
		}
	}

	return input
}

func mapAt(data any, segments []string, fn func(any) any) {
	head, rest := segments[0], segments[1:]
	visit := func(get func() any, set func(any)) {
		if len(rest) == 0 {
			set(fn(get()))
		} else {
			mapAt(get(), rest, fn)
		}
	}
	switch v := data.(type) {
	case map[string]any:
		for key := range v {
			if head == "*" || key == head {
				visit(func() any { return v[key] }, func(x any) { v[key] = x })
			}
		}
	case []any:
		for i := range v {
			if head == "*" || supportformat.ToString(i) == head {
				visit(func() any { return v[i] }, func(x any) { v[i] = x })
			}
		}
	}
}

func toAppTime(ctx *Ctx, value any) any {
	s, ok := value.(string)
	if !ok || !instant.MatchString(s) {
		return value
	}
	normalized := strings.Replace(s, " ", "T", 1)
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04Z07:00", "2006-01-02T15:04:05Z0700", "2006-01-02T15:04Z0700"} {
		if t, err := time.Parse(layout, normalized); err == nil {
			return t.In(ctx.location()).Format("2006-01-02 15:04:05")
		}
	}

	return value
}

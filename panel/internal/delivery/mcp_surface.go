package delivery

import support "go.feluqa.numerimondes.com/support"
import formsview "go.feluqa.numerimondes.com/panel/dsl/forms"
import actionview "go.feluqa.numerimondes.com/panel/dsl/actions"
import (
	"fmt"
	querydata "go.feluqa.numerimondes.com/data"
	"go.feluqa.numerimondes.com/forms"
	mcppkg "go.feluqa.numerimondes.com/mcp"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/internal/mcpsurface"

	supportformat "go.feluqa.numerimondes.com/support/format"
	"slices"
	"strings"
)

// describeSurface is what a built page offers an agent: executables (server
// actions and onSubmit forms), queryable tables, and what was left out and why.
func (c *endpointCtx) describeSurface(withValues bool) (map[string]any, error) {
	executables, excluded := []any{}, []any{}
	tableOf := c.actionTables()
	for _, name := range support.SortedKeys(c.res.s.Actions()) {
		id := c.res.page.Path + ":" + name
		action, ok := c.exposedAction(name)
		if !ok {
			continue
		}
		if action.SpecMap()["type"] == "custom" {
			excluded = append(excluded, map[string]any{"id": id, "reason": "client-only custom action: it runs in the browser"})

			continue
		}
		if action.HandlerFn() == nil {
			continue
		}
		form := c.enclosingForm(name)
		if reason := c.unfillableReason(form, !action.SkipsFormValidation()); reason != "" {
			excluded = append(excluded, map[string]any{"id": id, "reason": reason})

			continue
		}
		entry, err := c.describeAction(id, action, form, tableOf[name], withValues)
		if err != nil {
			return nil, err
		}
		executables = append(executables, entry)
	}
	for _, form := range c.res.s.Forms() {
		name := form.Name()
		if !form.Included(c.ctx()) || form.SubmitHandler() == nil || c.res.s.Actions()[name] != nil {
			continue
		}
		id := c.res.page.Path + ":" + name
		if reason := c.unfillableReason(form, true); reason != "" {
			excluded = append(excluded, map[string]any{"id": id, "reason": reason})

			continue
		}
		described, err := c.describeForm(form, withValues)
		if err != nil {
			return nil, err
		}
		entry := map[string]any{"id": id, "kind": "form"}
		for k, v := range described {
			entry[k] = v
		}
		executables = append(executables, entry)
	}
	isLibrary := func(v any) bool { n, ok := v.(*wire.RawNode); return ok && n.Kind == "mediaLibrary" }
	if formsview.Find(c.res.tree, isLibrary) != nil {
		excluded = append(excluded, map[string]any{"id": c.res.page.Path + ":mediaLibrary", "reason": "client-only media library: it runs in the browser"})
	}
	tables := []any{}
	for _, name := range support.SortedKeys(c.res.s.Tables()) {
		table, ok := c.res.s.ReachableTable(c.ctx(), name)
		if !ok || table.QueryClosure() == nil {
			continue
		}
		described, err := c.describeTable(table)
		if err != nil {
			return nil, err
		}
		tables = append(tables, described)
		if table.ReorderColumn() != "" {
			excluded = append(excluded, map[string]any{"id": c.res.page.Path + ":" + name + ".reorder", "reason": "drag-reorder runs in the browser"})
		}
	}

	return map[string]any{"executables": executables, "tables": tables, "excluded": excluded}, nil
}

// briefSurface is describeSurface cut to an index for the bare search().
func (c *endpointCtx) briefSurface() (map[string]any, error) {
	full, err := c.describeSurface(false)
	if err != nil {
		return nil, err
	}
	executables := []any{}
	for _, e := range full["executables"].([]any) {
		entry := bag(e)
		brief := map[string]any{"id": entry["id"], "kind": entry["kind"]}
		if entry["label"] != nil {
			brief["label"] = entry["label"]
		}
		executables = append(executables, brief)
	}
	tables := []any{}
	for _, t := range full["tables"].([]any) {
		tables = append(tables, bag(t)["table"])
	}

	return map[string]any{"executables": executables, "tables": tables, "excluded": full["excluded"]}, nil
}

func (c *endpointCtx) exposedAction(name string) (*actionview.ActionBuilder, bool) {
	action, ok := c.res.s.ReachableAction(c.ctx(), name)
	if !ok || !action.MCPEnabled() {
		return nil, false
	}

	return action, true
}

// executable is what execute() runs for name: its action (nil for an onSubmit
// form) and the form it submits; anything search() does not list is refused.
func (c *endpointCtx) executable(name string) (*actionview.ActionBuilder, *formsview.FormBuilder, error) {
	id := c.res.page.Path + ":" + name
	refused := mcppkg.AgentErrorf("%q is not executable here. Call search() for this page.", id)
	if c.res.s.Actions()[name] != nil {
		action, ok := c.exposedAction(name)
		if !ok || action.HandlerFn() == nil || action.SpecMap()["type"] == "custom" {
			return nil, nil, refused
		}
		form := c.enclosingForm(name)
		if c.unfillableReason(form, !action.SkipsFormValidation()) != "" {
			return nil, nil, refused
		}

		return action, form, nil
	}
	if form, ok := c.res.s.ReachableForm(c.ctx(), name); ok && form.SubmitHandler() != nil {
		if c.unfillableReason(form, true) != "" {
			return nil, nil, refused
		}

		return nil, form, nil
	}

	return nil, nil, mcppkg.AgentErrorf("Unknown executable %q. Call search() for this page.", id)
}

func (c *endpointCtx) describeAction(id string, action *actionview.ActionBuilder, form *formsview.FormBuilder, table string, withValues bool) (map[string]any, error) {
	wired, err := wire.Materialize(c.ctx(), action)
	if err != nil {
		return nil, err
	}
	options := bag(bag(mcppkg.JSONValue(wired))["options"])
	entry := map[string]any{"id": id, "kind": "action"}
	if label, ok := options["label"].(string); ok && label != "" {
		entry["label"] = label
	}
	if title, ok := bag(options["confirm"])["title"].(string); ok && title != "" {
		entry["confirm"] = title
	}
	if needs := action.Needs(); len(needs) > 0 {
		entry["needs"] = needs
	}
	if table != "" {
		entry["table"] = table
	}
	if form != nil {
		described, err := c.describeForm(form, withValues)
		if err != nil {
			return nil, err
		}
		entry["form"] = described
	}

	return entry, nil
}

// actionTables maps an action name to the table whose action lists include it.
func (c *endpointCtx) actionTables() map[string]string {
	out := map[string]string{}
	wired, err := wire.Materialize(c.ctx(), c.res.tree)
	if err != nil {
		return out
	}
	var walk func(v any, table string)
	walk = func(v any, table string) {
		switch n := v.(type) {
		case map[string]any:
			kind, _ := n["kind"].(string)
			name, _ := n["name"].(string)
			if kind == "action" && name != "" && table != "" {
				if _, seen := out[name]; !seen {
					out[name] = table
				}
			}
			if kind == "table" {
				table = name
			}
			for _, k := range support.SortedKeys(n) {
				walk(n[k], table)
			}
		case []any:
			for _, child := range n {
				walk(child, table)
			}
		}
	}
	walk(mcppkg.JSONValue(wired), "")

	return out
}

// bulkTableOf is the table whose bulk actions include the action, as the browser names it.
func (c *endpointCtx) bulkTableOf(action string) string {
	for _, name := range support.SortedKeys(c.res.s.Tables()) {
		if table, ok := c.res.s.ReachableTable(c.ctx(), name); ok && table.HasBulkAction(c.ctx(), action) {
			return name
		}
	}

	return ""
}

// formShape is the form's fields by rule key and its rules.
func (c *endpointCtx) formShape(form *formsview.FormBuilder) (map[string]formsview.Field, map[string][]string) {
	children := form.IncludedChildren()
	_ = form.SeedSecrets()

	return formsview.FieldsByKey(children, ""), formsview.CollectRules(c.ctx(), children)
}

func (c *endpointCtx) describeForm(form *formsview.FormBuilder, withValues bool) (map[string]any, error) {
	fields, rules := c.formShape(form)
	described, excluded, _, err := c.describeFields(fields, rules, mcpsurface.AllowsFiles(c.r.Context()))
	if err != nil {
		return nil, err
	}
	out := map[string]any{"form": form.Name(), "fields": described}
	if len(excluded) > 0 {
		out["excludedFields"] = excluded
	}
	if withValues {
		shown := map[string]bool{}
		for _, f := range described {
			if f["kind"] != "password" {
				shown[supportformat.ToString(f["name"])] = true
			}
		}
		values := map[string]any{}
		for k, v := range form.RecordData(c.ctx()) {
			if shown[k] {
				values[k] = v
			}
		}
		if len(values) > 0 {
			out["values"] = mcppkg.JSONValue(values)
		}
	}

	return out, nil
}

// unfillableReason is why an executable submitting form cannot pass over MCP,
// or "": every field is a file field, or a required one is.
func (c *endpointCtx) unfillableReason(form *formsview.FormBuilder, validated bool) string {
	if form == nil {
		return ""
	}
	fields, rules := c.formShape(form)
	described, excluded, required, err := c.describeFields(fields, rules, mcpsurface.AllowsFiles(c.r.Context()))
	if err != nil {
		return "the form failed to build"
	}
	if len(described) == 0 && len(excluded) > 0 {
		return "every field of its form is a file field MCP cannot fill (see its excludedFields)"
	}
	if !validated || len(required) == 0 {
		return ""
	}
	names, kinds := []string{}, []string{}
	for _, f := range required {
		names = append(names, fmt.Sprintf("%q", f[0]))
		if !slices.Contains(kinds, f[1]) {
			kinds = append(kinds, f[1])
		}
	}
	if len(names) == 1 {
		return fmt.Sprintf("field %s is required and cannot be filled over MCP (%s)", names[0], strings.Join(kinds, ", "))
	}

	return fmt.Sprintf("fields %s are required and cannot be filled over MCP (%s)", strings.Join(names, ", "), strings.Join(kinds, ", "))
}

// describeFields lists fields keyed as FieldsByKey keys them; a container's
// children follow it as name.*.child. File fields are excluded.
func (c *endpointCtx) describeFields(fields map[string]formsview.Field, rules map[string][]string, files bool) ([]map[string]any, []map[string]any, [][2]string, error) {
	described, excluded, required := []map[string]any{}, []map[string]any{}, [][2]string{}
	rowMandatory := map[string]bool{}
	for _, name := range support.SortedKeys(fields) {
		field := fields[name]
		mandatory := true
		if cut := strings.LastIndex(name, ".*."); cut >= 0 {
			mandatory = rowMandatory[name[:cut]]
		}
		kind := field.FieldKind()
		if mcppkg.ExcludesKind(kind, files) {
			reason := kind + " fields cannot be filled over MCP"
			if kind == "upload" {
				reason = "upload fields need the MCP server's FetchRemote to be filled over MCP"
			}
			excluded = append(excluded, map[string]any{"name": name, "kind": kind, "reason": reason})
			if mandatory && mcppkg.HasRequiredRule(name, rules) {
				required = append(required, [2]string{name, kind})
			}

			continue
		}
		wired, err := wire.Materialize(c.ctx(), field)
		if err != nil {
			return nil, nil, nil, err
		}
		options := bag(bag(mcppkg.JSONValue(wired))["options"])
		minItems, _ := options["minItems"].(float64)
		rowMandatory[name] = mandatory && (slices.Contains(rules[name], "required") || minItems > 0)
		container := false
		for key := range fields {
			container = container || strings.HasPrefix(key, name+".*.")
		}
		described = append(described, c.describeField(field, name, options, rules, !container))
	}

	return described, excluded, required, nil
}

func (c *endpointCtx) describeField(field formsview.Field, name string, options map[string]any, rules map[string][]string, nested bool) map[string]any {
	var nestedRules map[string][]string
	if nested {
		nestedRules = map[string][]string{}
		for key, list := range rules {
			if strings.HasPrefix(key, name+".") {
				nestedRules[key] = list
			}
		}
	}
	mask, hasMask := options["mask"].(string)
	dependsOn, _ := options["dependsOn"].([]any)
	_, acceptIsText := options["accept"].(string)
	help, _ := options["helperText"].(string)
	label := field.CoreState().LabelText()
	if label != "" {
		label = c.ctx().Text(label)
	}
	var richtextNodes []string
	var embeds []any
	if rich, ok := field.(*formsview.RichtextField); ok {
		richtextNodes = forms.RichtextNodeTypes()
		embeds = c.describeEmbeds(rich)
	}
	return mcppkg.DescribeField(mcppkg.FieldDescription{
		Name:          name,
		Kind:          field.FieldKind(),
		Label:         label,
		Help:          help,
		Rules:         rules[name],
		NestedRules:   nestedRules,
		Mask:          mask,
		HasMask:       hasMask,
		DependsOn:     dependsOn,
		Options:       mcppkg.FieldChoices(options, isServed(field)),
		File:          mcppkg.IsFileKind(field.FieldKind()),
		Accept:        options["accept"],
		AcceptIsText:  acceptIsText,
		Multiple:      options["multiple"] == true,
		Translatable:  field.CoreState().IsTranslatable(),
		RichtextNodes: richtextNodes,
		Embeds:        embeds,
	})
}

func (c *endpointCtx) describeEmbeds(field *formsview.RichtextField) []any {
	out := []any{}
	for _, embed := range field.EmbedList() {
		children := embed.FieldList()
		described, excluded, _, err := c.describeFields(formsview.FieldsByKey(children, ""), formsview.CollectRules(c.ctx(), children), false)
		if err != nil {
			continue
		}
		entry := map[string]any{"kind": embed.Kind(), "label": c.ctx().Text(embed.LabelText()), "fields": described}
		for _, ex := range excluded {
			// fetchInto walks only the form's own fields: a file in an embed stays excluded.
			if ex["kind"] == "upload" {
				ex["reason"] = "a file inside a richtext embed cannot be sent as {url} over MCP"
			}
		}
		if len(excluded) > 0 {
			entry["excludedFields"] = excluded
		}
		out = append(out, entry)
	}

	return out
}

func isServed(field formsview.Field) bool {
	switch f := field.(type) {
	case *formsview.SelectField:
		return f.SearchClosure() != nil
	case *formsview.RelationField:
		return f.QueryClosure() != nil
	}

	return false
}

// assertSendable refuses a changed file field: an agent may only echo its stored value.
func (c *endpointCtx) assertSendable(form *formsview.FormBuilder, input map[string]any) error {
	files := mcpsurface.AllowsFiles(c.r.Context())
	stored := form.RecordData(c.ctx())
	fields, _ := c.formShape(form)
	changed := []string{}
	for _, key := range support.SortedKeys(fields) {
		field := fields[key]
		if rich, ok := field.(*formsview.RichtextField); ok {
			if err := mcppkg.ValidateRichtextDocuments(key, input, rich.CoreState().IsTranslatable()); err != nil {
				return err
			}
		}
		if !mcppkg.IsFileKind(field.FieldKind()) {
			continue
		}
		remote := !mcppkg.ExcludesKind(field.FieldKind(), files)
		for _, at := range mcppkg.ValuesAt(key, input) {
			if !mcppkg.UnchangedFile(mcppkg.JSONValue(at.Value), mcppkg.JSONValue(querydata.Get(stored, at.Path)), remote) {
				changed = append(changed, at.Path)
			}
		}
	}
	if len(changed) > 0 {
		return mcppkg.AgentErrorf("Send a file field as {url} or its current value; fields listed in excludedFields only as their current value: %s.", strings.Join(changed, ", "))
	}

	return nil
}

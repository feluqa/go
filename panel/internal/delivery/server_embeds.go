package delivery

import formsview "feluqa.com/panel/dsl/forms"
import (
	actionspkg "feluqa.com/actions"
	querydata "feluqa.com/data"
	formspkg "feluqa.com/forms"
	"feluqa.com/panel/dsl/wire"

	"feluqa.com/panel/request"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
	"strconv"
)

const embedsRule = "feluqa_embeds"

func flashInertia(r *web.Request, key string, value any) { inertia.Flash(r, key, value) }

// applyEmbed is the embed modal's Apply: payload.form against the embed's own fields.
func (c *endpointCtx) applyEmbed(payload map[string]any) (any, error) {
	ref := bag(payload["embed"])
	field, _ := ref["field"].(string)
	kind, _ := ref["kind"].(string)
	embed, ok := c.res.s.FindEmbed(field, kind)
	if !ok {
		return nil, request.NotFound("No richtext on this page declares that embed.")
	}
	data, errs, err := c.validateEmbed(embed, bag(payload["form"]), nil)
	if err != nil {
		return nil, err
	}
	if len(errs) > 0 {
		return nil, request.Invalid(errs)
	}

	return map[string]any{"effects": actionspkg.NewEffects(), "data": data}, nil
}

// validateEmbed is one embed's data against its own fields, uploads held to what
// stored already holds; the data is trimmed here, the document around it is not.
func (c *endpointCtx) validateEmbed(embed *formsview.Embed, data map[string]any, stored []any) (map[string]any, formspkg.ValidationErrors, error) {
	fields := wire.IncludedList(c.ctx(), embed.FieldList())
	hostRules := c.panel.Services.HostRules()
	rules := c.bindUploads(formsview.CollectRules(c.ctx(), fields), fields, stored, hostRules)
	input := bag(formspkg.EmptyToNull(c.panel.trim(data)))

	if err := formsview.ApplyProtectedInput(c.ctx(), fields, input); err != nil {
		return nil, nil, err
	}
	return formspkg.Validate(c.ctx(), input, rules, formspkg.ValidateOptions{Attributes: formsview.CollectAttributes(c.ctx(), fields), HostRules: hostRules, Conditions: formsview.CollectInputConditions(fields)})
}

// bindEmbeds adds the embeds rule to every richtext with embeds: well-formed nodes at
// the root, unique ids, at most MaxEmbeds, data valid for its kind. The returned
// apply puts each checked document (data narrowed to declared keys) into the result.
func (c *endpointCtx) bindEmbeds(rules map[string][]string, children []any, records []any, hostRules map[string]formspkg.HostRule) func(map[string]any) map[string]any {
	fields := map[string]*formsview.RichtextField{}
	for key, field := range formsview.FieldsByKey(children, "") {
		if rt, ok := field.(*formsview.RichtextField); ok && len(rt.EmbedList()) > 0 {
			fields[key] = rt
			for _, valueKey := range c.valueKeys(field, key) {
				rules[valueKey] = append(rules[valueKey], embedsRule+":"+key)
			}
		}
	}
	cleaned := map[string]any{}
	if len(fields) > 0 {
		hostRules[embedsRule] = formspkg.HostRule{
			Message: "The :attribute field is invalid.",
			Check: func(_ formspkg.Context, value any, params []string, target string) (bool, string, error) {
				field := fields[first(params)]
				if field == nil {
					return true, "", nil
				}
				document, message, err := c.checkDocument(field, value, records)
				if err != nil || message != "" {
					return false, message, err
				}
				cleaned[target] = document

				return true, "", nil
			},
		}
	}

	return func(validated map[string]any) map[string]any {
		for key, document := range cleaned {
			if formspkg.DataHas(validated, key) {
				querydata.Set(validated, key, document)
			}
		}

		return validated
	}
}

func first(list []string) string {
	if len(list) == 0 {
		return ""
	}

	return list[0]
}

// valueKeys are a field's value keys: one per content locale when translatable.
func (c *endpointCtx) valueKeys(field formsview.Field, key string) []string {
	if !field.CoreState().IsTranslatable() {
		return []string{key}
	}
	out := []string{}
	for _, locale := range c.ctx().ContentLocales {
		out = append(out, key+"."+locale)
	}

	return out
}

func (c *endpointCtx) checkDocument(field *formsview.RichtextField, document any, records []any) (any, string, error) {
	ctx := c.ctx()
	found := embedNodes(document)
	if max := field.MaxEmbedCount(); max > 0 && len(found) > max {
		return nil, ctx.Trans("field.richtext.embed_errors.too_many", "max", strconv.Itoa(max)), nil
	}
	stored := storedEmbedData(records, field.FieldName())
	ids := map[string]bool{}
	for i, entry := range found {
		n := strconv.Itoa(i + 1)
		node := entry.node
		if !entry.atRoot || !wellFormed(node) {
			return nil, ctx.Trans("field.richtext.embed_errors.malformed", "n", n), nil
		}
		id := node["id"].(string)
		if ids[id] {
			return nil, ctx.Trans("field.richtext.embed_errors.duplicate_id", "n", n), nil
		}
		ids[id] = true
		embed := field.FindEmbed(node["kind"].(string))
		if embed == nil {
			continue
		}
		data, errs, err := c.validateEmbed(embed, bag(node["data"]), stored[embed.Kind()])
		if err != nil {
			return nil, "", err
		}
		if len(errs) > 0 {
			return nil, ctx.Trans("field.richtext.embed_errors.invalid", "label", embed.LabelText(), "n", n, "message", firstMessage(errs)), nil
		}
		node["data"] = data
	}

	return document, "", nil
}

func firstMessage(errs formspkg.ValidationErrors) string {
	for _, messages := range errs {
		if len(messages) > 0 {
			return messages[0]
		}
	}

	return ""
}

type embedEntry struct {
	node   map[string]any
	atRoot bool
}

func embedNodes(document any) []embedEntry {
	root := bag(bag(document)["root"])
	children, _ := root["children"].([]any)

	return walkEmbeds(children, true)
}

func walkEmbeds(children []any, atRoot bool) []embedEntry {
	out := []embedEntry{}
	for _, raw := range children {
		child, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if child["type"] == "embed" {
			out = append(out, embedEntry{node: child, atRoot: atRoot})
		}
		if nested, ok := child["children"].([]any); ok {
			out = append(out, walkEmbeds(nested, false)...)
		}
	}

	return out
}

func wellFormed(node map[string]any) bool {
	id, _ := node["id"].(string)
	kind, _ := node["kind"].(string)
	_, data := node["data"].(map[string]any)
	version, _ := node["version"].(float64)

	return id != "" && kind != "" && data && version == 1
}

// storedEmbedData is, per kind, the data of embeds the records store under field.
func storedEmbedData(records []any, field string) map[string][]any {
	out := map[string][]any{}
	for _, value := range valuesUnder(records, field) {
		for _, document := range documentsIn(value) {
			for _, entry := range embedNodes(document) {
				kind, _ := entry.node["kind"].(string)
				if data, ok := entry.node["data"].(map[string]any); ok && kind != "" {
					out[kind] = append(out[kind], data)
				}
			}
		}
	}

	return out
}

func documentsIn(value any) []any {
	switch v := value.(type) {
	case map[string]any:
		if _, ok := v["root"]; ok {
			return []any{v}
		}
		out := []any{}
		for _, child := range v {
			out = append(out, documentsIn(child)...)
		}

		return out
	case []any:
		out := []any{}
		for _, child := range v {
			out = append(out, documentsIn(child)...)
		}

		return out
	}

	return nil
}

// valuesUnder is every value stored under field at any depth (repeater rows, locales).
func valuesUnder(value any, field string) []any {
	out := []any{}
	switch v := value.(type) {
	case map[string]any:
		for key, child := range v {
			if key == field {
				out = append(out, child)
			} else {
				out = append(out, valuesUnder(child, field)...)
			}
		}
	case []any:
		for _, child := range v {
			out = append(out, valuesUnder(child, field)...)
		}
	}

	return out
}

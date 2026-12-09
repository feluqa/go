package actions

// Effects are client operations produced by a server action, in call order.
type Effects struct{ list []map[string]any }

func (*Effects) outcome() {}

// NewEffects starts an empty effect sequence.
func NewEffects() *Effects { return &Effects{list: []map[string]any{}} }

func (e *Effects) push(effect map[string]any) *Effects {
	e.list = append(e.list, effect)
	return e
}

// Notify displays a toast; error and warning use distinct styles.
func (e *Effects) Notify(message string, level ...string) *Effects {
	return e.push(map[string]any{"kind": "notify", "message": message, "level": firstOr(level, "success")})
}

// Redirect performs client-side navigation.
func (e *Effects) Redirect(href string) *Effects {
	return e.push(map[string]any{"kind": "redirect", "href": href})
}

// RefreshTable reloads a named table, or the enclosing tables when omitted.
func (e *Effects) RefreshTable(table ...string) *Effects {
	effect := map[string]any{"kind": "refreshTable"}
	if len(table) > 0 && table[0] != "" {
		effect["table"] = table[0]
	}
	return e.push(effect)
}

// ResetForm resets the nearest enclosing form or a named form.
func (e *Effects) ResetForm(form ...string) *Effects {
	effect := map[string]any{"kind": "resetForm"}
	if len(form) > 0 && form[0] != "" {
		effect["form"] = form[0]
	}
	return e.push(effect)
}

// CloseModal closes the modal that hosted the action.
func (e *Effects) CloseModal() *Effects { return e.push(map[string]any{"kind": "closeModal"}) }

// SetFormData replaces keys in the nearest form while leaving it dirty.
func (e *Effects) SetFormData(data map[string]any) *Effects {
	return e.push(map[string]any{"kind": "setFormData", "data": data})
}

// HaltModal displays an error in the open modal.
func (e *Effects) HaltModal(message string, level ...string) *Effects {
	return e.push(map[string]any{"kind": "haltModal", "message": message, "level": firstOr(level, "error")})
}

// CopyToClipboard copies text and displays it to the user.
func (e *Effects) CopyToClipboard(text string) *Effects {
	return e.push(map[string]any{"kind": "copyToClipboard", "text": text})
}

// List returns effects in the order they were added.
func (e *Effects) List() []map[string]any { return e.list }

// SchemaValue exposes the serializable effect list to the panel renderer.
func (e *Effects) SchemaValue() any { return e.list }

func firstOr(values []string, fallback string) string {
	if len(values) > 0 && values[0] != "" {
		return values[0]
	}
	return fallback
}

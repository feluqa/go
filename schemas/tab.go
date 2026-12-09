package schemas

// Tab is one serialized item in a tabbed layout.
type Tab struct {
	Name   string
	Label  string
	Body   any
	Icon   map[string]any
	Badge  *string
	Active bool
}

// SchemaValue returns the client wire object for this tab.
func (t Tab) SchemaValue() any {
	out := map[string]any{"label": t.Label, "body": t.Body}
	if t.Name != "" {
		out["name"] = t.Name
	}
	if t.Icon != nil {
		out["icon"] = t.Icon
	}
	if t.Badge != nil {
		out["badge"] = *t.Badge
	}
	if t.Active {
		out["active"] = true
	}
	return out
}

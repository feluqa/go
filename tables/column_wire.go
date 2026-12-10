package tables

// WireOptions builds the column metadata. The caller supplies its text
// resolver and materializes any nested nodes after adding request options.
func (c *ColumnCore[F]) WireOptions(text func(string) string) map[string]any {
	out := map[string]any{"name": c.name}
	setText := func(key, value string) {
		if value != "" {
			out[key] = value
		}
	}
	setText("label", text(c.label))
	setText("kind", c.kind)
	if sortable := c.sortable; sortable != nil {
		out["sortable"] = *sortable
	}
	if searchable := c.searchable; searchable != nil {
		out["searchable"] = *searchable
	}
	if colSearch := c.colSearch; colSearch != nil {
		out["columnSearchable"] = *colSearch
	}
	toggleable, hiddenDefault := c.toggleable, c.hiddenDefault
	if toggleable != nil {
		out["toggleable"] = *toggleable
		if hiddenDefault {
			out["hiddenByDefault"] = true
		}
	}
	setText("align", c.align)
	if icon := c.icon; icon != nil {
		out["icon"] = icon
	}
	setText("width", c.width)
	if c.sticky {
		out["sticky"] = true
	}
	if wrap := c.wrap; wrap != nil {
		out["wrap"] = *wrap
	}
	if noWrap := c.noWrap; noWrap != nil && *noWrap {
		out["noWrap"] = true
	}
	if lineClamp := c.lineClamp; lineClamp > 0 {
		out["lineClamp"] = lineClamp
	}
	setText("tooltip", text(c.tooltip))
	setText("description", text(c.description))
	for key, on := range map[string]bool{"emphasized": c.emphasized, "muted": c.muted, "uppercase": c.uppercase, "translatable": c.translatable} {
		if on {
			out[key] = true
		}
	}
	if copyable := c.copyable; copyable != nil {
		out["copyable"] = copyable
	}
	for k, v := range c.kindMeta {
		out[k] = v
	}
	for k, v := range c.affixes {
		out[k] = v
	}
	if c.kind == "group" {
		out["columns"] = c.group
	}
	if spec := c.export; spec != nil {
		exportSpec := map[string]any{}
		if spec.Label != "" {
			exportSpec["label"] = spec.Label
		}
		if spec.Disabled {
			exportSpec["on"] = false
		}
		out["export"] = exportSpec
	}
	return out
}

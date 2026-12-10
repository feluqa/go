package page

import (
	"slices"
)

var builtInKinds = []string{
	"boolean", "checkbox", "checkboxlist", "colorpicker", "date", "daterange", "datetime", "in", "keyvalue",
	"media", "number", "otp", "password", "radio", "relation", "repeater", "richtext", "select", "slider",
	"slug", "tags", "text", "textarea", "time", "togglebuttons", "upload",
}

// structuralKinds are the wire kinds that are not form fields.
var structuralKinds = []string{
	"action", "actionGroup", "aside", "badge", "chart", "collapsible", "displayAlert", "displayHtml",
	"displayImage", "displayKeyValue", "displayRichtext", "displayText", "displayValue", "divider",
	"dropdown", "flex", "form", "grid", "group", "icon", "list", "liveRegion", "localeSwitcher", "logo",
	"markdown", "mediaLibrary", "money", "navMenu", "notifications", "row", "section", "spacer", "stack",
	"stat", "table", "tabs", "unsavedIndicator", "userMenu",
}

// IsFieldKind is true for a wire kind that is a form field: built in, or any
// kind that is not a layout, display or widget kind (a Panel.Fields kind).
func IsFieldKind(kind string) bool {
	return slices.Contains(builtInKinds, kind) || !slices.Contains(structuralKinds, kind)
}

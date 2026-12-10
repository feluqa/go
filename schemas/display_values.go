package schemas

import (
	"go.feluqa.numerimondes.com/support"
)

// BooleanStyle overrides the icons and colors used to display a boolean value.
type BooleanStyle struct {
	TrueIcon, FalseIcon, TrueColor, FalseColor string
}

// Badge is one label and color selected by a stored value.
type Badge struct {
	Label string
	Color support.Color
}

// Badges maps stored values to their display badge.
type Badges map[string]Badge

// BadgeValues serializes the badge map used by display renderers.
func BadgeValues(badges Badges) map[string]any {
	colors := map[string]any{}
	labels := map[string]any{}
	for value, badge := range badges {
		if badge.Color != "" {
			colors[value] = string(badge.Color)
		}
		if badge.Label != "" {
			labels[value] = badge.Label
		}
	}
	if len(labels) == 0 {
		return map[string]any{"colors": colors}
	}
	return map[string]any{"colors": colors, "labels": labels}
}

// IconSpec is an icon with an optional color.
type IconSpec struct {
	Icon, Color string
}

// IconMap maps stored values to their display icons.
type IconMap map[string]IconSpec

// Wire serializes the icon map used by display renderers.
func (m IconMap) Wire() map[string]any {
	out := map[string]any{}
	for value, spec := range m {
		entry := map[string]any{"icon": spec.Icon}
		if spec.Color != "" {
			entry["color"] = spec.Color
		}
		out[value] = entry
	}
	return out
}

// BooleanValues serializes the optional per-value boolean style.
func BooleanValues(styles []BooleanStyle) map[string]any {
	meta := map[string]any{}
	if len(styles) == 0 {
		return meta
	}
	style := styles[0]
	if style.TrueIcon != "" {
		meta["trueIcon"] = style.TrueIcon
	}
	if style.FalseIcon != "" {
		meta["falseIcon"] = style.FalseIcon
	}
	if style.TrueColor != "" {
		meta["trueColor"] = style.TrueColor
	}
	if style.FalseColor != "" {
		meta["falseColor"] = style.FalseColor
	}
	return meta
}

package panel

import (
	"go.feluqa.numerimondes.com/forms"
	"go.feluqa.numerimondes.com/support"
	"go.feluqa.numerimondes.com/support/enum"
)

// EnumBadges are enum cases as badges keyed by the stored value.
func EnumBadges[E enum.Enum[E]]() Badges {
	out := Badges{}
	for _, c := range enum.Cases[E]() {
		out[enum.Value(c)] = Badge{Label: enum.Label(c), Color: support.Color(enum.Color(c))}
	}
	return out
}

func choicesWire(choices []forms.Choice) []any {
	out := make([]any, 0, len(choices))
	for _, choice := range choices {
		out = append(out, forms.ToWire(choice))
	}
	return out
}

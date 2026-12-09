package panel

import (
	"encoding/json"
	"fmt"
	"strconv"

	"go.feluqa.numerimondes.com/support"
	"go.feluqa.numerimondes.com/support/enum"
)

// Choice is one entry of a fixed option list. Values ship as strings, as form
// data and URL params are.
type Choice struct {
	Value       any
	Label       string
	Description string
	Disabled    bool
	Display     *ChoiceDisplay
}

// ChoiceDisplay is the rich rendering of a select option.
type ChoiceDisplay struct {
	Image, Subtitle, HTML string
}

// Opt is the short form of a Choice.
func Opt(value any, label string) Choice { return Choice{Value: value, Label: label} }

func (c Choice) wire() map[string]any {
	out := map[string]any{"value": phpString(c.Value), "label": c.Label}
	setIf(out, "description", c.Description)
	if c.Disabled {
		out["disabled"] = true
	}
	if c.Display != nil {
		display := map[string]any{}
		setIf(display, "image", c.Display.Image)
		setIf(display, "subtitle", c.Display.Subtitle)
		setIf(display, "html", c.Display.HTML)
		out["display"] = display
	}

	return out
}

func choicesWire(choices []Choice) []any {
	out := make([]any, 0, len(choices))
	for _, choice := range choices {
		out = append(out, choice.wire())
	}

	return out
}

// EnumChoices are E's cases as options: value, label, description.
func EnumChoices[E enum.Enum[E]]() []Choice {
	out := []Choice{}
	for _, c := range enum.Cases[E]() {
		out = append(out, Choice{Value: enum.Value(c), Label: enum.Label(c), Description: enum.Description(c)})
	}

	return out
}

// EnumBadges are E's cases as badges keyed by the stored value.
func EnumBadges[E enum.Enum[E]]() Badges {
	out := Badges{}
	for _, c := range enum.Cases[E]() {
		out[enum.Value(c)] = Badge{Label: enum.Label(c), Color: support.Color(enum.Color(c))}
	}

	return out
}

// phpString is PHP's (string) cast: true is "1", false is "", nil is "".
func phpString(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case bool:
		if v {
			return "1"
		}
		return ""
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case float32:
		return strconv.FormatFloat(float64(v), 'f', -1, 32)
	case fmt.Stringer:
		return v.String()
	}

	return fmt.Sprint(value)
}

// ToString is a form or row value as text, the way the wire compares values:
// true is "1", false and nil are "", numbers print without a trailing ".0".
func ToString(value any) string { return phpString(value) }

// RecordOf is a struct (a model) as a form record: its JSON fields by their JSON names.
func RecordOf(v any) (map[string]any, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	out := map[string]any{}

	return out, json.Unmarshal(raw, &out)
}

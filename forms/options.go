package forms

import (
	"encoding/json"

	"go.feluqa.numerimondes.com/support/enum"
	supportformat "go.feluqa.numerimondes.com/support/format"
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

func ToWire(c Choice) map[string]any {
	out := map[string]any{"value": supportformat.ToString(c.Value), "label": c.Label}
	if c.Description != "" {
		out["description"] = c.Description
	}
	if c.Disabled {
		out["disabled"] = true
	}
	if c.Display != nil {
		display := map[string]any{}
		if c.Display.Image != "" {
			display["image"] = c.Display.Image
		}
		if c.Display.Subtitle != "" {
			display["subtitle"] = c.Display.Subtitle
		}
		if c.Display.HTML != "" {
			display["html"] = c.Display.HTML
		}
		out["display"] = display
	}

	return out
}

// ChoicesWire serializes a list of choices for a form field.
func ChoicesWire(choices []Choice) []any {
	out := make([]any, 0, len(choices))
	for _, choice := range choices {
		out = append(out, ToWire(choice))
	}
	return out
}

// LookupOption serializes a choice for an async option lookup. An empty label
// falls back to the string value.
func LookupOption(c Choice, value string) map[string]any {
	label := c.Label
	if label == "" {
		label = value
	}
	out := map[string]any{"value": value, "label": label}
	if c.Display != nil {
		out["display"] = ToWire(c)["display"]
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

// RecordOf is a struct (a model) as a form record: its JSON fields by their JSON names.
func RecordOf(v any) (map[string]any, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	out := map[string]any{}

	return out, json.Unmarshal(raw, &out)
}

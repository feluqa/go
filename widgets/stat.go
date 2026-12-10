package widgets

import "fmt"

// StatResult contains a live stat value and optional refreshed details.
type StatResult struct {
	Value       any
	Description string
	Sparkline   []float64
}

// SplitStatResult extracts refreshed details from a StatResult value.
func SplitStatResult(value any) (any, map[string]any) {
	result, ok := value.(StatResult)
	if pointer, isPointer := value.(*StatResult); isPointer && pointer != nil {
		result, ok = *pointer, true
	}
	if !ok {
		return value, nil
	}
	fresh := map[string]any{}
	if result.Description != "" {
		fresh["description"] = result.Description
	}
	if len(result.Sparkline) > 0 {
		fresh["sparkline"] = result.Sparkline
	}
	return result.Value, fresh
}

// StatWire is a stat's request-independent wire contract: its resolved value
// plus the builder's static options. Fresh holds the details a StatResult
// refreshed over the static ones.
type StatWire struct {
	Label     string
	Value     any
	Fresh     map[string]any
	Options   map[string]any
	Tail      map[string]any
	Poll      int
	HasParams bool
}

// Validate rejects a stat whose URL would wrap Params controls.
func (w StatWire) Validate() error {
	if _, hasURL := w.Options["url"]; hasURL && w.HasParams {
		return fmt.Errorf("stat %q cannot combine URL with Params: its controls would sit inside the link", w.Label)
	}

	return nil
}

// Data answers the stat's data endpoint: the value plus description and
// sparkline, refreshed details over static options.
func (w StatWire) Data() map[string]any {
	out := map[string]any{"value": w.Value}
	for _, key := range []string{"description", "sparkline"} {
		if v, ok := w.Fresh[key]; ok {
			out[key] = v
		} else if v, ok := w.Options[key]; ok {
			out[key] = v
		}
	}

	return out
}

// WireOptions assembles the stat's wire options; call Validate first. The params
// themselves stay with the builder that owns them.
func (w StatWire) WireOptions() map[string]any {
	options := map[string]any{"label": w.Label, "value": w.Value}
	for _, key := range []string{"description", "descriptionColor", "trend", "delta", "color", "sparkline", "sparklineColor", "url"} {
		if v, ok := w.Fresh[key]; ok {
			options[key] = v
		} else if v, ok := w.Options[key]; ok {
			options[key] = v
		}
	}
	if _, ok := options["sparkline"]; ok {
		if v, ok := w.Options["sparklinePosition"]; ok {
			options["sparklinePosition"] = v
		}
	}
	if _, hasURL := w.Options["url"]; hasURL && w.Options["newTab"] == true {
		options["newTab"] = true
	}
	if w.Poll > 0 {
		options["poll"] = w.Poll
	}
	if w.Poll > 0 || w.HasParams {
		options["source"] = w.Label
	}
	for key, v := range w.Tail {
		options[key] = v
	}

	return options
}

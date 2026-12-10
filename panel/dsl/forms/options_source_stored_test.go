package forms

import "go.feluqa.numerimondes.com/panel/request"
import (
	"context"
	formspkg "go.feluqa.numerimondes.com/forms"
	"slices"
	"testing"
)

// sourceForm validates input against a form whose selects read From a
// source that knows only the live product ids 1 and 2.
func sourceForm(t *testing.T, locale string, record map[string]any, input map[string]any) formspkg.ValidationErrors {
	t.Helper()
	live := func(_ *request.Ctx, l formspkg.OptionLookup) ([]formspkg.Choice, error) {
		out := []formspkg.Choice{}
		for _, k := range l.Keys {
			if k == "1" || k == "2" {
				out = append(out, formspkg.Opt(k, "Product "+k))
			}
		}

		return out, nil
	}

	pick := NewSelect("product")
	many := NewSelect("products").Multiple()
	pick.CoreState().Source, many.CoreState().Source = live, live
	children := []any{pick, NewRepeater("rows").Fields(many)}
	ctx := request.NewCtx(context.Background())
	ctx.Locale = locale
	rules := CollectRules(ctx, children)
	hostRules := map[string]formspkg.HostRule{}
	BindSources(ctx, rules, children, []any{record}, hostRules)
	_, errs, err := formspkg.Validate(ctx, input, rules, formspkg.ValidateOptions{HostRules: hostRules})
	if err != nil {
		t.Fatal(err)
	}

	return errs
}

func TestAStoredChoiceTheSourceDroppedStillSaves(t *testing.T) {
	// 7 is archived out of the query, 9 deleted from the table: both stored.
	record := map[string]any{
		"product": 7,
		"rows":    []map[string]any{{"products": []any{1, 9}}, {"products": []int64{7}}},
	}
	errs := sourceForm(t, "en", record, map[string]any{
		"product": 7,
		// a row may contain a key stored by another row: the repeater's values count together.
		"rows": []any{map[string]any{"products": []any{9, 2}}, map[string]any{"products": []any{1, 7}}},
	})
	if len(errs) > 0 {
		t.Fatalf("stored keys were refused: %v", errs)
	}
}

func TestANewKeyTheSourceDoesNotReturnIsRefusedInThepanelLanguage(t *testing.T) {
	record := map[string]any{"product": 7, "rows": []any{map[string]any{"products": []any{9}}}}
	input := map[string]any{"product": 8, "rows": []any{map[string]any{"products": []any{9, 10}}}}
	errs := sourceForm(t, "uk", record, input)
	want := map[string]string{"product": "Вибране значення поля product недійсне.", "rows.0.products": "Вибране значення поля rows.0.products недійсне."}
	for key, msg := range want {
		if !slices.Contains(errs[key], msg) {
			t.Fatalf("errors = %v, want %q under %s", errs, msg, key)
		}
	}
	if errs := sourceForm(t, "en", nil, map[string]any{"product": 7}); !slices.Contains(errs["product"], "The selected product is invalid.") {
		t.Fatalf("with no record = %v", errs)
	}
}

package panel_test

import formsview "go.feluqa.numerimondes.com/panel/dsl/forms"
import pagebuilder "go.feluqa.numerimondes.com/panel/page"
import "go.feluqa.numerimondes.com/panel/request"
import (
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"

	formspkg "go.feluqa.numerimondes.com/forms"
)

func errorsOf(t *testing.T, data map[string]any, rules map[string][]string) formspkg.ValidationErrors {
	t.Helper()
	_, errs, err := formspkg.Validate(request.NewCtx(nil), data, rules, formspkg.ValidateOptions{})
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if errs == nil {
		return formspkg.ValidationErrors{}
	}

	return errs
}

func expectErrors(t *testing.T, got, want formspkg.ValidationErrors) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("errors:\n got %v\nwant %v", got, want)
	}
}

func TestPresentRejectsAMissingKeyEvenWithNullable(t *testing.T) {
	for _, rules := range [][]string{{"present"}, {"nullable", "present"}} {
		expectErrors(t, errorsOf(t, map[string]any{}, map[string][]string{"a": rules}),
			formspkg.ValidationErrors{"a": {"The a field must be present."}})
	}
}

func TestPresentAcceptsNullAndEmptyValues(t *testing.T) {
	for _, a := range []any{nil, "", []any{}, "value"} {
		validated, errs, err := formspkg.Validate(request.NewCtx(nil), map[string]any{"a": a}, map[string][]string{"a": {"present"}}, formspkg.ValidateOptions{})
		if err != nil || errs != nil || !reflect.DeepEqual(validated, map[string]any{"a": a}) {
			t.Fatalf("a=%v: validated %v errs %v err %v", a, validated, errs, err)
		}
	}
}

func TestPresentChecksNestedAndWildcardKeys(t *testing.T) {
	data := map[string]any{"rows": []any{map[string]any{"a": nil}, map[string]any{}}}
	expectErrors(t, errorsOf(t, data, map[string][]string{"rows.*.a": {"present"}}),
		formspkg.ValidationErrors{"rows.1.a": {"The rows.1.a field must be present."}})
	expectErrors(t, errorsOf(t, map[string]any{"row": map[string]any{"a": ""}}, map[string][]string{"row.a": {"present"}}), formspkg.ValidationErrors{})
	expectErrors(t, errorsOf(t, map[string]any{"row": map[string]any{}}, map[string][]string{"row.a": {"present"}}),
		formspkg.ValidationErrors{"row.a": {"The row.a field must be present."}})
}

func TestAbsentKeysSkipNonImplicitRules(t *testing.T) {
	expectErrors(t, errorsOf(t, map[string]any{}, map[string][]string{"a": {"string", "max:3"}}), formspkg.ValidationErrors{})
	expectErrors(t, errorsOf(t, map[string]any{"a": nil}, map[string][]string{"a": {"string"}}),
		formspkg.ValidationErrors{"a": {"The a field must be a string."}})
	expectErrors(t, errorsOf(t, map[string]any{"a": nil}, map[string][]string{"a": {"nullable", "string"}}), formspkg.ValidationErrors{})
}

func TestURLRefusesScriptSchemes(t *testing.T) {
	ok := func(value string, rule string) bool {
		return len(errorsOf(t, map[string]any{"a": value}, map[string][]string{"a": {rule}})) == 0
	}
	cases := []struct {
		value, rule string
		want        bool
	}{
		{"https://example.com/a?b=1", "url", true},
		{"ftp://files.example.com", "url", true},
		{"javascript://%0Aalert(1)", "url", false},
		{"JavaScript://x%0Aalert(1)", "url", false},
		{"vbscript://x", "url", false},
		{"example.com", "url", false},
		{"ftp://files.example.com", "url:http,https", false},
		{"HTTPS://example.com", "url:http,https", true},
	}
	for _, c := range cases {
		if ok(c.value, c.rule) != c.want {
			t.Errorf("%s %s: want %v", c.rule, c.value, c.want)
		}
	}
}

func TestImplicitFailureStopsTheKey(t *testing.T) {
	expectErrors(t, errorsOf(t, map[string]any{}, map[string][]string{"a": {"required", "min:3"}}),
		formspkg.ValidationErrors{"a": {"The a field is required."}})
	expectErrors(t, errorsOf(t, map[string]any{"a": "x"}, map[string][]string{"a": {"min:3", `regex:/^\d+$/`}}),
		formspkg.ValidationErrors{"a": {"The a field must be at least 3 characters.", "The a field format is invalid."}})
}

func TestSizeRulesReadTheDeclaredType(t *testing.T) {
	expectErrors(t, errorsOf(t, map[string]any{"n": "12"}, map[string][]string{"n": {"integer", "max:10"}}),
		formspkg.ValidationErrors{"n": {"The n field must not be greater than 10."}})
	expectErrors(t, errorsOf(t, map[string]any{"t": []any{"a", "b"}}, map[string][]string{"t": {"array", "max:1"}}),
		formspkg.ValidationErrors{"t": {"The t field must not have more than 1 items."}})
}

func TestWildcardsExpandAndValidatedKeepsDeclaredKeys(t *testing.T) {
	data := map[string]any{"rows": []any{map[string]any{"h": "x", "evil": 1.0}, map[string]any{"h": ""}}, "other": 1.0}
	expectErrors(t, errorsOf(t, data, map[string][]string{"rows": {"array"}, "rows.*.h": {"required"}}),
		formspkg.ValidationErrors{"rows.1.h": {"The rows.1.h field is required."}})
	validated, errs, err := formspkg.Validate(request.NewCtx(nil),
		map[string]any{"rows": []any{map[string]any{"h": "x", "evil": 1.0}}, "other": 1.0},
		map[string][]string{"rows.*.h": {"required"}}, formspkg.ValidateOptions{})
	want := map[string]any{"rows": []any{map[string]any{"h": "x"}}}
	if err != nil || errs != nil || !reflect.DeepEqual(validated, want) {
		t.Fatalf("validated %#v errs %v err %v", validated, errs, err)
	}
}

func TestCrossFieldRules(t *testing.T) {
	rules := map[string][]string{
		"company": {"required_if:type,company"},
		"b":       {"required_with:a"},
		"c":       {"same:a"},
		"a":       {"confirmed"},
	}
	expectErrors(t, errorsOf(t, map[string]any{"type": "company", "a": "x", "c": "y"}, rules), formspkg.ValidationErrors{
		"company": {"The company field is required when type is company."},
		"b":       {"The b field is required when a is present."},
		"c":       {"The c field must match a."},
		"a":       {"The a field confirmation does not match."},
	})
}

func TestUnknownRuleFailsClosed(t *testing.T) {
	ctx := request.NewCtx(nil)
	data := map[string]any{"a": "x"}
	rules := map[string][]string{"a": {"exists:users,id"}}
	if _, _, err := formspkg.Validate(ctx, data, rules, formspkg.ValidateOptions{}); err == nil || !strings.Contains(err.Error(), "not supported") {
		t.Fatalf("want a not-supported error, got %v", err)
	}
	host := map[string]formspkg.HostRule{"exists": {
		Check:   func(formspkg.Context, any, []string, string) (bool, string, error) { return false, "", nil },
		Message: "The selected :attribute is invalid.",
	}}
	_, errs, err := formspkg.Validate(ctx, data, rules, formspkg.ValidateOptions{HostRules: host})
	if err != nil {
		t.Fatal(err)
	}
	expectErrors(t, errs, formspkg.ValidationErrors{"a": {"The selected a is invalid."}})
}

func TestBadPatternFailsClosed(t *testing.T) {
	_, _, err := formspkg.Validate(request.NewCtx(nil), map[string]any{"a": "x"}, map[string][]string{"a": {"regex:/(/"}}, formspkg.ValidateOptions{})
	if err == nil {
		t.Fatal("a broken regex must be an error, not a pass")
	}
}

func TestLookaroundPatterns(t *testing.T) {
	rules := map[string][]string{"p": {`regex:/^(?=.*\d)(?=.*[a-z]).{6,}$/`}}
	expectErrors(t, errorsOf(t, map[string]any{"p": "abc123"}, rules), formspkg.ValidationErrors{})
	if len(errorsOf(t, map[string]any{"p": "abcdef"}, rules)) == 0 {
		t.Fatal("lookahead must reject a password without a digit")
	}
}

func TestDistinctOnAMultipleSelect(t *testing.T) {
	ctx := request.NewCtx(nil)
	s := pagebuilder.NewPageBuilder(ctx)
	rules := formsview.CollectRules(ctx, []any{s.Select("tags").Multiple().Rules("distinct")})
	if !slices.Contains(rules["tags.*"], "distinct") {
		t.Fatalf("tags.* rules: %v", rules["tags.*"])
	}
	expectErrors(t, errorsOf(t, map[string]any{"tags": []any{"php", "go"}}, rules), formspkg.ValidationErrors{})
	errs := errorsOf(t, map[string]any{"tags": []any{"php", "php"}}, rules)
	keys := []string{}
	for k := range errs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if !reflect.DeepEqual(keys, []string{"tags.0", "tags.1"}) {
		t.Fatalf("keys %v", keys)
	}
}

func TestDistinctLooseStrictAndIgnoreCase(t *testing.T) {
	if len(errorsOf(t, map[string]any{"ids": []any{1.0, "1"}}, map[string][]string{"ids.*": {"distinct"}})) == 0 {
		t.Fatal("loose distinct must reject 1 and \"1\"")
	}
	expectErrors(t, errorsOf(t, map[string]any{"ids": []any{1.0, "1"}}, map[string][]string{"ids.*": {"distinct:strict"}}), formspkg.ValidationErrors{})
	if len(errorsOf(t, map[string]any{"t": []any{"A", "a"}}, map[string][]string{"t.*": {"distinct:ignore_case"}})) == 0 {
		t.Fatal("ignore_case must normalize case")
	}
}

func TestCollectRulesKeys(t *testing.T) {
	ctx := request.NewCtx(nil)
	ctx.ContentLocales = []string{"en", "uk"}
	s := pagebuilder.NewPageBuilder(ctx)
	rules := formsview.CollectRules(ctx, []any{
		s.Section(s.Text("title").Required().Translatable()).Title("x"),
		s.Select("tags").Multiple().Rules("required|in:a,b"),
		s.Repeater("rows").Set("fields", []any{s.Text("h").Required()}),
		s.Number("n"),
	})
	want := map[string][]string{
		"title": {"nullable", "array"}, "title.en": {"required"}, "title.uk": {"nullable"},
		"tags": {"array", "required"}, "tags.*": {"in:a,b"},
		"rows": {"nullable"}, "rows.*.h": {"required"}, "n": {"nullable"},
	}
	if !reflect.DeepEqual(rules, want) {
		t.Fatalf("rules:\n got %v\nwant %v", rules, want)
	}
}

func TestFieldLabelsReachMessages(t *testing.T) {
	ctx := request.NewCtx(nil)
	s := pagebuilder.NewPageBuilder(ctx)
	nodes := []any{s.Text("title").Label("Post title").Required()}
	_, errs, err := formspkg.Validate(ctx, map[string]any{}, formsview.CollectRules(ctx, nodes),
		formspkg.ValidateOptions{Attributes: formsview.CollectAttributes(ctx, nodes)})
	if err != nil {
		t.Fatal(err)
	}
	expectErrors(t, errs, formspkg.ValidationErrors{"title": {"The Post title field is required."}})
}

// A translatable field's own key (its locale map, in a repeater row too)
// names the field by its label, not "rows.0.title".
func TestATranslatableFieldsOwnErrorUsesItsLabel(t *testing.T) {
	ctx := request.NewCtx(nil)
	ctx.ContentLocales = []string{"en", "uk"}
	s := pagebuilder.NewPageBuilder(ctx)
	nodes := []any{
		s.Text("title").Label("Title").Translatable(),
		s.Repeater("rows").Fields(s.Text("caption").Label("Caption").Translatable()),
	}
	input := map[string]any{"title": "plain", "rows": []any{map[string]any{"caption": "plain"}}}
	_, errs, err := formspkg.Validate(ctx, input, formsview.CollectRules(ctx, nodes),
		formspkg.ValidateOptions{Attributes: formsview.CollectAttributes(ctx, nodes)})
	if err != nil {
		t.Fatal(err)
	}
	for key, label := range map[string]string{"title": "Title", "rows.0.caption": "Caption"} {
		if len(errs[key]) == 0 || !strings.Contains(errs[key][0], "The "+label+" field") {
			t.Errorf("%s: %v", key, errs)
		}
	}
}

func TestSometimesAndBail(t *testing.T) {
	validated, errs, err := formspkg.Validate(request.NewCtx(nil), map[string]any{}, map[string][]string{"name": {"sometimes", "required", "string"}}, formspkg.ValidateOptions{})
	if err != nil || errs != nil || len(validated) != 0 {
		t.Fatalf("validated %v errs %v err %v", validated, errs, err)
	}
	failed := errorsOf(t, map[string]any{"name": 5.0}, map[string][]string{"name": {"bail", "string", "min:3"}})
	if len(failed["name"]) != 1 {
		t.Fatalf("bail: %v", failed)
	}
}

func TestDateRefusesImpossibleDays(t *testing.T) {
	cases := map[string]bool{"2024-02-30": false, "2024-02-29": true, "2024-02-29 10:00:00": true}
	for value, want := range cases {
		got := len(errorsOf(t, map[string]any{"d": value}, map[string][]string{"d": {"date"}})) == 0
		if got != want {
			t.Errorf("%s: want %v", value, want)
		}
	}
}

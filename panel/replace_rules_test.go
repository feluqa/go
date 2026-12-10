package panel_test

import (
	actionspkg "go.feluqa.numerimondes.com/actions"
	formspkg "go.feluqa.numerimondes.com/forms"
	"slices"
	"testing"

	panelpkg "go.feluqa.numerimondes.com/panel"
	testkit "go.feluqa.numerimondes.com/testkit"
)

// swapRequired turns required into required_if:kind,company.
func swapRequired(rules []string) []string {
	return slices.Replace(rules, slices.Index(rules, "required"), slices.Index(rules, "required")+1, "required_if:kind,company")
}

// A rule swapped with ReplaceRules is the one the form validates with: the
// company name is required only while "company" is picked.
func TestReplaceRulesChangesWhatTheFormValidates(t *testing.T) {
	panel := &panelpkg.Panel{Prefix: "/panel", AllowGuests: true, Pages: []*panelpkg.Page{{
		Path: "client", Title: "Client",
		View: func(s *panelpkg.PageBuilder, _ *panelpkg.PageCtx) (panelpkg.Node, error) {
			name := panelpkg.ReplaceRules(s.Text("company_name").Required().Rules("max:5"), swapRequired)

			return s.Form("client",
				s.Select("kind").Options(formspkg.Opt("person", "Person"), formspkg.Opt("company", "Company")),
				name,
				s.Action("save").Handle(func(*panelpkg.ActionCtx) (actionspkg.Outcome, error) {
					return actionspkg.NewEffects().Notify("saved"), nil
				}, actionspkg.NeedForm),
			), nil
		},
	}}}
	page := testkit.New(t, install(t, panel).Client, "/panel").Page("client")

	page.Form("client").Fill(testkit.Bag{"kind": "person", "company_name": ""}).CallAction("save").AssertHasNoErrors().AssertNotified("saved")
	page.Form("client").Fill(testkit.Bag{"kind": "company", "company_name": ""}).CallAction("save").AssertHasErrors("company_name")
	// The other rules stay.
	page.Form("client").Fill(testkit.Bag{"kind": "person", "company_name": "too long"}).CallAction("save").AssertHasErrors("company_name")
}

func TestReplaceRulesReachesPerLocaleRules(t *testing.T) {
	s := panelpkg.NewPageBuilder(panelpkg.NewCtx(nil))
	field := panelpkg.ReplaceRules(s.Text("title").Translatable().Required().RulesForLocale("uk", "required"), swapRequired).(*panelpkg.TextField)
	if got := field.RulesByLocale()["uk"]; !slices.Equal(got, []string{"required_if:kind,company"}) {
		t.Fatalf("uk rules = %v", got)
	}
	if slices.Contains(field.RuleList(), "required") {
		t.Fatalf("rules = %v", field.RuleList())
	}
}

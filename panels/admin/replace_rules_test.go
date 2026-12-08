package admin_test

import (
	"slices"
	"testing"

	"go.feluqa.numerimondes.com/panels/admin"
	"go.feluqa.numerimondes.com/panels/admin/admintest"
)

// swapRequired turns required into required_if:kind,company.
func swapRequired(rules []string) []string {
	return slices.Replace(rules, slices.Index(rules, "required"), slices.Index(rules, "required")+1, "required_if:kind,company")
}

// A rule swapped with ReplaceRules is the one the form validates with: the
// company name is required only while "company" is picked.
func TestReplaceRulesChangesWhatTheFormValidates(t *testing.T) {
	panel := &admin.Panel{Prefix: "/admin", AllowGuests: true, Pages: []*admin.Page{{
		Path: "client", Title: "Client",
		View: func(s *admin.S, _ *admin.PageCtx) (admin.Node, error) {
			name := admin.ReplaceRules(s.Text("company_name").Required().Rules("max:5"), swapRequired)

			return s.Form("client",
				s.Select("kind").Options(admin.Opt("person", "Person"), admin.Opt("company", "Company")),
				name,
				s.Action("save").Handle(func(*admin.ActionCtx) (admin.Outcome, error) {
					return admin.NewEffects().Notify("saved"), nil
				}, admin.NeedForm),
			), nil
		},
	}}}
	page := admintest.New(t, install(t, panel).Client, "/admin").Page("client")

	page.Form("client").Fill(admintest.Bag{"kind": "person", "company_name": ""}).CallAction("save").AssertHasNoErrors().AssertNotified("saved")
	page.Form("client").Fill(admintest.Bag{"kind": "company", "company_name": ""}).CallAction("save").AssertHasErrors("company_name")
	// The other rules stay.
	page.Form("client").Fill(admintest.Bag{"kind": "person", "company_name": "too long"}).CallAction("save").AssertHasErrors("company_name")
}

func TestReplaceRulesReachesPerLocaleRules(t *testing.T) {
	s := admin.NewS(admin.NewCtx(nil))
	field := admin.ReplaceRules(s.Text("title").Translatable().Required().RulesForLocale("uk", "required"), swapRequired).(*admin.TextField)
	if got := field.LocaleRules()["uk"]; !slices.Equal(got, []string{"required_if:kind,company"}) {
		t.Fatalf("uk rules = %v", got)
	}
	if slices.Contains(field.RuleList(), "required") {
		t.Fatalf("rules = %v", field.RuleList())
	}
}

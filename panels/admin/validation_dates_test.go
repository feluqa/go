package admin_test

import (
	"testing"
	"time"

	"go.feluqa.numerimondes.com/panels/admin"
	"go.feluqa.numerimondes.com/panels/admin/admintest"
)

func datesPanel(fields func(s *admin.S) []admin.Node) *admin.Panel {
	handle := func(*admin.ActionCtx) (admin.Outcome, error) { return admin.NewEffects().Notify("done"), nil }

	return &admin.Panel{Prefix: "/admin", AllowGuests: true, Pages: []*admin.Page{{
		Path: "event", Title: "Event",
		View: func(s *admin.S, _ *admin.PageCtx) (admin.Node, error) {
			children := append(fields(s), s.Action("save").Handle(handle, admin.NeedForm))

			return s.ActionGroup("More", s.Action("schedule").Modal("Schedule", s.Form("event", children...))), nil
		},
	}}}
}

// A modal form's action in an action group runs the form's rules: an empty
// Required datetime is refused, and a date has to come after another field.
func TestDateRulesCompareWithADateOrAnotherField(t *testing.T) {
	panel := datesPanel(func(s *admin.S) []admin.Node {
		return []admin.Node{
			s.Datetime("starts_at").Required().Rules("after:2026-01-01"),
			s.Datetime("ends_at").Rules("after:starts_at"),
			s.Date("deadline").Rules("before_or_equal:2026-12-31"),
		}
	})
	page := admintest.New(t, install(t, panel).Client, "/admin").Page("event").AssertOK()
	open := func(data admintest.Bag) *admintest.Result {
		return page.OpenAction("schedule").Fill(data).CallAction("save")
	}

	open(admintest.Bag{"starts_at": nil}).AssertHasErrors("starts_at")
	open(admintest.Bag{"starts_at": "2025-06-01T10:00:00Z"}).
		AssertError("starts_at", "The starts at field must be a date after 2026-01-01.")
	open(admintest.Bag{"starts_at": "2026-06-01T10:00:00Z", "ends_at": "2026-06-01T09:00:00Z"}).
		AssertError("ends_at", "The ends at field must be a date after starts at.")
	open(admintest.Bag{"starts_at": "2026-06-01T10:00:00Z", "deadline": "2027-01-01"}).AssertHasErrors("deadline")
	open(admintest.Bag{"starts_at": "2026-06-01T10:00:00Z", "ends_at": "2026-06-01T11:00:00Z", "deadline": "2026-12-31"}).
		AssertNotified("done")
}

// "today" and "now" read the app timezone, as Carbon does.
func TestDateRulesReadTodayInTheAppTimezone(t *testing.T) {
	panel := datesPanel(func(s *admin.S) []admin.Node {
		return []admin.Node{s.Date("day").Rules("after_or_equal:today")}
	})
	page := admintest.New(t, install(t, panel).Client, "/admin").Page("event")
	today := time.Now().UTC().Format("2006-01-02")
	yesterday := time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02")

	page.OpenAction("schedule").Fill(admintest.Bag{"day": today}).CallAction("save").AssertNotified("done")
	page.OpenAction("schedule").Fill(admintest.Bag{"day": yesterday}).CallAction("save").
		AssertError("day", "The day field must be a date after or equal to today.")
}

// A rule the validator can't run fails the page when it renders, not on submit.
func TestARuleTheValidatorCannotRunFailsThePageRender(t *testing.T) {
	for _, rule := range []string{"date_format:Y-m-d|starts_with:x|shout", "date_format:Q", `date_format:Y\TH`, "after:next monday", "regex:/[a-z/"} {
		panel := datesPanel(func(s *admin.S) []admin.Node {
			return []admin.Node{s.Text("title").Rules(rule)}
		})
		admintest.New(t, install(t, panel).Client, "/admin").Page("event").AssertStatus(500)
	}
	panel := datesPanel(func(s *admin.S) []admin.Node {
		return []admin.Node{s.Text("code").Rules("shout")}
	})
	panel.HostRules = map[string]admin.HostRule{"shout": {Check: func(*admin.Ctx, any, []string, string) (bool, string, error) { return true, "", nil }}}
	admintest.New(t, install(t, panel).Client, "/admin").Page("event").AssertOK()
}

// date_format is Laravel's: the value formats back to itself.
func TestDateFormatMatchesTheValueExactly(t *testing.T) {
	panel := datesPanel(func(s *admin.S) []admin.Node {
		return []admin.Node{s.Time("at").Rules("date_format:H:i")}
	})
	page := admintest.New(t, install(t, panel).Client, "/admin").Page("event").AssertOK()

	page.OpenAction("schedule").Fill(admintest.Bag{"at": "09:15"}).CallAction("save").AssertNotified("done")
	page.OpenAction("schedule").Fill(admintest.Bag{"at": "9:15"}).CallAction("save").
		AssertError("at", "The at field must match the format H:i.")
	page.OpenAction("schedule").Fill(admintest.Bag{"at": "25:00"}).CallAction("save").AssertHasErrors("at")
}

package panel_test

import actionview "go.feluqa.numerimondes.com/panel/dsl/actions"
import pagebuilder "go.feluqa.numerimondes.com/panel/page"
import "go.feluqa.numerimondes.com/panel/dsl/wire"
import (
	actionspkg "go.feluqa.numerimondes.com/actions"
	formspkg "go.feluqa.numerimondes.com/forms"
	"testing"
	"time"

	panelpkg "go.feluqa.numerimondes.com/panel"
	testkit "go.feluqa.numerimondes.com/testkit"
)

func datesPanel(fields func(s *pagebuilder.PageBuilder) []wire.Node) *panelpkg.Panel {
	handle := func(*actionview.ActionCtx) (actionspkg.Outcome, error) {
		return actionspkg.NewEffects().Notify("done"), nil
	}

	return &panelpkg.Panel{Prefix: "/panel", AllowGuests: true, Pages: []*pagebuilder.Page{{
		Path: "event", Title: "Event",
		View: func(s *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx) (wire.Node, error) {
			children := append(fields(s), s.Action("save").Handle(handle, actionspkg.NeedForm))

			return s.ActionGroup("More", s.Action("schedule").Modal("Schedule", s.Form("event", children...))), nil
		},
	}}}
}

// A modal form's action in an action group runs the form's rules: an empty
// Required datetime is refused, and a date has to come after another field.
func TestDateRulesCompareWithADateOrAnotherField(t *testing.T) {
	panel := datesPanel(func(s *pagebuilder.PageBuilder) []wire.Node {
		return []wire.Node{
			s.Datetime("starts_at").Required().Rules("after:2026-01-01"),
			s.Datetime("ends_at").Rules("after:starts_at"),
			s.Date("deadline").Rules("before_or_equal:2026-12-31"),
		}
	})
	page := testkit.New(t, install(t, panel).Client, "/panel").Page("event").AssertOK()
	open := func(data testkit.Bag) *testkit.Result {
		return page.OpenAction("schedule").Fill(data).CallAction("save")
	}

	open(testkit.Bag{"starts_at": nil}).AssertHasErrors("starts_at")
	open(testkit.Bag{"starts_at": "2025-06-01T10:00:00Z"}).
		AssertError("starts_at", "The starts at field must be a date after 2026-01-01.")
	open(testkit.Bag{"starts_at": "2026-06-01T10:00:00Z", "ends_at": "2026-06-01T09:00:00Z"}).
		AssertError("ends_at", "The ends at field must be a date after starts at.")
	open(testkit.Bag{"starts_at": "2026-06-01T10:00:00Z", "deadline": "2027-01-01"}).AssertHasErrors("deadline")
	open(testkit.Bag{"starts_at": "2026-06-01T10:00:00Z", "ends_at": "2026-06-01T11:00:00Z", "deadline": "2026-12-31"}).
		AssertNotified("done")
}

// "today" and "now" read the app timezone, as Carbon does.
func TestDateRulesReadTodayInTheAppTimezone(t *testing.T) {
	panel := datesPanel(func(s *pagebuilder.PageBuilder) []wire.Node {
		return []wire.Node{s.Date("day").Rules("after_or_equal:today")}
	})
	page := testkit.New(t, install(t, panel).Client, "/panel").Page("event")
	today := time.Now().UTC().Format("2006-01-02")
	yesterday := time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02")

	page.OpenAction("schedule").Fill(testkit.Bag{"day": today}).CallAction("save").AssertNotified("done")
	page.OpenAction("schedule").Fill(testkit.Bag{"day": yesterday}).CallAction("save").
		AssertError("day", "The day field must be a date after or equal to today.")
}

// A rule the validator can't run fails the page when it renders, not on submit.
func TestARuleTheValidatorCannotRunFailsThePageRender(t *testing.T) {
	for _, rule := range []string{"date_format:Y-m-d|starts_with:x|shout", "date_format:Q", `date_format:Y\TH`, "after:next monday", "regex:/[a-z/"} {
		panel := datesPanel(func(s *pagebuilder.PageBuilder) []wire.Node {
			return []wire.Node{s.Text("title").Rules(rule)}
		})
		testkit.New(t, install(t, panel).Client, "/panel").Page("event").AssertStatus(500)
	}
	panel := datesPanel(func(s *pagebuilder.PageBuilder) []wire.Node {
		return []wire.Node{s.Text("code").Rules("shout")}
	})
	panel.HostRules = map[string]formspkg.HostRule{"shout": {Check: func(formspkg.Context, any, []string, string) (bool, string, error) { return true, "", nil }}}
	testkit.New(t, install(t, panel).Client, "/panel").Page("event").AssertOK()
}

// date_format is Laravel's: the value formats back to itself.
func TestDateFormatMatchesTheValueExactly(t *testing.T) {
	panel := datesPanel(func(s *pagebuilder.PageBuilder) []wire.Node {
		return []wire.Node{s.Time("at").Rules("date_format:H:i")}
	})
	page := testkit.New(t, install(t, panel).Client, "/panel").Page("event").AssertOK()

	page.OpenAction("schedule").Fill(testkit.Bag{"at": "09:15"}).CallAction("save").AssertNotified("done")
	page.OpenAction("schedule").Fill(testkit.Bag{"at": "9:15"}).CallAction("save").
		AssertError("at", "The at field must match the format H:i.")
	page.OpenAction("schedule").Fill(testkit.Bag{"at": "25:00"}).CallAction("save").AssertHasErrors("at")
}

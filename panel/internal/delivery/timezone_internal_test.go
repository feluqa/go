package delivery

import formsview "go.feluqa.numerimondes.com/panel/dsl/forms"
import pagebuilder "go.feluqa.numerimondes.com/panel/page"
import "go.feluqa.numerimondes.com/panel/request"
import (
	formspkg "go.feluqa.numerimondes.com/forms"
	"testing"
	"time"
)

// A table cell and the form of the same record name one instant: the cell in
// the app timezone, the form as a UTC instant the browser shows in its own.
func TestADatetimeReadsAsOneInstantInTheTableAndTheForm(t *testing.T) {
	kyiv, err := time.LoadLocation("Europe/Kyiv")
	if err != nil {
		t.Skip(err)
	}
	ctx := &request.Ctx{Timezone: kyiv}
	s := &pagebuilder.PageBuilder{}
	children := []any{s.Datetime("at"), s.Date("day")}
	for _, stored := range []any{
		time.Date(2026, 12, 3, 8, 12, 0, 0, time.UTC),
		"2026-12-03T08:12:00Z",
		"2026-12-03T08:12:00.000000Z",
		"2026-12-03 10:12:00",
		"2026-12-03T10:12:00+02:00",
	} {
		if got := ctx.ApplyKindFormat("datetime", nil, stored); got != "2026-12-03 10:12:00" {
			t.Errorf("cell of %v = %v, want the Kyiv wall clock", stored, got)
		}
		record := formsview.RecordData(ctx, map[string]any{"at": stored, "day": stored}, children)
		if record["at"] != "2026-12-03T08:12:00Z" {
			t.Errorf("form value of %v = %v, want the UTC instant", stored, record["at"])
		}
		if record["day"] != "2026-12-03" {
			t.Errorf("date of %v = %v", stored, record["day"])
		}
	}
	// Saved back: the instant the browser submits is the same wall clock again.
	saved := normalizeDatetimeInput(ctx, map[string]any{"at": "2026-12-03T08:12:00Z"}, children)
	if got := saved["at"]; got != "2026-12-03 10:12:00" {
		t.Errorf("saved = %v", got)
	}
}

// An editable cell's date rule may name another column: render can't see the
// row, so it checks the rule's name only.
func TestAnEditableCellsDateRuleMayNameAnotherColumn(t *testing.T) {
	ctx := request.NewCtx(nil)
	ctx.HostRules = formspkg.DatabaseHostRules
	if err := formsview.CheckColumnRules(ctx, "ends_at", []string{"nullable", "after:starts_at"}); err != nil {
		t.Errorf("after another column: %v", err)
	}
	if err := formsview.CheckColumnRules(ctx, "ends_at", []string{"shout"}); err == nil {
		t.Error("an unknown rule passed")
	}
}

package panel_test

import tableview "go.feluqa.numerimondes.com/panel/dsl/tables"
import pagebuilder "go.feluqa.numerimondes.com/panel/page"
import "go.feluqa.numerimondes.com/panel/dsl/wire"
import "go.feluqa.numerimondes.com/panel/request"
import (
	"context"
	actionspkg "go.feluqa.numerimondes.com/actions"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/laraveltest"

	querydata "go.feluqa.numerimondes.com/data"
	panelpkg "go.feluqa.numerimondes.com/panel"
	tables "go.feluqa.numerimondes.com/tables"
	testkit "go.feluqa.numerimondes.com/testkit"
)

func zonedPanel() *panelpkg.Panel {
	return &panelpkg.Panel{Prefix: "/panel", AllowGuests: true, Pages: []*pagebuilder.Page{{
		Path: "event", Title: "Event",
		View: func(s *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx) (wire.Node, error) {
			return s.Form("event", s.Datetime("at")).Record(map[string]any{"at": "2026-12-03 10:12:00"}), nil
		},
	}}}
}

// A panel has no zone of its own: it reads APP_TIMEZONE, as Laravel's
// app.timezone, and shares it so the client shows datetimes in that zone.
func TestAPanelTakesTheAppTimezoneFromAPPTIMEZONE(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Packages:   []laravel.Package{panelpkg.New(zonedPanel())},
		Middleware: func(m *laravel.Middleware, _ *config.Config) { m.Web.Append(inertia.Middleware{}) },
	}, laraveltest.Env(map[string]string{"SESSION_DRIVER": "memory", "INERTIA_SSR": "false", "APP_TIMEZONE": "Europe/Kyiv"}))

	page := testkit.New(t, client.Client, "/panel").Page("event").AssertFieldValue("at", "2026-12-03T08:12:00Z")
	if zone := sharedTimezone(page); zone != "Europe/Kyiv" {
		t.Fatalf("feluqa.timezone = %v, want Europe/Kyiv", zone)
	}

	page = testkit.New(t, install(t, zonedPanel()).Client, "/panel").Page("event").AssertFieldValue("at", "2026-12-03T10:12:00Z")
	if zone := sharedTimezone(page); zone != "UTC" {
		t.Fatalf("feluqa.timezone without APP_TIMEZONE = %v, want UTC", zone)
	}
}

func sharedTimezone(page *testkit.Page) any {
	body, _ := page.Response().JSON.(map[string]any)
	props, _ := body["props"].(map[string]any)
	feluqa, _ := props["feluqa"].(map[string]any)

	return feluqa["timezone"]
}

// A zone name that isn't one stops the app at start.
func TestAnUnknownAPPTIMEZONEStopsTheStart(t *testing.T) {
	_, err := laravel.New(laravel.Options{
		Config:   laraveltest.Config(),
		Env:      config.NewEnv(map[string]string{"APP_TIMEZONE": "Mars/Base"}),
		Packages: []laravel.Package{panelpkg.New(zonedPanel())},
	})
	if err == nil {
		t.Fatal("the app started with APP_TIMEZONE=Mars/Base")
	}
}

// fixedRows is a QueryDriver over a fixed list of rows.
type fixedRows []tables.Row

func (d fixedRows) Where(q any, _ querydata.Clause) (any, error)                 { return q, nil }
func (d fixedRows) SearchAny(q any, _ []querydata.Target, _ string) (any, error) { return q, nil }
func (d fixedRows) OrderBy(q any, _ querydata.Target, _ string) (any, error)     { return q, nil }
func (d fixedRows) Count(context.Context, any) (int, error)                      { return len(d), nil }
func (d fixedRows) Update(context.Context, any, any, map[string]any) error       { return nil }
func (d fixedRows) Aggregate(context.Context, any, string, querydata.Target) (any, error) {
	return nil, nil
}
func (d fixedRows) KeyName() string { return "id" }
func (d fixedRows) Rows(_ context.Context, _ any, w querydata.Window) ([]tables.Row, error) {
	if w.Offset >= len(d) {
		return nil, nil
	}

	return d[w.Offset:], nil
}

// An export is read by a person: its times and its file's date are in the
// app's zone, as the table shows them.
func TestAnExportShowsTimesInTheAppTimezone(t *testing.T) {
	at := time.Date(2026, 12, 9, 22, 30, 0, 0, time.UTC)
	panel := &panelpkg.Panel{Prefix: "/panel", AllowGuests: true, Pages: []*pagebuilder.Page{{
		Path: "events", Title: "Events",
		View: func(s *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx) (wire.Node, error) {
			return s.Table("events").Driver(fixedRows{{"id": 1, "at": at}}).
				Query(func(*request.Ctx) (any, error) { return nil, nil }).
				Columns(tableview.Col("at").Label("At")).
				HeaderActions(s.ExportAction(actionspkg.ExportOpts{})), nil
		},
	}}}
	client := laraveltest.New(t, laravel.Options{
		Packages:   []laravel.Package{panelpkg.New(panel)},
		Middleware: func(m *laravel.Middleware, _ *config.Config) { m.Web.Append(inertia.Middleware{}) },
	}, laraveltest.Env(map[string]string{"SESSION_DRIVER": "memory", "INERTIA_SSR": "false", "APP_TIMEZONE": "Europe/Kyiv"}))
	client.TravelTo(at)

	res := client.Get("/panel/events/tables/events/export/export?format=csv").AssertOK()
	if body := res.Body; !strings.Contains(body, "2026-12-10T00:30:00+02:00") {
		t.Errorf("export = %q, want the time in Europe/Kyiv", body)
	}
	if got := res.Header.Get("Content-Disposition"); !strings.Contains(got, "events-2026-12-10.csv") {
		t.Errorf("Content-Disposition = %q, want the Kyiv date", got)
	}
}

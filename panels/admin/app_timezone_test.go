package admin_test

import (
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/laraveltest"

	"go.feluqa.numerimondes.com/panels/admin"
	"go.feluqa.numerimondes.com/panels/admin/admintest"
)

func zonedPanel() *admin.Panel {
	return &admin.Panel{Prefix: "/admin", AllowGuests: true, Pages: []*admin.Page{{
		Path: "event", Title: "Event",
		View: func(s *admin.S, _ *admin.PageCtx) (admin.Node, error) {
			return s.Form("event", s.Datetime("at")).Record(map[string]any{"at": "2026-12-03 10:12:00"}), nil
		},
	}}}
}

// A panel has no zone of its own: it reads APP_TIMEZONE, as Laravel's
// app.timezone, and shares it so the client shows datetimes in that zone.
func TestAPanelTakesTheAppTimezoneFromAPPTIMEZONE(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Packages:   []laravel.Package{admin.New(zonedPanel())},
		Middleware: func(m *laravel.Middleware, _ *config.Config) { m.Web.Append(inertia.Middleware{}) },
	}, laraveltest.Env(map[string]string{"SESSION_DRIVER": "memory", "INERTIA_SSR": "false", "APP_TIMEZONE": "Europe/Kyiv"}))

	page := admintest.New(t, client.Client, "/admin").Page("event").AssertFieldValue("at", "2026-12-03T08:12:00Z")
	if zone := sharedTimezone(page); zone != "Europe/Kyiv" {
		t.Fatalf("feluqa.timezone = %v, want Europe/Kyiv", zone)
	}

	page = admintest.New(t, install(t, zonedPanel()).Client, "/admin").Page("event").AssertFieldValue("at", "2026-12-03T10:12:00Z")
	if zone := sharedTimezone(page); zone != "UTC" {
		t.Fatalf("feluqa.timezone without APP_TIMEZONE = %v, want UTC", zone)
	}
}

func sharedTimezone(page *admintest.Page) any {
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
		Packages: []laravel.Package{admin.New(zonedPanel())},
	})
	if err == nil {
		t.Fatal("the app started with APP_TIMEZONE=Mars/Base")
	}
}

// fixedRows is a QueryDriver over a fixed list of rows.
type fixedRows []admin.Row

func (d fixedRows) Where(q any, _ admin.Clause) (any, error)                 { return q, nil }
func (d fixedRows) SearchAny(q any, _ []admin.Target, _ string) (any, error) { return q, nil }
func (d fixedRows) OrderBy(q any, _ admin.Target, _ string) (any, error)     { return q, nil }
func (d fixedRows) Count(*admin.Ctx, any) (int, error)                       { return len(d), nil }
func (d fixedRows) Update(*admin.Ctx, any, any, admin.Row) error             { return nil }
func (d fixedRows) Aggregate(*admin.Ctx, any, string, admin.Target) (any, error) {
	return nil, nil
}
func (d fixedRows) KeyName() string { return "id" }
func (d fixedRows) Rows(_ *admin.Ctx, _ any, w admin.Window) ([]admin.Row, error) {
	if w.Offset >= len(d) {
		return nil, nil
	}

	return d[w.Offset:], nil
}

// An export is read by a person: its times and its file's date are in the
// app's zone, as the table shows them.
func TestAnExportShowsTimesInTheAppTimezone(t *testing.T) {
	at := time.Date(2026, 12, 9, 22, 30, 0, 0, time.UTC)
	panel := &admin.Panel{Prefix: "/admin", AllowGuests: true, Pages: []*admin.Page{{
		Path: "events", Title: "Events",
		View: func(s *admin.S, _ *admin.PageCtx) (admin.Node, error) {
			return s.Table("events").Driver(fixedRows{{"id": 1, "at": at}}).
				Query(func(*admin.Ctx) (any, error) { return nil, nil }).
				Columns(admin.Col("at").Label("At")).
				HeaderActions(s.ExportAction(admin.ExportOpts{})), nil
		},
	}}}
	client := laraveltest.New(t, laravel.Options{
		Packages:   []laravel.Package{admin.New(panel)},
		Middleware: func(m *laravel.Middleware, _ *config.Config) { m.Web.Append(inertia.Middleware{}) },
	}, laraveltest.Env(map[string]string{"SESSION_DRIVER": "memory", "INERTIA_SSR": "false", "APP_TIMEZONE": "Europe/Kyiv"}))
	client.TravelTo(at)

	res := client.Get("/admin/events/tables/events/export/export?format=csv").AssertOK()
	if body := res.Body; !strings.Contains(body, "2026-12-10T00:30:00+02:00") {
		t.Errorf("export = %q, want the time in Europe/Kyiv", body)
	}
	if got := res.Header.Get("Content-Disposition"); !strings.Contains(got, "events-2026-12-10.csv") {
		t.Errorf("Content-Disposition = %q, want the Kyiv date", got)
	}
}

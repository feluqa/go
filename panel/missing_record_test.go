package panel_test

import (
	"database/sql"
	"fmt"
	"testing"

	panelpkg "go.feluqa.numerimondes.com/panel"
	"go.laravel.com/db"
)

// A page whose View loads a record that is not there answers the panel's 404
// page, not raw JSON Inertia rejects — as ModelNotFoundException does in PHP.
func TestAMissingRecordIsTheNotFoundPage(t *testing.T) {
	missing := func(err error) func(*panelpkg.PageBuilder, *panelpkg.PageCtx) (panelpkg.Node, error) {
		return func(*panelpkg.PageBuilder, *panelpkg.PageCtx) (panelpkg.Node, error) { return nil, err }
	}
	client := install(t, &panelpkg.Panel{Prefix: "/panel", AllowGuests: true, Pages: []*panelpkg.Page{
		{Path: "monitors/{monitor}", View: missing(&db.NotFoundError{Table: "monitors"})},
		{Path: "wrapped/{id}", View: missing(fmt.Errorf("load monitor: %w", &db.NotFoundError{Table: "monitors"}))},
		{Path: "raw/{id}", View: missing(sql.ErrNoRows)},
	}})

	for _, path := range []string{"/panel/monitors/999", "/panel/wrapped/1", "/panel/raw/1"} {
		inertiaGet(client, path).AssertNotFound().AssertInertia("feluqa/panel/ErrorPage").AssertProp("status", float64(404))
		client.Get(path).AssertNotFound()
	}
	client.GetJSON("/panel/monitors/999").AssertNotFound().AssertJSONPath("message", "Record not found.")
}

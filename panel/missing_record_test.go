package admin_test

import (
	"database/sql"
	"fmt"
	"testing"

	"go.feluqa.numerimondes.com/panels/admin"
	"go.laravel.com/db"
)

// A page whose View loads a record that is not there answers the panel's 404
// page, not raw JSON Inertia rejects — as ModelNotFoundException does in PHP.
func TestAMissingRecordIsTheNotFoundPage(t *testing.T) {
	missing := func(err error) func(*admin.S, *admin.PageCtx) (admin.Node, error) {
		return func(*admin.S, *admin.PageCtx) (admin.Node, error) { return nil, err }
	}
	client := install(t, &admin.Panel{Prefix: "/admin", AllowGuests: true, Pages: []*admin.Page{
		{Path: "monitors/{monitor}", View: missing(&db.NotFoundError{Table: "monitors"})},
		{Path: "wrapped/{id}", View: missing(fmt.Errorf("load monitor: %w", &db.NotFoundError{Table: "monitors"}))},
		{Path: "raw/{id}", View: missing(sql.ErrNoRows)},
	}})

	for _, path := range []string{"/admin/monitors/999", "/admin/wrapped/1", "/admin/raw/1"} {
		inertiaGet(client, path).AssertNotFound().AssertInertia("admin/error").AssertProp("status", float64(404))
		client.Get(path).AssertNotFound()
	}
	client.GetJSON("/admin/monitors/999").AssertNotFound().AssertJSONPath("message", "Record not found.")
}

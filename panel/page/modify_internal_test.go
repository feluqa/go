package page

import tableview "go.feluqa.numerimondes.com/panel/dsl/tables"
import "go.feluqa.numerimondes.com/panel/dsl/wire"

import "go.feluqa.numerimondes.com/panel/request"
import (
	"strings"
	"testing"
)

func TestAMissingKeyErrorNamesThePageAndItsKeys(t *testing.T) {
	page := &Page{Path: "posts", Name: "blog.posts"}
	page.EditView(func(s *PageBuilder, _ *PageCtx, v *View) error {
		v.Section("totals").After(s.DisplayText("never"))

		return nil
	})
	s := NewPageBuilder(nil)
	tree := s.Stack(s.Section().Key("main"), s.Section().Key("seo"))

	_, _, err := page.ApplyEdits(s, &PageCtx{Ctx: &request.Ctx{}}, tree, nil)
	want := `panel: page "blog.posts": no section "totals"; sections here: main, seo`
	if err == nil || err.Error() != want {
		t.Fatalf("error = %v\nwant    %s", err, want)
	}
}

func TestTwoMatchesAskToNarrowTheLookup(t *testing.T) {
	page := &Page{Path: "posts"}
	page.EditView(func(s *PageBuilder, _ *PageCtx, v *View) error {
		v.Field("email").Remove()

		return nil
	})
	s := NewPageBuilder(nil)
	tree := s.Stack(s.Form("a", s.Text("email")), s.Form("b", s.Text("email")))

	_, _, err := page.ApplyEdits(s, &PageCtx{Ctx: &request.Ctx{}}, tree, nil)
	if err == nil || !strings.Contains(err.Error(), `2 nodes match field "email": narrow the lookup with In`) {
		t.Fatalf("error = %v", err)
	}
}

func TestInNarrowsToOneForm(t *testing.T) {
	page := &Page{Path: "posts"}
	page.EditView(func(s *PageBuilder, _ *PageCtx, v *View) error {
		v.Field("email").In(v.Form("b")).Remove()

		return nil
	})
	s := NewPageBuilder(nil)
	a, b := s.Form("a", s.Text("email")), s.Form("b", s.Text("email"))

	if _, _, err := page.ApplyEdits(s, &PageCtx{Ctx: &request.Ctx{}}, s.Stack(a, b), nil); err != nil {
		t.Fatal(err)
	}
	if len(a.ChildList()) != 1 || len(b.ChildList()) != 0 {
		t.Fatalf("form a has %d fields, b %d; want 1 and 0", len(a.ChildList()), len(b.ChildList()))
	}
}

func TestATableEditAddsColumnsAndWrapsTheQuery(t *testing.T) {
	page := &Page{Path: "orders"}
	page.EditView(func(s *PageBuilder, _ *PageCtx, v *View) error {
		orders := v.Table("orders")
		orders.Columns().After("number", tableview.Col("crm"))
		orders.Columns().Remove("total")
		orders.ModifyQuery(func(_ *request.Ctx, query any) (any, error) { return query.(string) + " join crm", nil })
		orders.RowActions().Append(s.Action("resend"))

		return nil
	})
	s := NewPageBuilder(nil)
	table := s.Table("orders").Columns(tableview.Col("number"), tableview.Col("total")).
		Query(func(*request.Ctx) (any, error) { return "orders", nil })

	if _, _, err := page.ApplyEdits(s, &PageCtx{Ctx: &request.Ctx{}}, table, nil); err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, c := range table.AllColumns() {
		names = append(names, c.Name())
	}
	if strings.Join(names, ",") != "number,crm" {
		t.Errorf("columns = %v", names)
	}
	if q, _ := table.QueryClosure()(&request.Ctx{}); q != "orders join crm" {
		t.Errorf("query = %v", q)
	}
	if got := wire.AsList(table.Option("rowActions")); len(got) != 1 {
		t.Errorf("row actions = %v", got)
	}
}

func TestAMissingColumnNamesTheTablesColumns(t *testing.T) {
	page := &Page{Path: "orders"}
	page.EditView(func(s *PageBuilder, _ *PageCtx, v *View) error {
		v.Table("orders").Columns().After("totl", tableview.Col("crm"))

		return nil
	})
	s := NewPageBuilder(nil)
	table := s.Table("orders").Columns(tableview.Col("number"), tableview.Col("total"))

	_, _, err := page.ApplyEdits(s, &PageCtx{Ctx: &request.Ctx{}}, table, nil)
	if err == nil || !strings.Contains(err.Error(), `no column "totl"; columns here: number, total`) {
		t.Fatalf("error = %v", err)
	}
}

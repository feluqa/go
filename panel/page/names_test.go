package page

import actionview "go.feluqa.numerimondes.com/panel/dsl/actions"

import (
	actionspkg "go.feluqa.numerimondes.com/actions"
	"strings"
	"testing"
)

func noop(*actionview.ActionCtx) (*actionspkg.Effects, error) { return actionspkg.NewEffects(), nil }

// mustPanic runs fn and returns its panic message.
func mustPanic(t *testing.T, fn func()) string {
	t.Helper()
	var msg string
	func() {
		defer func() {
			if r := recover(); r != nil {
				msg, _ = r.(string)
			}
		}()
		fn()
	}()
	if msg == "" {
		t.Fatal("expected a panic")
	}

	return msg
}

func TestTwoTablesWithDeleteActionOnOnePagePanic(t *testing.T) {
	s := NewPageBuilder(nil)
	s.Table("posts").RowActions(s.DeleteAction(noop))
	s.Table("users").RowActions(s.DeleteAction(noop))

	msg := mustPanic(t, func() { s.CheckNames(s.Ctx()) })
	if !strings.Contains(msg, `duplicate action name "delete"`) {
		t.Fatalf("unexpected panic: %s", msg)
	}
}

func TestDistinctDeleteNamesResolveToTheirOwnTable(t *testing.T) {
	s := NewPageBuilder(nil)
	var hit string
	posts := s.DeleteAction(func(*actionview.ActionCtx) (*actionspkg.Effects, error) { hit = "posts"; return nil, nil })
	users := s.DeleteAction(func(*actionview.ActionCtx) (*actionspkg.Effects, error) { hit = "users"; return nil, nil }, "delete-user")
	s.Table("posts").RowActions(posts)
	s.Table("users").RowActions(users)
	s.CheckNames(s.Ctx())

	for name, want := range map[string]string{"delete": "posts", "delete-user": "users"} {
		action, ok := s.ReachableAction(s.Ctx(), name)
		if !ok {
			t.Fatalf("%s not reachable", name)
		}
		if _, err := action.HandlerFn()(&actionview.ActionCtx{}); err != nil {
			t.Fatal(err)
		}
		if hit != want {
			t.Fatalf("%s ran the %s handler", name, hit)
		}
	}
}

func TestDuplicateFormTableChartAndStatNamesPanic(t *testing.T) {
	for kind, build := range map[string]func(s *PageBuilder){
		"form":  func(s *PageBuilder) { s.Form("post"); s.Form("post") },
		"table": func(s *PageBuilder) { s.Table("posts"); s.Table("posts") },
		"chart": func(s *PageBuilder) { s.Chart("sales", "line"); s.Chart("sales", "bar") },
		"stat":  func(s *PageBuilder) { s.Stat("Total"); s.Stat("Total") },
	} {
		s := NewPageBuilder(nil)
		build(s)
		msg := mustPanic(t, func() { s.CheckNames(s.Ctx()) })
		if !strings.Contains(msg, "duplicate "+kind+" name") {
			t.Errorf("%s: unexpected panic: %s", kind, msg)
		}
	}
}

func TestClientOnlyActionsMayShareAName(t *testing.T) {
	s := NewPageBuilder(nil)
	s.Form("profile", s.SaveCancel("/panel"))
	s.Form("password", s.SaveCancel("/panel"))
	s.CheckNames(s.Ctx())
}

func TestAnExcludedRegistrationNeitherClashesNorShadows(t *testing.T) {
	s := NewPageBuilder(nil)
	var hit string
	s.Action("publish").Handle(func(*actionview.ActionCtx) (actionspkg.Outcome, error) { hit = "draft"; return nil, nil })
	s.Action("publish").When(false).Handle(func(*actionview.ActionCtx) (actionspkg.Outcome, error) { hit = "published"; return nil, nil })
	s.CheckNames(s.Ctx())

	action, ok := s.ReachableAction(s.Ctx(), "publish")
	if !ok {
		t.Fatal("the included publish action is not reachable")
	}
	if _, err := action.HandlerFn()(&actionview.ActionCtx{}); err != nil || hit != "draft" {
		t.Fatalf("ran %q, want the included handler", hit)
	}
}

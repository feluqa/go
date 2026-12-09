package panel_test

import (
	"context"
	"testing"

	panelpkg "go.feluqa.numerimondes.com/panel"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type section struct {
	Heading string `json:"heading"`
}

func (s *section) Rules() validation.Rules {
	return validation.For(s, rule.Field(&s.Heading, rule.Max(5)))
}

type postInput struct {
	Title    string    `json:"title"`
	Sections []section `json:"sections"`
}

func (p *postInput) Rules() validation.Rules {
	return validation.For(p, rule.Field(&p.Title, rule.Required, rule.Min(3)))
}

func TestStructRulesRunBesideTheFieldRules(t *testing.T) {
	in := postInput{Title: "ab", Sections: []section{{Heading: "ok"}, {Heading: "too long"}}}
	data := map[string]any{"title": "ab", "sections": []any{map[string]any{"heading": "ok"}, map[string]any{"heading": "too long"}}}

	errs, err := panelpkg.StructRules(context.Background(), &in, data)
	if err != nil {
		t.Fatal(err)
	}
	if len(errs["title"]) != 1 || len(errs["sections.1.heading"]) != 1 || len(errs) != 2 {
		t.Fatalf("got %v", errs)
	}

	plain := struct{ Title string }{"x"}
	if errs, err := panelpkg.StructRules(context.Background(), &plain, nil); errs != nil || err != nil {
		t.Fatalf("a struct without Rules passes, got %v %v", errs, err)
	}
}

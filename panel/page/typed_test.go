package page

import tableview "go.feluqa.numerimondes.com/panel/dsl/tables"
import formsview "go.feluqa.numerimondes.com/panel/dsl/forms"

import "go.feluqa.numerimondes.com/panel/dsl/wire"
import "go.feluqa.numerimondes.com/panel/request"
import (
	"encoding/json"
	"errors"
	formspkg "go.feluqa.numerimondes.com/forms"
	supportformat "go.feluqa.numerimondes.com/support/format"
	tables "go.feluqa.numerimondes.com/tables"
	"strings"
	"testing"
	"time"

	"go.laravel.com/model"
)

type author struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Password string `json:"-"`
}

type article struct {
	ID       int64   `json:"id"`
	Title    string  `json:"title"`
	AuthorID *int64  `json:"author_id"`
	Author   *author `json:"author,omitzero" model:"belongs_to"`
}

func panicsWith(t *testing.T, want string, fn func()) {
	t.Helper()
	defer func() {
		t.Helper()
		got := recover()
		if got == nil {
			t.Fatalf("expected a panic containing %q", want)
		}
		if !strings.Contains(asText(got), want) {
			t.Fatalf("panic %q does not contain %q", got, want)
		}
	}()
	fn()
}

func asText(v any) string {
	if err, ok := v.(error); ok {
		return err.Error()
	}
	if s, ok := v.(string); ok {
		return s
	}

	return ""
}

func TestTableForReadsTheModel(t *testing.T) {
	table := NewPageBuilder(nil).TableFor[article]().Columns(tableview.Col("title"), tableview.Col("author.name"))
	if table.Name() != "articles" || table.SourceSpec().Table != "articles" || table.SourceSpec().Key != "id" {
		t.Fatalf("source = %+v", table.SourceSpec())
	}
	rel := table.FindColumn("author.name").RelatedSpec()
	if rel == nil || rel.Table != "authors" || rel.ForeignKey != "author_id" || rel.OwnerKey != "id" || rel.Column != "name" {
		t.Fatalf("relation = %+v", rel)
	}
}

func TestTableForPanicsOnAnUnknownColumn(t *testing.T) {
	panicsWith(t, `no column "titel"`, func() { NewPageBuilder(nil).TableFor[article]().Columns(tableview.Col("titel")) })
	panicsWith(t, `no column "nmae"`, func() { NewPageBuilder(nil).TableFor[article]().Columns(tableview.Col("author.nmae")) })
	panicsWith(t, `relation "writer"`, func() { NewPageBuilder(nil).TableFor[article]().Columns(tableview.Col("writer.name")) })
}

func TestAJSONHiddenFieldIsNeverAColumn(t *testing.T) {
	panicsWith(t, `json:"-"`, func() { NewPageBuilder(nil).TableFor[author]().Columns(tableview.Col("password")) })
	panicsWith(t, `no column "password"`, func() {
		NewPageBuilder(nil).TableFor[article]().Columns(tableview.Col("author.password"))
	})
}

func TestAComputedColumnIsDeclared(t *testing.T) {
	table := NewPageBuilder(nil).TableFor[article]().Columns(tableview.Col("label").Computed().FormatUsing(func(_ any, a article) any { return a.Title }))
	if !table.FindColumn("label").IsComputed() {
		t.Fatal("computed column lost its flag")
	}
	panicsWith(t, "can't be searchable", func() {
		NewPageBuilder(nil).TableFor[article]().Columns(tableview.Col("label").Computed().Searchable()).Wire(request.NewCtx(nil))
	})
}

func TestTableForPanicsOnAnUnknownSearchOrSort(t *testing.T) {
	panicsWith(t, `Searchable "slug"`, func() { NewPageBuilder(nil).TableFor[article]().Searchable("slug").Wire(request.NewCtx(nil)) })
	panicsWith(t, `DefaultSort "views"`, func() { NewPageBuilder(nil).TableFor[article]().DefaultSort("views").Wire(request.NewCtx(nil)) })
}

func TestATypedCallbackNeedsItsModelTable(t *testing.T) {
	typed := func() *tableview.Column {
		return tableview.Col("title").FormatUsing(func(_ any, a article) any { return a.Title })
	}
	panicsWith(t, "must be PageBuilder.TableFor[page.article]", func() { NewPageBuilder(nil).Table("x").Columns(typed()) })
	panicsWith(t, "must be PageBuilder.TableFor[page.article]", func() {
		NewPageBuilder(nil).TableFor[author]().Columns(tableview.Col("name").DescriptionUsing(func(a article) string { return "" }))
	})
	panicsWith(t, "RecordURL", func() { NewPageBuilder(nil).Table("x").RecordURL(func(a article) string { return "" }) })
	panicsWith(t, "is PageBuilder.TableFor", func() {
		NewPageBuilder(nil).TableFor[article]().Query(func(*request.Ctx) (any, error) { return nil, nil })
	})
}

func TestTypedRowCallbacksGetTheRecord(t *testing.T) {
	table := NewPageBuilder(nil).TableFor[article]().
		Columns(tableview.Col("title").FormatUsing(func(v any, a article) any { return strings.ToUpper(a.Title) }).
			TooltipUsing(func(a article) string { return "#" + supportformat.ToString(a.ID) })).
		RecordURL(func(a article) string { return "/articles/" + supportformat.ToString(a.ID) })
	if !table.TypedRows() {
		t.Fatal("a table with typed display callbacks must load records")
	}
	row := tables.Row{"id": int64(3), "title": "x"}
	tables.AttachRecord(row, article{ID: 3, Title: "hello"})
	rows := tableview.ProjectTableRows(request.NewCtx(nil), table, []tables.Row{row}, "id")
	got := rows[0]
	if got["title"] != "HELLO" || got["_recordUrl"] != "/articles/3" || got["_tooltips"].(map[string]any)["title"] != "#3" {
		t.Fatalf("row = %v", got)
	}
	for _, value := range got {
		if _, leaked := value.(article); leaked {
			t.Fatal("the typed record reached the wire")
		}
	}
}

type section struct {
	Heading string `json:"heading"`
	Body    string `json:"body"`
}

type postInput struct {
	Title       map[string]string `json:"title"`
	AuthorID    *int64            `json:"author_id"`
	Views       int               `json:"views"`
	Published   bool              `json:"published"`
	PublishedAt *time.Time        `json:"published_at"`
	Tags        []string          `json:"tags"`
	Sections    []section         `json:"sections"`
}

func TestDecodingReadsTheClientsFormats(t *testing.T) {
	kyiv, _ := time.LoadLocation("Europe/Kyiv")
	ctx := request.NewCtx(nil)
	ctx.Timezone = kyiv
	in, err := formspkg.DecodeData[postInput](ctx, map[string]any{
		"title": map[string]any{"en": "Hi", "uk": "Привіт"}, "author_id": "3", "views": float64(7),
		"published": "1", "published_at": "2026-12-01 10:30:00", "tags": []any{"a"},
		"sections": []any{map[string]any{"heading": "One", "body": nil}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if in.Title["uk"] != "Привіт" || *in.AuthorID != 3 || in.Views != 7 || !in.Published || in.Sections[0].Heading != "One" {
		t.Fatalf("input = %+v", in)
	}
	if in.PublishedAt.Location() != kyiv || in.PublishedAt.Hour() != 10 {
		t.Fatalf("published_at = %v, want 10:30 in the panel's timezone", in.PublishedAt)
	}
	empty, err := formspkg.DecodeData[postInput](ctx, map[string]any{"author_id": "", "published_at": nil})
	if err != nil || empty.AuthorID != nil || empty.PublishedAt != nil {
		t.Fatalf("blank values: %+v %v", empty, err)
	}
}

func TestAMismatchIsA422OnTheNestedPath(t *testing.T) {
	_, err := formspkg.DecodeData[postInput](request.NewCtx(nil), map[string]any{
		"views": "many", "sections": []any{map[string]any{"heading": map[string]any{"x": 1}}},
	})
	var invalid *formspkg.InvalidError
	if !errors.As(err, &invalid) || invalid == nil {
		t.Fatalf("err = %v", err)
	}
	errs := invalid.Errors
	if _, ok := errs["views"]; !ok {
		t.Fatalf("errors = %v", errs)
	}
	if _, ok := errs["sections.0.heading"]; !ok {
		t.Fatalf("errors = %v, want sections.0.heading", errs)
	}
}

func postFields(s *PageBuilder) []wire.Node {
	return []wire.Node{
		s.Text("title").Translatable(),
		s.Relation("author_id"),
		s.Number("views"),
		s.Boolean("published"),
		s.Datetime("published_at"),
		s.Tags("tags"),
		s.Repeater("sections").Fields(s.Text("heading"), s.Textarea("body")),
	}
}

func TestATypedFormMatchesItsInput(t *testing.T) {
	s := NewPageBuilder(nil)
	s.FormFor[postInput]("post", postFields(s)...).Wire(request.NewCtx(nil))
}

func TestATypedFormPanicsOnAMismatch(t *testing.T) {
	s := NewPageBuilder(nil)
	panicsWith(t, `field "titel" has no`, func() {
		s.FormFor[postInput]("a", append(postFields(s), s.Text("titel"))...).Wire(request.NewCtx(nil))
	})
	panicsWith(t, "matches no form field", func() { s.FormFor[postInput]("b", postFields(s)[1:]...).Wire(request.NewCtx(nil)) })
	panicsWith(t, `field "views" of kind boolean`, func() {
		fields := postFields(s)
		fields[2] = s.Boolean("views")
		s.FormFor[postInput]("c", fields...).Wire(request.NewCtx(nil))
	})
	panicsWith(t, `field "sections.*.heading" of kind number`, func() {
		fields := postFields(s)
		fields[6] = s.Repeater("sections").Fields(s.Number("heading"), s.Textarea("body"))
		s.FormFor[postInput]("d", fields...).Wire(request.NewCtx(nil))
	})
}

type rating int

type ratedInput struct {
	Score rating `json:"score"`
}

func TestACustomKindDeclaresItsType(t *testing.T) {
	s := NewPageBuilder(nil)
	s.FormFor[ratedInput]("ok", formsview.NewCustomField("rating", "score").Accepts[rating]()).Wire(request.NewCtx(nil))
	panicsWith(t, "declares", func() {
		s.FormFor[ratedInput]("bad", formsview.NewCustomField("rating", "score").Accepts[string]()).Wire(request.NewCtx(nil))
	})
}

type status string

func (status) Cases() []status { return []status{"draft", "live"} }
func (s status) Label() string { return map[status]string{"draft": "Draft", "live": "Live"}[s] }
func (s status) Color() string { return map[status]string{"draft": "gray", "live": "success"}[s] }

func validateFields(t *testing.T, data map[string]any, fields ...any) formspkg.ValidationErrors {
	t.Helper()
	ctx := request.NewCtx(nil)
	_, errs, err := formspkg.Validate(ctx, data, formsview.CollectRules(ctx, fields), formspkg.ValidateOptions{})
	if err != nil {
		t.Fatal(err)
	}

	return errs
}

func TestAnEnumBoundsTheValueWithAnInRule(t *testing.T) {
	s := NewPageBuilder(nil)
	if errs := validateFields(t, map[string]any{"status": "gone"}, s.Select("status").Enum[status]()); len(errs["status"]) == 0 {
		t.Fatal("a value outside the enum passed")
	}
	if errs := validateFields(t, map[string]any{"status": "live"}, s.Select("status").Enum[status]()); len(errs) > 0 {
		t.Fatalf("errs = %v", errs)
	}
	if errs := validateFields(t, map[string]any{"status": nil}, s.Radio("status").Enum[status]()); len(errs) > 0 {
		t.Fatalf("an optional choice must accept no value: %v", errs)
	}
}

func TestTheOptionsRuleAppliesPerElementAndCanBeDropped(t *testing.T) {
	s := NewPageBuilder(nil)
	multi := s.Select("tags").Multiple().Options(formspkg.Opt("a", "A"), formspkg.Opt("b", "B"))
	if errs := validateFields(t, map[string]any{"tags": []any{"a", "x"}}, multi); len(errs["tags.1"]) == 0 {
		t.Fatalf("errs = %v, want tags.1", errs)
	}
	list := s.CheckboxList("tags").Options(formspkg.Opt("a", "A"))
	if errs := validateFields(t, map[string]any{"tags": []any{"a", "x"}}, list); len(errs["tags.1"]) == 0 {
		t.Fatalf("errs = %v, want tags.1", errs)
	}
	if errs := validateFields(t, map[string]any{"tags": "a"}, list); len(errs["tags"]) == 0 {
		t.Fatalf("a bare string must not pass a checkbox list: %v", errs)
	}
	own := s.Select("status").Options(formspkg.Opt("a", "A"), formspkg.Opt("b", "B")).Rules("in:b")
	if errs := validateFields(t, map[string]any{"status": "a"}, own); len(errs["status"]) == 0 {
		t.Fatalf("a declared in: rule must win: %v", errs)
	}
	quoted := s.Select("q").Options(formspkg.Opt(`a,"b"`, "x"))
	if errs := validateFields(t, map[string]any{"q": `a,"b"`}, quoted); len(errs) > 0 {
		t.Fatalf("a comma or quote must survive the rule: %v", errs)
	}
	open := s.Select("status").Options(formspkg.Opt("a", "A")).AllowAnyValue()
	if errs := validateFields(t, map[string]any{"status": "x"}, open); len(errs) > 0 {
		t.Fatalf("AllowAnyValue kept the rule: %v", errs)
	}
	creatable := s.Select("status").Options(formspkg.Opt("a", "A")).Creatable(nil, func(*request.Ctx, map[string]any) (formspkg.Choice, error) { return formspkg.Choice{}, nil })
	if errs := validateFields(t, map[string]any{"status": "new"}, creatable); len(errs) > 0 {
		t.Fatalf("a creatable select must take a new value: %v", errs)
	}
}

func TestTheOptionsRuleStaysOffTheWire(t *testing.T) {
	wired, err := NewPageBuilder(nil).Select("status").Enum[status]().Wire(request.NewCtx(nil))
	if err != nil {
		t.Fatal(err)
	}
	if raw, _ := json.Marshal(wired); strings.Contains(string(raw), `"in"`) {
		t.Fatalf("the server-side in rule reached the client: %s", raw)
	}
}

func TestAnEnumColumnIsABadge(t *testing.T) {
	col := tableview.Col("status").Enum[status]()
	if col.KindName() != "badge" {
		t.Fatalf("kind = %q", col.KindName())
	}
	if got := formsview.EnumBadges[status]()["live"]; got.Label != "Live" || got.Color != "success" {
		t.Fatalf("badge = %+v", got)
	}
	inline := tableview.Col("status").SelectColumn().Enum[status]()
	if rules := inline.CellRules(); !strings.Contains(strings.Join(rules, "|"), `in:"draft","live"`) {
		t.Fatalf("inline select rules = %v", rules)
	}
}

func TestFromNeedsALabelColumn(t *testing.T) {
	panicsWith(t, `no column "nmae"`, func() { NewPageBuilder(nil).Select("author").From(model.Query[author](), "nmae") })
}

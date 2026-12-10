package panel_test

import tableview "go.feluqa.numerimondes.com/panel/dsl/tables"
import formsview "go.feluqa.numerimondes.com/panel/dsl/forms"
import actionview "go.feluqa.numerimondes.com/panel/dsl/actions"
import widgetview "go.feluqa.numerimondes.com/panel/dsl/widgets"
import pagebuilder "go.feluqa.numerimondes.com/panel/page"
import "go.feluqa.numerimondes.com/panel/dsl/wire"
import "go.feluqa.numerimondes.com/panel/request"
import (
	"encoding/json"
	jsonschema "github.com/santhosh-tekuri/jsonschema/v6"
	actionspkg "go.feluqa.numerimondes.com/actions"
	formspkg "go.feluqa.numerimondes.com/forms"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"go.feluqa.numerimondes.com/schemas"
	supportformat "go.feluqa.numerimondes.com/support/format"
	tablepkg "go.feluqa.numerimondes.com/tables"
)

const contracts = "../testdata/contracts"

// kitchenSink is a line-for-line port of packages/php/tests/Fixtures/KitchenSinkPage.php.
func kitchenSink(s *pagebuilder.PageBuilder) any {

	return s.Stack(
		s.DisplayText("Kitchen sink").Variant("heading"),
		s.DisplayText("Every node kind the PHP DSL can emit.").Variant("muted"),
		s.DisplayDivider(),
		s.Section(
			s.DisplayValue("active").Badge(schemas.Badges{"active": {Label: "Active", Color: "success"}}),
			s.DisplayValue(true).Boolean(schemas.BooleanStyle{TrueColor: "success"}),
			s.DisplayValue("shipped").Icon(schemas.IconMap{"shipped": {Icon: "truck", Color: "success"}}),
			s.DisplayValue(12345).Money("USD"),
			s.DisplayValue("2024-03-15 10:30:00").Date("Y-m-d"),
			s.DisplayValue(1234.5).Number(2),
			s.DisplayValue(nil).Field("title"),
			s.DisplayImage("/img/cover.png").Alt("Cover").Caption("Figure 1"),
			s.DisplayImage("/img/avatar.png").Circular(),
			s.DisplayImage("/img/thumb.png").Square(),
			s.DisplayImage("/files/report.pdf").AsLink(),
			s.DisplayRichtext(lexicalHello()),
			s.DisplayKeyValue(schemas.KV("SKU", "A-1"), schemas.KV("Weight", "2kg")),
		).Title("Display primitives").Description("Read-only render blocks for detail/show pages.").
			Icon("monitor").Collapsible().Columns(schemas.Cols(2)),
		s.Grid(schemas.Breakpoints{SM: 1, MD: 2, LG: 4},
			s.Stat("Revenue").Value(42).Delta("+8%", "up").Icon("dollar-sign").Tooltip("Monthly revenue").
				URL("/panel/orders").HiddenIf(schemas.If("period", "=", "all")),
			s.Stat("Signups").Value(func(*request.Ctx, map[string]any) (any, error) { return 7, nil }).Params(
				s.Select("range").Set("options", []map[string]any{
					{"value": "7d", "label": "7 days"}, {"value": "30d", "label": "30 days"},
				}).Default("7d"),
			),
			s.Chart("byMonth", "line").Data([]map[string]any{{"month": "Jan", "count": 3}}).
				Series(map[string]any{"dataKey": "count", "label": "Posts"}).XKey("month"),
			s.Chart("byStatus", "donut").NameKey("status").Query(noRows).HiddenIf(schemas.If("view", "!=", "status")),
			s.Chart("byInterval", "bar").XKey("period").Query(noRows).Params(
				s.Select("interval").Set("options", []map[string]any{
					{"value": "day", "label": "Day"}, {"value": "week", "label": "Week"}, {"value": "month", "label": "Month"},
				}).Default("day"),
				s.Date("from"),
			),
		),
		s.Section(
			s.List("recent").Items(func(*request.Ctx) ([]*widgetview.ListItem, error) {
				return []*widgetview.ListItem{
					s.ListItem("Home").Meta("2h").URL("/panel/pages/1").OpenURLInNewTab(),
					s.ListItem("About").Color("success").URL("/panel/pages/2"),
				}, nil
			}),
		).Title("Recently updated").URL("https://example.com/changelog").OpenURLInNewTab().
			Actions(s.Action("openRecent").Label("Open pages").URL("/panel/pages").Link()),
		s.Section(postForm(s)).Title("Form").Icon("file-text", "right").
			Aside(s.DisplayText("Fill every field to see full validation coverage.").Variant("muted")),
		s.Tabs(
			s.Tab("Main").Name("main").Body(s.DisplayText("Tab body").Variant("subheading")).Icon("star").Badge("3").Active(),
			s.Tab("More").Name("more").Body(s.DisplayText("Second tab").Variant("muted")),
			s.Tab("Grid").Name("grid").Children(
				s.DisplayText("Left").Variant("body"), s.DisplayText("Right").Variant("body"),
			).Columns(schemas.Cols(2)),
		).Name("content"),
		postsTable(s),
		s.ActionsRow(modalActions(s)...),
		s.Collapsible("Advanced options", s.Text("meta_title").Label("Meta title")),
		s.Aside(s.Text("sidebar_note").Label("Note")),
		s.ActionGroup("Publish actions",
			s.Action("publish").Label("Publish").URL("/panel/posts/publish"),
			s.Action("preview").Label("Preview").URL("/panel/posts/preview").OpenURLInNewTab(),
			s.Action("archive").Label("Archive").Handle(noEffects, actionspkg.NeedRow),
		),
		s.Flex(s.Text("flex_a"), s.Text("flex_b")).Direction("row").Justify("between").Align("center").Gap(4).Wrap(),
		s.Row(s.Logo(), s.NavMenu(), s.Spacer(), s.LocaleSwitcher(), s.Notifications(), s.UserMenu()).
			Gap(2).Class("items-center"),
		s.Flex(s.UnsavedIndicator(), s.UnsavedIndicator("Custom label")),
	)
}

func noRows(*request.Ctx, map[string]any) ([]map[string]any, error) { return nil, nil }

func noEffects(*actionview.ActionCtx) (actionspkg.Outcome, error) {
	return actionspkg.NewEffects(), nil
}

func noSave(*actionview.ActionCtx, tablepkg.Row, any) (*actionspkg.Effects, error) { return nil, nil }

func lexicalHello() map[string]any {
	text := map[string]any{"detail": 0, "format": 0, "mode": "normal", "style": "", "text": "Hello", "type": "text", "version": 1}
	paragraph := map[string]any{"children": []any{text}, "direction": "ltr", "format": "", "indent": 0, "type": "paragraph", "version": 1}

	return map[string]any{"root": map[string]any{"children": []any{paragraph}, "direction": "ltr", "format": "", "indent": 0, "type": "root", "version": 1}}
}

func postForm(s *pagebuilder.PageBuilder) *formsview.FormBuilder {
	return s.Form("post",
		s.Text("title").Label("Title").Prefix("Post").Suffix("title").Required().Rules("max:200").
			ColumnSpan(schemas.Breakpoints{SM: 1, MD: 2}),
		s.Otp("auth_code").Label("Code").Length(6).Rules("digits:6"),
		s.Textarea("body").Label("Body").HelperText("Supports Markdown.").Tooltip("Write the post body here."),
		s.Number("rating").Suffix("stars").Step(0.01).Rules("integer|min:0|max:5").ColumnStart(schemas.Cols(2)),
		s.Boolean("published"),
		s.Radio("priority").Label("Priority").Inline().Options(
			formspkg.Choice{Value: "low", Label: "Low", Description: "No rush"},
			formspkg.Choice{Value: "high", Label: "High", Description: "Time sensitive", Disabled: true},
		),
		s.Radio("archived").Label("Archived").Boolean(),
		s.Date("publishedAt").HiddenIf(schemas.If("published", "=", false)),
		s.Daterange("promo_window").Label("Promo window").DependsOn("title").
			DisabledRanges(func(_ *request.Ctx, deps map[string]string) ([]formsview.DayRange, error) {
				from := "2026-11-01"
				if deps["title"] == "Hello" {
					from = "2026-12-01"
				}

				return []formsview.DayRange{{To: "2026-01-31"}, {From: "2026-06-10", To: "2026-06-20"}, {From: from}}, nil
			}),
		s.Time("opensAt").Label("Opening time").MinuteStep(15),
		s.Time("closesAt").Label("Closing time").Seconds().SecondStep(5),
		s.Text("video_url").InputMode("url").HiddenIf(schemas.If("type", "!=", "video")),
		s.Text("company_name").Label("Company name").RequiredIf(schemas.If("type", "=", "company")),
		s.Text("caption").DisabledIf(schemas.CondAll(schemas.CondEq("status", "archived"), schemas.CondEmpty("published_at"))),
		s.Select("role").Prefix("Role").Set("options", []map[string]any{{"value": "panel", "label": "Host"}}).Rules("in:panel,editor"),
		s.Select("permissions").Options(formspkg.Opt("read", "Read"), formspkg.Opt("write", "Write"), formspkg.Opt("delete", "Delete")).
			Multiple().Rules("in:read,write,delete").
			Creatable([]formsview.Field{s.Text("name").Label("Permission name").Required()},
				func(_ *request.Ctx, v map[string]any) (formspkg.Choice, error) {
					return formspkg.Opt(v["name"], supportformat.ToString(v["name"])), nil
				}),
		s.Select("car_id").Searchable().Options(
			formspkg.Choice{Value: 12, Label: "Toyota Camry", Display: &formspkg.ChoiceDisplay{
				Image: "https://cdn.example.com/cars/12.jpg", Subtitle: "Sedan · AA1234BB · black",
			}},
			formspkg.Opt(13, "No car"),
		),
		s.Select("plan").Options(
			formspkg.Choice{Value: "pro", Label: "Pro — $49/mo", Display: &formspkg.ChoiceDisplay{HTML: "<b>Pro</b> <s>$99</s> $49/mo"}},
		),
		s.Text("intro").Translatable(),
		s.Slug("slug").Set("fromField", "title").Rules("regex:/^[a-z0-9-]+$/"),
		s.Richtext("content").Set("placeholder", "Start typing…").Embeds(
			formsview.NewEmbed("callout").Label("Callout").Icon("info").Summary("title").
				Fields(s.Text("title").Required(), s.Textarea("text")),
		),
		s.Upload("attachment").Label("Attachment").Disk("public").Directory("docs").Visibility("public").
			Accept("image/*").MaxSize(5*1024*1024).ConvertTo("webp").Quality(80).
			CropAspects("16:9", "free").CropCircle(),
		s.Upload("gallery").Label("Gallery").Disk("public").Directory("gallery").Accept("image/*").
			MaxSize(5*1024*1024).Multiple().MaxFiles(5).Reorderable(),
		s.Relation("category_id").LabelKey("name").Searchable().
			Query(func(*request.Ctx, map[string]string) (any, error) { return nil, nil }).
			Creatable([]formsview.Field{s.Text("name").Label("Name").Required()},
				func(_ *request.Ctx, v map[string]any, _ map[string]string) (map[string]any, error) {
					return map[string]any{"id": 1, "name": v["name"]}, nil
				}),
		s.Repeater("sections").Rules("array|max:10").MinItems(1).DefaultItems(2).
			Set("fields", []any{s.Text("heading").Required(), s.Textarea("text")}),
		s.Repeater("menu").Collapsible().Summary("label").Set("fields", []any{
			s.Text("label").Required(),
			s.Repeater("children").Collapsible().Summary("label").Set("fields", []any{s.Text("label").Required()}),
		}),
		s.CheckboxList("tags").Options(formspkg.Opt("news", "News"), formspkg.Opt("guide", "Guide")).Rules("array"),
		s.ToggleButtons("visibility").Options(formspkg.Opt("public", "Public"), formspkg.Opt("private", "Private")).
			Rules("in:public,private"),
		s.ToggleButtons("channels").Options(formspkg.Opt("email", "Email"), formspkg.Opt("sms", "SMS")).
			Multiple().Rules("array"),
		s.Slider("score").Min(0).Max(10).Step(1).Rules("min:0|max:10"),
		s.LiveRegion("titlePreview").DependsOn("title").
			Render(func(_ *request.Ctx, deps map[string]string, r *pagebuilder.PageBuilder) ([]wire.Node, error) {
				title := deps["title"]
				if title == "" {
					title = "No title yet"
				}

				return []wire.Node{r.DisplayText(title).Variant("muted")}, nil
			}),
		s.ActionsRow(
			s.Action("save").Label("Save").Color("primary").Keybinding("mod+s").Submit(),
			s.Action("cancel").Label("Cancel").URL("/panel/posts"),
		),
	).Record(map[string]any{"title": "Hello"}).OnSubmit(func(ctx *actionview.ActionCtx, _ map[string]any) (actionspkg.Outcome, error) { return noEffects(ctx) })
}

func postsTable(s *pagebuilder.PageBuilder) *tableview.TableBuilder {
	statusOptions := []formspkg.Choice{formspkg.Opt("draft", "Draft"), formspkg.Opt("published", "Published")}

	return s.Table("posts").Columns(
		tableview.Col("title").Label("Title").Kind("text").Sticky().IndividuallySearchable().NoWrap().Description("Headline"),
		tableview.Col("views").Label("Views").Kind("text"),
		tableview.Col("published_at").Time("H:i").Label("Published time"),
		tableview.Col("cover").Image().Circular().Alt("Avatar"),
		tableview.Col("brand_color").Color().Rounded().Label("Color"),
		tableview.Col("excerpt").Label("Excerpt").LineClamp(2).Export(tablepkg.ColumnExport{Label: "Summary", Disabled: true}),
		tableview.Col("amount").Money("USD").Summarize(
			tablepkg.SummarySum[*request.Ctx]("Total"), tablepkg.SummaryCount[*request.Ctx](),
			tablepkg.SummaryCustom[*request.Ctx](func(*request.Ctx, any) (any, error) { return "n/a", nil }, "Note"),
		),
		tableview.Col("status").Badge(schemas.Badges{"in_progress": {Label: "In progress", Color: "warning"}}),
		tableview.Col("published").Label("Published").Toggle().
			OnSave(func(*actionview.ActionCtx, tablepkg.Row, any) (*actionspkg.Effects, error) {
				return actionspkg.NewEffects().RefreshTable("posts"), nil
			}),
		tableview.Col("title_edit").Label("Title (editable)").TextInput().Rules("required|max:200").OnSave(noSave),
		tableview.Col("status_edit").Label("Status (editable)").SelectColumn().Options(statusOptions...).
			Rules("required|in:draft,published").OnSave(noSave),
		tableview.Col("price").Label("Price (editable)").NumberInput().Step("0.01").Suffix("USD").
			Rules("required|numeric|min:0").OnSave(noSave),
		tableview.Col("rank").Number().Prefix("#").Label("Rank"),
		tableview.Col("view").Label("View").Link(func(row tablepkg.Row) string {
			return "/panel/posts/" + supportformat.ToString(row["id"])
		}, true, "external-link"),
		tableview.Col("car").Label("Авто").Group(tableview.Col("car_name").Emphasized(), tableview.Col("car_plate").Muted()),
	).
		Searchable("title").
		Filters(s.InFilter("status").Options(statusOptions...)).
		DeferFilters().
		Poll(30).
		FiltersIn("inline").
		FiltersFormColumns(2).
		SearchPlaceholder("Search posts…").
		ColumnToggle(false).
		EmptyState("No posts yet", "Create your first post to get started.", "file-text").
		HeaderActions(
			s.Action("createPost").Label("New post").Icon("pencil").URL("/panel/posts/create"),
			s.ExportAction(actionspkg.ExportOpts{Filename: "posts"}),
		).
		RecordURL(func(tablepkg.Row) string { return "/panel/posts/1" }).
		OpenRecordURLInNewTab().
		DefaultSort("views", "desc").
		Reorderable("sort_order").
		Groups("views", tablepkg.GroupOpts{Collapsed: true}).
		Tabs(
			tablepkg.NewTab[*request.Ctx]("all"),
			tablepkg.NewTab[*request.Ctx]("published").Label("Published").Icon("check").Tooltip("Published posts").
				Description("Live posts visible to readers").Query(func(_ *request.Ctx, q any) (any, error) { return q, nil }).Count(),
		).
		RowActions(
			s.Action("edit").Label("Edit").Icon("pencil").Tooltip("Edit this record").
				HiddenIf(schemas.If("published", "=", true)).Authorize("kitchen-sink-edit").Handle(noEffects, actionspkg.NeedRow),
			s.Action("delete").Label("Delete").Color("danger").Icon("trash").
				DisabledIf(schemas.If("locked", "truthy")).Confirm("Delete?", "No undo.").Handle(noEffects, actionspkg.NeedRow),
		).
		BulkActions(
			s.Action("bulk-delete").Label("Delete selected").HiddenIf(schemas.If("role", "=", "manager")).
				Handle(noEffects, actionspkg.NeedSelection),
		).
		SimplePagination().
		Query(func(*request.Ctx) (any, error) { return nil, nil })
}

func modalActions(s *pagebuilder.PageBuilder) []*actionview.ActionBuilder {
	return []*actionview.ActionBuilder{
		s.Action("info").Label("About").Modal("About", s.DisplayText("Modal body").Variant("muted")).Size("sm").Outlined(),
		s.Action("details").Label("Details").Modal("Details", nil, "More info").ModalWidth("4xl").SlideOver(),
		s.Action("copy").Label("Copy").Custom("clipboard", map[string]any{"text": "hi"}).Link(),
		s.EditAction(pagebuilder.EditOpts{
			Form: s.Form("editPost",
				s.Text("title").Label("Title").Required().Rules("max:200"),
				s.Boolean("published").Label("Published"),
			),
			Load: func(*actionview.ActionCtx) (map[string]any, error) {
				return map[string]any{"title": "Hello", "published": true}, nil
			},
			Save:  func(*actionview.ActionCtx) (*actionspkg.Effects, error) { return actionspkg.NewEffects(), nil },
			Title: "Edit post",
		}),
		s.Action("validate").Label("Validate").Modal("Validate", s.Stack(
			s.Action("runValidation").Label("Check").Color("primary").Handle(func(*actionview.ActionCtx) (actionspkg.Outcome, error) {
				return actionspkg.NewEffects().HaltModal("Title is required."), nil
			}, actionspkg.NeedForm),
		)),
		s.CreateAction(pagebuilder.CreateOpts{
			Form:          s.Form("createPost", s.Text("title").Label("Title").Required()),
			Store:         func(*actionview.ActionCtx) (*actionspkg.Effects, error) { return actionspkg.NewEffects(), nil },
			DefaultRecord: map[string]any{"title": ""},
		}),
		s.ViewAction(pagebuilder.ViewOpts{
			Load: func(*actionview.ActionCtx) (map[string]any, error) { return map[string]any{"title": "Hello"}, nil },
			Body: s.DisplayValue(nil).Field("title"),
		}),
	}
}

func wireKitchenSink(t *testing.T) any {
	t.Helper()
	ctx := request.NewCtx(nil)
	ctx.Can = func(ability string, _ ...any) bool { return ability == "kitchen-sink-edit" }
	wired, err := wire.Materialize(ctx, kitchenSink(pagebuilder.NewPageBuilder(ctx)))
	if err != nil {
		t.Fatalf("wire: %v", err)
	}
	// Round-trip through JSON so numbers and lists compare like the fixture's.
	raw, err := json.Marshal(wired)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}

	return out
}

func TestKitchenSinkMatchesSchema(t *testing.T) {
	compiler := jsonschema.NewCompiler()
	schema, err := compiler.Compile(filepath.Join(contracts, "structure.schema.json"))
	if err != nil {
		t.Fatalf("compile schema: %v", err)
	}
	if err := schema.Validate(wireKitchenSink(t)); err != nil {
		t.Fatalf("kitchen sink violates the schema: %v", err)
	}
}

func TestKitchenSinkMatchesFixture(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(contracts, "fixtures", "kitchen-sink.json"))
	if err != nil {
		t.Fatal(err)
	}
	var want any
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	got := wireKitchenSink(t)
	if os.Getenv("UPDATE_KITCHEN_SINK_CONTRACT") == "1" {
		encoded, err := json.MarshalIndent(got, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(contracts, "fixtures", "kitchen-sink.json"), append(encoded, '\n'), 0644); err != nil {
			t.Fatal(err)
		}
	}
	diffs := []string{}
	diffJSON("$", want, got, &diffs)
	if len(diffs) > 0 {
		if len(diffs) > 40 {
			diffs = append(diffs[:40], "…")
		}
		t.Fatalf("kitchen sink drifted from the PHP fixture:\n%s", strings.Join(diffs, "\n"))
	}
}

// diffJSON lists every path where two decoded JSON values differ (key order ignored).
func diffJSON(path string, want, got any, out *[]string) {
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			*out = append(*out, path+": want object, got "+short(got))
			return
		}
		for key, wv := range w {
			gv, present := g[key]
			if !present {
				*out = append(*out, path+"."+key+": missing")
				continue
			}
			diffJSON(path+"."+key, wv, gv, out)
		}
		for key := range g {
			if _, present := w[key]; !present {
				*out = append(*out, path+"."+key+": unexpected "+short(g[key]))
			}
		}
	case []any:
		g, ok := got.([]any)
		if !ok || len(g) != len(w) {
			*out = append(*out, path+": want list of "+short(len(w))+", got "+short(got))
			return
		}
		for i := range w {
			diffJSON(path+"["+short(i)+"]", w[i], g[i], out)
		}
	default:
		if !reflect.DeepEqual(want, got) {
			*out = append(*out, path+": want "+short(want)+", got "+short(got))
		}
	}
}

func short(v any) string {
	raw, _ := json.Marshal(v)
	if len(raw) > 120 {
		return string(raw[:120]) + "…"
	}

	return string(raw)
}

func TestKeyValueEntriesKeepTheirOrder(t *testing.T) {
	s := pagebuilder.NewPageBuilder(nil)
	wired, err := wire.Materialize(nil, s.DisplayKeyValue(schemas.KV("Zeta", 1), schemas.KV("Alpha", "two")))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(wired)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"entries":{"Zeta":1,"Alpha":"two"}`) {
		t.Fatalf("entries lost their order: %s", raw)
	}
}

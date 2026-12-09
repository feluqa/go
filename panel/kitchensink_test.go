package admin_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"go.feluqa.numerimondes.com/panels/admin"
)

const contracts = "../../contracts"

// kitchenSink is a line-for-line port of packages/php/tests/Fixtures/KitchenSinkPage.php.
func kitchenSink(s *admin.S) any {

	return s.Stack(
		s.DisplayText("Kitchen sink").Variant("heading"),
		s.DisplayText("Every node kind the PHP DSL can emit.").Variant("muted"),
		s.DisplayDivider(),
		s.Section(
			s.DisplayValue("active").Badge(admin.Badges{"active": {Label: "Active", Color: "success"}}),
			s.DisplayValue(true).Boolean(admin.BooleanStyle{TrueColor: "success"}),
			s.DisplayValue("shipped").Icon(admin.IconMap{"shipped": {Icon: "truck", Color: "success"}}),
			s.DisplayValue(12345).Money("USD"),
			s.DisplayValue("2024-03-15 10:30:00").Date("Y-m-d"),
			s.DisplayValue(1234.5).Number(2),
			s.DisplayValue(nil).Field("title"),
			s.DisplayImage("/img/cover.png").Alt("Cover").Caption("Figure 1"),
			s.DisplayImage("/img/avatar.png").Circular(),
			s.DisplayImage("/img/thumb.png").Square(),
			s.DisplayImage("/files/report.pdf").AsLink(),
			s.DisplayRichtext(lexicalHello()),
			s.DisplayKeyValue(admin.KV("SKU", "A-1"), admin.KV("Weight", "2kg")),
		).Title("Display primitives").Description("Read-only render blocks for detail/show pages.").
			Icon("monitor").Collapsible().Columns(admin.Cols(2)),
		s.Grid(admin.Breakpoints{SM: 1, MD: 2, LG: 4},
			s.Stat("Revenue").Value(42).Delta("+8%", "up").Icon("dollar-sign").Tooltip("Monthly revenue").
				URL("/admin/orders").HiddenIf(admin.If("period", "=", "all")),
			s.Stat("Signups").Value(func(*admin.Ctx, map[string]any) (any, error) { return 7, nil }).Params(
				s.Select("range").Set("options", []map[string]any{
					{"value": "7d", "label": "7 days"}, {"value": "30d", "label": "30 days"},
				}).Default("7d"),
			),
			s.Chart("byMonth", "line").Data([]map[string]any{{"month": "Jan", "count": 3}}).
				Series(map[string]any{"dataKey": "count", "label": "Posts"}).XKey("month"),
			s.Chart("byStatus", "donut").NameKey("status").Query(noRows).HiddenIf(admin.If("view", "!=", "status")),
			s.Chart("byInterval", "bar").XKey("period").Query(noRows).Params(
				s.Select("interval").Set("options", []map[string]any{
					{"value": "day", "label": "Day"}, {"value": "week", "label": "Week"}, {"value": "month", "label": "Month"},
				}).Default("day"),
				s.Date("from"),
			),
		),
		s.Section(
			s.List("recent").Items(func(*admin.Ctx) ([]*admin.ListItem, error) {
				return []*admin.ListItem{
					s.ListItem("Home").Meta("2h").URL("/admin/pages/1").OpenURLInNewTab(),
					s.ListItem("About").Color("success").URL("/admin/pages/2"),
				}, nil
			}),
		).Title("Recently updated").URL("https://example.com/changelog").OpenURLInNewTab().
			Actions(s.Action("openRecent").Label("Open pages").URL("/admin/pages").Link()),
		s.Section(postForm(s)).Title("Form").Icon("file-text", "right").
			Aside(s.DisplayText("Fill every field to see full validation coverage.").Variant("muted")),
		s.Tabs(
			s.Tab("Main").Name("main").Body(s.DisplayText("Tab body").Variant("subheading")).Icon("star").Badge("3").Active(),
			s.Tab("More").Name("more").Body(s.DisplayText("Second tab").Variant("muted")),
			s.Tab("Grid").Name("grid").Children(
				s.DisplayText("Left").Variant("body"), s.DisplayText("Right").Variant("body"),
			).Columns(admin.Cols(2)),
		).Name("content"),
		postsTable(s),
		s.ActionsRow(modalActions(s)...),
		s.Collapsible("Advanced options", s.Text("meta_title").Label("Meta title")),
		s.Aside(s.Text("sidebar_note").Label("Note")),
		s.ActionGroup("Publish actions",
			s.Action("publish").Label("Publish").URL("/admin/posts/publish"),
			s.Action("preview").Label("Preview").URL("/admin/posts/preview").OpenURLInNewTab(),
			s.Action("archive").Label("Archive").Handle(noEffects, admin.NeedRow),
		),
		s.Flex(s.Text("flex_a"), s.Text("flex_b")).Direction("row").Justify("between").Align("center").Gap(4).Wrap(),
		s.Row(s.Logo(), s.NavMenu(), s.Spacer(), s.LocaleSwitcher(), s.Notifications(), s.UserMenu()).
			Gap(2).Class("items-center"),
		s.Flex(s.UnsavedIndicator(), s.UnsavedIndicator("Custom label")),
	)
}

func noRows(*admin.Ctx, map[string]any) ([]map[string]any, error) { return nil, nil }

func noEffects(*admin.ActionCtx) (admin.Outcome, error) { return admin.NewEffects(), nil }

func noSave(*admin.ActionCtx, admin.Row, any) (*admin.Effects, error) { return nil, nil }

func lexicalHello() map[string]any {
	text := map[string]any{"detail": 0, "format": 0, "mode": "normal", "style": "", "text": "Hello", "type": "text", "version": 1}
	paragraph := map[string]any{"children": []any{text}, "direction": "ltr", "format": "", "indent": 0, "type": "paragraph", "version": 1}

	return map[string]any{"root": map[string]any{"children": []any{paragraph}, "direction": "ltr", "format": "", "indent": 0, "type": "root", "version": 1}}
}

func postForm(s *admin.S) *admin.FormBuilder {
	return s.Form("post",
		s.Text("title").Label("Title").Prefix("Post").Suffix("title").Required().Rules("max:200").
			ColumnSpan(admin.Breakpoints{SM: 1, MD: 2}),
		s.Otp("auth_code").Label("Code").Length(6).Rules("digits:6"),
		s.Textarea("body").Label("Body").HelperText("Supports Markdown.").Tooltip("Write the post body here."),
		s.Number("rating").Suffix("stars").Step(0.01).Rules("integer|min:0|max:5").ColumnStart(admin.Cols(2)),
		s.Boolean("published"),
		s.Radio("priority").Label("Priority").Inline().Options(
			admin.Choice{Value: "low", Label: "Low", Description: "No rush"},
			admin.Choice{Value: "high", Label: "High", Description: "Time sensitive", Disabled: true},
		),
		s.Radio("archived").Label("Archived").Boolean(),
		s.Date("publishedAt").HiddenIf(admin.If("published", "=", false)),
		s.Daterange("promo_window").Label("Promo window").DependsOn("title").
			DisabledRanges(func(_ *admin.Ctx, deps map[string]string) ([]admin.DayRange, error) {
				from := "2026-11-01"
				if deps["title"] == "Hello" {
					from = "2026-12-01"
				}

				return []admin.DayRange{{To: "2026-01-31"}, {From: "2026-06-10", To: "2026-06-20"}, {From: from}}, nil
			}),
		s.Time("opensAt").Label("Opening time").MinuteStep(15),
		s.Time("closesAt").Label("Closing time").Seconds().SecondStep(5),
		s.Text("video_url").InputMode("url").HiddenIf(admin.If("type", "!=", "video")),
		s.Text("company_name").Label("Company name").RequiredIf(admin.If("type", "=", "company")),
		s.Text("caption").DisabledIf(admin.CondAll(admin.CondEq("status", "archived"), admin.CondEmpty("published_at"))),
		s.Select("role").Prefix("Role").Set("options", []map[string]any{{"value": "admin", "label": "Admin"}}).Rules("in:admin,editor"),
		s.Select("permissions").Options(admin.Opt("read", "Read"), admin.Opt("write", "Write"), admin.Opt("delete", "Delete")).
			Multiple().Rules("in:read,write,delete").
			Creatable([]admin.Field{s.Text("name").Label("Permission name").Required()},
				func(_ *admin.Ctx, v map[string]any) (admin.Choice, error) {
					return admin.Opt(v["name"], admin.ToString(v["name"])), nil
				}),
		s.Select("car_id").Searchable().Options(
			admin.Choice{Value: 12, Label: "Toyota Camry", Display: &admin.ChoiceDisplay{
				Image: "https://cdn.example.com/cars/12.jpg", Subtitle: "Sedan · AA1234BB · black",
			}},
			admin.Opt(13, "No car"),
		),
		s.Select("plan").Options(
			admin.Choice{Value: "pro", Label: "Pro — $49/mo", Display: &admin.ChoiceDisplay{HTML: "<b>Pro</b> <s>$99</s> $49/mo"}},
		),
		s.Text("intro").Translatable(),
		s.Slug("slug").Set("fromField", "title").Rules("regex:/^[a-z0-9-]+$/"),
		s.Richtext("content").Set("placeholder", "Start typing…").Embeds(
			admin.NewEmbed("callout").Label("Callout").Icon("info").Summary("title").
				Fields(s.Text("title").Required(), s.Textarea("text")),
		),
		s.Upload("attachment").Label("Attachment").Disk("public").Directory("docs").Visibility("public").
			Accept("image/*").MaxSize(5*1024*1024).ConvertTo("webp").Quality(80).
			CropAspects("16:9", "free").CropCircle(),
		s.Upload("gallery").Label("Gallery").Disk("public").Directory("gallery").Accept("image/*").
			MaxSize(5*1024*1024).Multiple().MaxFiles(5).Reorderable(),
		s.Relation("category_id").LabelKey("name").Searchable().
			Query(func(*admin.Ctx, map[string]string) (any, error) { return nil, nil }).
			Creatable([]admin.Field{s.Text("name").Label("Name").Required()},
				func(_ *admin.Ctx, v map[string]any, _ map[string]string) (map[string]any, error) {
					return map[string]any{"id": 1, "name": v["name"]}, nil
				}),
		s.Repeater("sections").Rules("array|max:10").MinItems(1).DefaultItems(2).
			Set("fields", []any{s.Text("heading").Required(), s.Textarea("text")}),
		s.Repeater("menu").Collapsible().Summary("label").Set("fields", []any{
			s.Text("label").Required(),
			s.Repeater("children").Collapsible().Summary("label").Set("fields", []any{s.Text("label").Required()}),
		}),
		s.CheckboxList("tags").Options(admin.Opt("news", "News"), admin.Opt("guide", "Guide")).Rules("array"),
		s.ToggleButtons("visibility").Options(admin.Opt("public", "Public"), admin.Opt("private", "Private")).
			Rules("in:public,private"),
		s.ToggleButtons("channels").Options(admin.Opt("email", "Email"), admin.Opt("sms", "SMS")).
			Multiple().Rules("array"),
		s.Slider("score").Min(0).Max(10).Step(1).Rules("min:0|max:10"),
		s.LiveRegion("titlePreview").DependsOn("title").
			Render(func(_ *admin.Ctx, deps map[string]string, r *admin.S) ([]admin.Node, error) {
				title := deps["title"]
				if title == "" {
					title = "No title yet"
				}

				return []admin.Node{r.DisplayText(title).Variant("muted")}, nil
			}),
		s.ActionsRow(
			s.Action("save").Label("Save").Color("primary").Keybinding("mod+s").Submit(),
			s.Action("cancel").Label("Cancel").URL("/admin/posts"),
		),
	).Record(map[string]any{"title": "Hello"}).OnSubmit(func(ctx *admin.ActionCtx, _ map[string]any) (admin.Outcome, error) { return noEffects(ctx) })
}

func postsTable(s *admin.S) *admin.TableBuilder {
	statusOptions := []admin.Choice{admin.Opt("draft", "Draft"), admin.Opt("published", "Published")}

	return s.Table("posts").Columns(
		admin.Col("title").Label("Title").Kind("text").Sticky().IndividuallySearchable().NoWrap().Description("Headline"),
		admin.Col("views").Label("Views").Kind("text"),
		admin.Col("published_at").Time("H:i").Label("Published time"),
		admin.Col("cover").Image().Circular().Alt("Avatar"),
		admin.Col("brand_color").Color().Rounded().Label("Color"),
		admin.Col("excerpt").Label("Excerpt").LineClamp(2).Export(admin.ColumnExport{Label: "Summary", Disabled: true}),
		admin.Col("amount").Money("USD").Summarize(
			admin.SummarySum("Total"), admin.SummaryCount(),
			admin.SummaryCustom(func(*admin.Ctx, any) (any, error) { return "n/a", nil }, "Note"),
		),
		admin.Col("status").Badge(admin.Badges{"in_progress": {Label: "In progress", Color: "warning"}}),
		admin.Col("published").Label("Published").Toggle().
			OnSave(func(*admin.ActionCtx, admin.Row, any) (*admin.Effects, error) {
				return admin.NewEffects().RefreshTable("posts"), nil
			}),
		admin.Col("title_edit").Label("Title (editable)").TextInput().Rules("required|max:200").OnSave(noSave),
		admin.Col("status_edit").Label("Status (editable)").SelectColumn().Options(statusOptions...).
			Rules("required|in:draft,published").OnSave(noSave),
		admin.Col("price").Label("Price (editable)").NumberInput().Step("0.01").Suffix("USD").
			Rules("required|numeric|min:0").OnSave(noSave),
		admin.Col("rank").Number().Prefix("#").Label("Rank"),
		admin.Col("view").Label("View").Link(func(row admin.Row) string {
			return "/admin/posts/" + admin.ToString(row["id"])
		}, true, "external-link"),
		admin.Col("car").Label("Авто").Group(admin.Col("car_name").Emphasized(), admin.Col("car_plate").Muted()),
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
			s.Action("createPost").Label("New post").Icon("pencil").URL("/admin/posts/create"),
			s.ExportAction(admin.ExportOpts{Filename: "posts"}),
		).
		RecordURL(func(admin.Row) string { return "/admin/posts/1" }).
		OpenRecordURLInNewTab().
		DefaultSort("views", "desc").
		Reorderable("sort_order").
		Groups("views", admin.GroupOpts{Collapsed: true}).
		Tabs(
			admin.NewTab("all"),
			admin.NewTab("published").Label("Published").Icon("check").Tooltip("Published posts").
				Description("Live posts visible to readers").Query(func(_ *admin.Ctx, q any) (any, error) { return q, nil }).Count(),
		).
		RowActions(
			s.Action("edit").Label("Edit").Icon("pencil").Tooltip("Edit this record").
				HiddenIf(admin.If("published", "=", true)).Authorize("kitchen-sink-edit").Handle(noEffects, admin.NeedRow),
			s.Action("delete").Label("Delete").Color("danger").Icon("trash").
				DisabledIf(admin.If("locked", "truthy")).Confirm("Delete?", "No undo.").Handle(noEffects, admin.NeedRow),
		).
		BulkActions(
			s.Action("bulk-delete").Label("Delete selected").HiddenIf(admin.If("role", "=", "manager")).
				Handle(noEffects, admin.NeedSelection),
		).
		SimplePagination().
		Query(func(*admin.Ctx) (any, error) { return nil, nil })
}

func modalActions(s *admin.S) []*admin.ActionBuilder {
	return []*admin.ActionBuilder{
		s.Action("info").Label("About").Modal("About", s.DisplayText("Modal body").Variant("muted")).Size("sm").Outlined(),
		s.Action("details").Label("Details").Modal("Details", nil, "More info").ModalWidth("4xl").SlideOver(),
		s.Action("copy").Label("Copy").Custom("clipboard", map[string]any{"text": "hi"}).Link(),
		s.EditAction(admin.EditOpts{
			Form: s.Form("editPost",
				s.Text("title").Label("Title").Required().Rules("max:200"),
				s.Boolean("published").Label("Published"),
			),
			Load: func(*admin.ActionCtx) (map[string]any, error) {
				return map[string]any{"title": "Hello", "published": true}, nil
			},
			Save:  func(*admin.ActionCtx) (*admin.Effects, error) { return admin.NewEffects(), nil },
			Title: "Edit post",
		}),
		s.Action("validate").Label("Validate").Modal("Validate", s.Stack(
			s.Action("runValidation").Label("Check").Color("primary").Handle(func(*admin.ActionCtx) (admin.Outcome, error) {
				return admin.NewEffects().HaltModal("Title is required."), nil
			}, admin.NeedForm),
		)),
		s.CreateAction(admin.CreateOpts{
			Form:          s.Form("createPost", s.Text("title").Label("Title").Required()),
			Store:         func(*admin.ActionCtx) (*admin.Effects, error) { return admin.NewEffects(), nil },
			DefaultRecord: map[string]any{"title": ""},
		}),
		s.ViewAction(admin.ViewOpts{
			Load: func(*admin.ActionCtx) (map[string]any, error) { return map[string]any{"title": "Hello"}, nil },
			Body: s.DisplayValue(nil).Field("title"),
		}),
	}
}

func wireKitchenSink(t *testing.T) any {
	t.Helper()
	ctx := admin.NewCtx(nil)
	ctx.Can = func(ability string, _ ...any) bool { return ability == "kitchen-sink-edit" }
	wired, err := admin.Materialize(ctx, kitchenSink(admin.NewS(ctx)))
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
	s := admin.NewS(nil)
	wired, err := admin.Materialize(nil, s.DisplayKeyValue(admin.KV("Zeta", 1), admin.KV("Alpha", "two")))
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

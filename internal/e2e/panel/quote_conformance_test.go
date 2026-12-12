package panel_test

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"testing"

	"feluqa.com/actions"
	"feluqa.com/forms"
	"feluqa.com/mcp"
	"feluqa.com/panel"
	actionview "feluqa.com/panel/dsl/actions"
	"feluqa.com/panel/dsl/wire"
	"feluqa.com/panel/page"
	"feluqa.com/panel/request"
	"feluqa.com/schemas"
	"feluqa.com/testkit"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/laraveltest"
	"go.laravel.com/web"
)

type quoteLineInput struct {
	Product string `json:"product"`
}

type quoteInput struct {
	CustomerType string           `json:"customer_type"`
	Company      *string          `json:"company"`
	Account      string           `json:"account"`
	Currency     string           `json:"currency"`
	Lines        []quoteLineInput `json:"lines"`
}

func TestQuoteConformance(t *testing.T) {
	var received []quoteInput
	quotePage := &page.Page{
		Path: "quote", Title: "Quote",
		View: func(s *page.PageBuilder, _ *page.PageCtx) (wire.Node, error) {
			business := schemas.CondEq("customer_type", "business")
			customer := s.Select("customer_type").Label("Customer type").Required().
				Options(forms.Opt("person", "Person"), forms.Opt("business", "Business"))
			account := s.Select("account").Label("Account").Required().DependsOn("customer_type").
				Search(func(_ *request.Ctx, lookup forms.OptionLookup) ([]forms.Choice, error) {
					if lookup.Deps["customer_type"] == "business" {
						return []forms.Choice{forms.Opt("business-1", "Business account")}, nil
					}
					return []forms.Choice{forms.Opt("person-1", "Personal account")}, nil
				})
			return s.FormFor[quoteInput]("quote", customer,
				s.Text("company").Label("Company").HiddenIf(schemas.CondNot(business)).
					RequiredIf(business).OmitIf(schemas.CondNot(business)),
				account,
				s.Text("currency").Label("Currency").Default("MAD").
					LockedUsing(func(*request.Ctx) (any, error) { return "MAD", nil }),
				s.Repeater("lines").Fields(s.Text("product").Required()).MaxItems(3),
				s.Action("save").Submit("quote"),
			).OnSubmit(func(_ *actionview.ActionCtx, in quoteInput) (actions.Outcome, error) {
				received = append(received, in)
				return actions.NewEffects().Notify("Quote saved"), nil
			}), nil
		},
	}
	p := &panel.Panel{Prefix: "/panel", AllowGuests: true, Pages: []*page.Page{quotePage}}
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{panel.New(p), mcp.New(p, mcp.Config{
			Authenticate: func(*web.Request) any { return "quote-agent" },
		})},
		Middleware: func(m *laravel.Middleware, _ *config.Config) { m.Web.Append(inertia.Middleware{}) },
	}, laraveltest.Env(map[string]string{"SESSION_DRIVER": "memory", "INERTIA_SSR": "false"}))
	visit := testkit.New(t, client.Client, "/panel").Page("quote").AssertOK().AssertTitle("Quote").AssertFieldDisabled("currency")
	var envelope struct {
		Component string `json:"component"`
		Props     struct {
			Structure json.RawMessage           `json:"structure"`
			Data      map[string]map[string]any `json:"data"`
		} `json:"props"`
	}
	if err := json.Unmarshal([]byte(visit.Response().Body), &envelope); err != nil ||
		envelope.Component != "feluqa/panel/Page" || !json.Valid(envelope.Props.Structure) ||
		envelope.Props.Data["quote"]["currency"] != "MAD" {
		t.Fatalf("invalid Inertia quote response: %v", err)
	}
	payload := visit.Response().JSON.(map[string]any)["props"]
	compiler := jsonschema.NewCompiler()
	contract := filepath.Join("..", "..", "..", "frontend", "src", "runtime", "contract.schema.json")
	schema, err := compiler.Compile(contract + "#/$defs/PanelPageProps")
	if err != nil {
		t.Fatal(err)
	}
	if err := schema.Validate(payload); err != nil {
		t.Fatal(err)
	}
	optionsURL := visit.URL("selectOptions", "account")
	client.PostJSON(optionsURL, map[string]any{"search": "", "deps": map[string]any{"customer_type": "business"}}).
		AssertOK().AssertJSON(map[string]any{"options": []map[string]any{{"value": "business-1", "label": "Business account"}}})
	client.PostJSON(optionsURL, map[string]any{"search": []string{"wrong type"}}).AssertStatus(http.StatusUnprocessableEntity)
	visit.Form("quote").Fill(testkit.Bag{"customer_type": "business", "account": "business-1"}).
		Submit().AssertHasErrors("company")
	visit.Form("quote").Fill(testkit.Bag{
		"customer_type": "person", "company": "submitted behind the hidden field",
		"account": "person-1", "currency": "USD", "lines": []any{map[string]any{"product": "Test"}},
	}).Submit().AssertHasNoErrors().AssertNotified("Quote saved")
	if len(received) != 1 || received[0].Company != nil || received[0].Currency != "MAD" ||
		len(received[0].Lines) != 1 || received[0].Lines[0].Product != "Test" {
		t.Fatalf("unexpected typed input: %+v", received)
	}
	result := client.PostJSON("/api/panel/mcp", map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]any{"name": "execute", "arguments": map[string]any{
			"id":   "quote:quote",
			"form": map[string]any{"customer_type": "person", "account": "person-1", "currency": "USD"},
		}},
	}).AssertOK()
	if len(received) != 2 || received[1].Currency != "MAD" || !strings.Contains(result.Body, "Quote saved") {
		t.Fatalf("MCP did not reach the shared quote handler: %s", result.Body)
	}
}

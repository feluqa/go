package mcp_test

import "go.feluqa.numerimondes.com/panel/request"
import pagebuilder "go.feluqa.numerimondes.com/panel/page"
import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"go.feluqa.numerimondes.com/mcp"
	panelpkg "go.feluqa.numerimondes.com/panel"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/web"
)

func panel(paths ...string) *panelpkg.Panel {
	p := &panelpkg.Panel{Prefix: "/panel", AllowGuests: true}
	for _, path := range paths {
		p.Pages = append(p.Pages, &pagebuilder.Page{Path: path})
	}

	return p
}

func start(server *mcp.Server) error {
	_, err := laravel.New(laravel.Options{Config: laraveltest.Config(), Env: config.NewEnv(nil), Packages: []laravel.Package{server}})

	return err
}

func TestAServerWithoutAuthenticateDoesNotStart(t *testing.T) {
	err := start(mcp.New(panel("posts"), mcp.Config{}))
	if err == nil || !strings.Contains(err.Error(), "Authenticate is required") {
		t.Fatalf("got %v", err)
	}
}

func TestAPageOnTheMCPPathDoesNotStart(t *testing.T) {
	err := start(mcp.New(panel("mcp"), mcp.Config{Authenticate: func(*web.Request) any { return nil }}))
	if err == nil || !strings.Contains(err.Error(), "collides with the MCP server") {
		t.Fatalf("got %v", err)
	}
}

func TestAGuestTokenAnswers401(t *testing.T) {
	p := panel("posts")
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{
		panelpkg.New(p),
		mcp.New(p, mcp.Config{Authenticate: func(*web.Request) any { return nil }}),
	}})

	client.PostJSON("/api/panel/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}).AssertUnauthorized()
}

// A panel gate's refusal keeps its status on MCP; any other gate error is a
// failure (500), not a refusal.
func TestAGateErrorIsAFailureNotARefusal(t *testing.T) {
	p := panel("posts")
	p.Gates = []panelpkg.PanelGate{func(_ *web.Request, user any) error {
		switch user {
		case "banned":
			return &request.HTTPError{Status: http.StatusForbidden, Message: "No access."}
		case "hidden":
			return auth.DenyAsNotFound()
		case "statusless":
			return &request.HTTPError{Message: "No access."}
		case "broken":
			return errors.New("database down")
		}

		return nil
	}}
	var reported []error
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{
		panelpkg.New(p),
		mcp.New(p, mcp.Config{
			Authenticate: func(r *web.Request) any { return r.Header.Get("X-User") },
			Report:       func(err error) { reported = append(reported, err) },
		}),
	}})
	ping := map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}

	client.WithHeader("X-User", "banned").PostJSON("/api/panel/mcp", ping).AssertForbidden()
	client.WithHeader("X-User", "hidden").PostJSON("/api/panel/mcp", ping).AssertNotFound()
	client.WithHeader("X-User", "statusless").PostJSON("/api/panel/mcp", ping).AssertForbidden()
	client.WithHeader("X-User", "broken").PostJSON("/api/panel/mcp", ping).AssertStatus(http.StatusInternalServerError)
	if len(reported) != 1 || !strings.Contains(reported[0].Error(), "database down") {
		t.Errorf("reported %v", reported)
	}
	client.WithHeader("X-User", "ada").PostJSON("/api/panel/mcp", ping).AssertOK()
}

func rpc(method string, params map[string]any) map[string]any {
	return map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params}
}

// A host tool sits beside search, query and execute; a read-only caller sees
// and runs only the tools that change nothing.
func TestHostToolsAndAReadOnlyCaller(t *testing.T) {
	p := panel("posts")
	var ran []string
	tool := func(name string, readOnly bool) mcp.Tool {
		return mcp.Tool{Name: name, Description: name, ReadOnly: readOnly, Call: func(_ *web.Request, args map[string]any) (any, error) {
			ran = append(ran, name)

			return map[string]any{"got": args["x"]}, nil
		}}
	}
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{
		panelpkg.New(p),
		mcp.New(p, mcp.Config{
			Authenticate: func(r *web.Request) any { return r.Header.Get("X-User") },
			ReadOnly:     func(_ *web.Request, user any) bool { return user == "reader" },
			Tools:        []mcp.Tool{tool("site_describe", true), tool("site_save", false)},
		}),
	}})

	names := func(user string) string {
		body := client.WithHeader("X-User", user).PostJSON("/api/panel/mcp", rpc("tools/list", nil)).AssertOK().Body
		var out []string
		for _, name := range []string{"search", "query", "execute", "site_describe", "site_save"} {
			if strings.Contains(body, `"name":"`+name+`"`) {
				out = append(out, name)
			}
		}

		return strings.Join(out, ",")
	}
	if got := names("ada"); got != "search,query,execute,site_describe,site_save" {
		t.Errorf("writer sees %s", got)
	}
	if got := names("reader"); got != "search,query,site_describe" {
		t.Errorf("reader sees %s", got)
	}

	call := func(user, name string) string {
		return client.WithHeader("X-User", user).PostJSON("/api/panel/mcp",
			rpc("tools/call", map[string]any{"name": name, "arguments": map[string]any{"x": 1}})).AssertOK().Body
	}
	if body := call("ada", "site_save"); !strings.Contains(body, `{\"got\":1}`) {
		t.Errorf("site_save answered %s", body)
	}
	if body := call("reader", "site_save"); !strings.Contains(body, `"isError":true`) || !strings.Contains(body, "may only read") {
		t.Errorf("reader site_save answered %s", body)
	}
	if body := call("reader", "execute"); !strings.Contains(body, "may only read") {
		t.Errorf("reader execute answered %s", body)
	}
	call("reader", "site_describe")
	if strings.Join(ran, ",") != "site_save,site_describe" {
		t.Errorf("ran %v", ran)
	}
}

// NoPanelTools serves only the host's tools: search, query and execute are
// neither listed nor callable, and the instructions are the host's.
func TestNoPanelToolsServesOnlyTheHostTools(t *testing.T) {
	p := panel("posts")
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{
		panelpkg.New(p),
		mcp.New(p, mcp.Config{
			Authenticate: func(*web.Request) any { return "ada" },
			NoPanelTools: true,
			Instructions: "Use site_describe first.",
			Tools: []mcp.Tool{{Name: "site_describe", ReadOnly: true, Call: func(*web.Request, map[string]any) (any, error) {
				return map[string]any{"ok": true}, nil
			}}},
		}),
	}})
	list := client.PostJSON("/api/panel/mcp", rpc("tools/list", nil)).AssertOK().Body
	if strings.Contains(list, `"name":"search"`) || strings.Contains(list, `"name":"execute"`) || !strings.Contains(list, `"name":"site_describe"`) {
		t.Errorf("tools/list = %s", list)
	}
	if body := client.PostJSON("/api/panel/mcp", rpc("tools/call", map[string]any{"name": "search", "arguments": map[string]any{}})).AssertOK().Body; !strings.Contains(body, "Unknown tool") {
		t.Errorf("search answered %s", body)
	}
	if body := client.PostJSON("/api/panel/mcp", rpc("initialize", nil)).AssertOK().Body; !strings.Contains(body, "Use site_describe first.") {
		t.Errorf("initialize = %s", body)
	}
}

// With NoPanelTools and no Instructions the default names none of the
// tools it does not serve.
func TestNoPanelToolsDefaultInstructionsNameNoPanelTool(t *testing.T) {
	p := panel("posts")
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{
		panelpkg.New(p),
		mcp.New(p, mcp.Config{Authenticate: func(*web.Request) any { return "ada" }, NoPanelTools: true}),
	}})
	body := client.PostJSON("/api/panel/mcp", rpc("initialize", nil)).AssertOK().Body
	if strings.Contains(body, "search") || strings.Contains(body, "execute") || !strings.Contains(body, "instructions") {
		t.Errorf("initialize = %s", body)
	}
}

func TestAToolNamedTwiceDoesNotStart(t *testing.T) {
	noop := func(*web.Request, map[string]any) (any, error) { return nil, nil }
	err := start(mcp.New(panel("posts"), mcp.Config{
		Authenticate: func(*web.Request) any { return nil },
		Tools:        []mcp.Tool{{Name: "query", Call: noop}},
	}))
	if err == nil || !strings.Contains(err.Error(), `tool "query" is declared twice`) {
		t.Fatalf("got %v", err)
	}
}

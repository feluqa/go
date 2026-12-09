// Package mcp serves a feluqa panel panel to AI agents over the Model Context
// Protocol: search, query and execute tools over the panel's pages, acting as
// the user Authenticate returns, with exactly that user's permissions. Install
// it beside the panel in bootstrap/app.go:
//
//	panel := panelpkg.Panel()
//	Packages: []laravel.Package{
//		panelpkg.New(panel),
//		mcp.New(panel, mcp.Config{Authenticate: tokenUser}),
//	},
//
// The endpoint is POST /api/{prefix}/{path} in the API group: no session, no
// CSRF; the agent's token is its auth.
//
// Config.Tools adds the host's own tools beside the three (a package can offer
// task tools, e.g. a whole page in one call), and Config.ReadOnly marks a
// caller who may only read: execute and the tools not marked ReadOnly are
// hidden from it and refused.
package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"go.feluqa.numerimondes.com/internal/agent"
	panelpkg "go.feluqa.numerimondes.com/panel"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Config is the MCP server's auth and settings.
type Config struct {
	// Authenticate is the user the agent acts as, from its token; nil answers 401.
	// Repeat the panel's role checks here; a page's own rule stays in Page.Authorize.
	Authenticate func(r *web.Request) any
	// WithUser puts the authenticated user where the host's own code reads it, e.g.
	// auth.WithUser(ctx, user.(*models.User)): the MCP route has no session.
	WithUser func(ctx context.Context, user any) context.Context
	// Path is the endpoint under the panel prefix on the app's API routes, which
	// carry their own /api prefix: default "mcp", so a panel at /panel serves
	// /api/panel/mcp.
	Path string
	// AllowedOrigins are browser origins that may call the endpoint; a request
	// without Origin passes.
	AllowedOrigins []string
	// FetchRemote downloads the {url} an agent sends for an upload field; nil keeps
	// upload fields off MCP. It owns the SSRF policy (see PublicOnlyFetch).
	FetchRemote FetchRemote
	// Report receives unexpected tool failures; default slog. The agent gets a generic message.
	Report func(err error)
	// Tools are the host's own tools beside search, query and execute, for
	// work a panel page does not express (e.g. a whole document in one call).
	Tools []Tool
	// ReadOnly reports a caller who may only read (e.g. a read-only token):
	// execute and every Tool not marked ReadOnly are left out of tools/list
	// and refused. nil: nobody is read-only.
	ReadOnly func(r *web.Request, user any) bool
	// NoPanelTools leaves search, query and execute out: the server offers only
	// Tools, for a package whose own tools speak its domain (a cms page, not
	// the editor's form). The zero value keeps the panel tools.
	NoPanelTools bool
	// Instructions replace the server's instructions to the agent. Empty
	// keeps the default: the panel tools' guide, or with NoPanelTools a
	// neutral line that names none of them.
	Instructions string
}

// Tool is a host tool. Call runs as the authenticated user (WithUser has
// set the context); an *panelpkg.HTTPError answers like the built-in tools'
// (422 with errors as "Validation failed", 403 as "Forbidden: …"), an error
// with an AgentMessage() string goes back verbatim, any other is reported.
type Tool struct {
	Name, Description string
	// InputSchema is the JSON schema of the arguments; default an empty object.
	InputSchema map[string]any
	// ReadOnly marks a tool that changes nothing: a read-only caller may run it.
	ReadOnly bool
	Call     func(r *web.Request, args map[string]any) (any, error)
}

// readOnlyRefusal is a write tool called by a read-only caller.
type readOnlyRefusal struct{ tool string }

func (e readOnlyRefusal) Error() string { return e.AgentMessage() }
func (e readOnlyRefusal) AgentMessage() string {
	return fmt.Sprintf("Tool %q changes data, and this caller may only read.", e.tool)
}

type readOnlyKey struct{}

func readOnly(r *web.Request) bool { v, _ := r.Context().Value(readOnlyKey{}).(bool); return v }

// FetchRemote downloads a {url} an agent sent for an upload field. It owns the
// SSRF policy: PublicOnlyFetch reaches public addresses only.
type FetchRemote func(ctx context.Context, url string) (*http.Response, error)

// Server is the MCP server of one panel, a laravel.Package.
type Server struct {
	panel  *panelpkg.Panel
	config Config
}

// New returns the MCP server of panelpkg.
func New(panel *panelpkg.Panel, config Config) *Server {
	return &Server{panel: panel, config: config}
}

// Register adds POST /api/{prefix}/{path} to the API group.
func (s *Server) Register(app *laravel.Registrar) error {
	if s.panel == nil {
		return errors.New("mcp: New needs the panel to serve")
	}
	if s.config.Authenticate == nil {
		return errors.New("mcp: Config.Authenticate is required: without it the panel would be served to anyone")
	}
	builtIn := []string{"search", "query", "execute"}
	seen := map[string]bool{}
	for _, tool := range s.config.Tools {
		switch {
		case tool.Name == "" || tool.Call == nil:
			return errors.New("mcp: a Config.Tools entry needs a Name and a Call")
		case slices.Contains(builtIn, tool.Name) || seen[tool.Name]:
			return fmt.Errorf("mcp: tool %q is declared twice", tool.Name)
		}
		seen[tool.Name] = true
	}
	prefix, pages := s.tools().Paths()
	for _, page := range pages {
		if strings.Trim(page, "/") == s.path() {
			return fmt.Errorf("mcp: page %q collides with the MCP server (path %q)", page, s.path())
		}
	}
	app.API(func(route *routing.Router, _ *config.Config) {
		route.Any(prefix+"/"+s.path(), s.serve)
	})

	return nil
}

func (s *Server) tools() agent.Tools { return agent.Of(s.panel) }

func (s *Server) path() string { return strings.Trim(or(s.config.Path, "mcp"), "/") }

// gateRefused answers a panel gate's error as panelpkg.PanelGate says: an
// *panelpkg.HTTPError or an auth.Denial refuses with its status, any other
// error is a failure, reported and answered 500.
func (s *Server) gateRefused(err error) *web.Response {
	var httpErr *panelpkg.HTTPError
	var denial *auth.Denial
	switch {
	case errors.As(err, &httpErr):
		status := http.StatusForbidden
		if httpErr.Status != 0 {
			status = httpErr.Status
		}

		return rpcError(nil, -32001, or(httpErr.Message, "This action is unauthorized."), status)
	case errors.As(err, &denial):
		status := http.StatusForbidden
		if denial.Status != 0 {
			status = denial.Status
		}

		return rpcError(nil, -32001, or(denial.Message, "This action is unauthorized."), status)
	}
	s.report(fmt.Errorf("mcp: panel gate: %w", err))

	return rpcError(nil, -32603, "Internal error.", http.StatusInternalServerError)
}

func (s *Server) report(err error) {
	if s.config.Report != nil {
		s.config.Report(err)

		return
	}
	slog.Error("mcp: tool failed", "error", err)
}

func (s *Server) serve(r *web.Request) *web.Response {
	if r.Method != http.MethodPost {
		return web.NoContent().WithStatus(http.StatusMethodNotAllowed).WithHeader("Allow", "POST")
	}
	if origin := r.Header.Get("Origin"); origin != "" && !s.originAllowed(origin) {
		return rpcError(nil, -32600, fmt.Sprintf("Origin %q is not allowed for this MCP server.", origin), http.StatusForbidden)
	}
	user := s.config.Authenticate(r)
	if isNil(user) {
		return rpcError(nil, -32001, "Unauthenticated.", http.StatusUnauthorized)
	}
	if err := s.panel.Admits(r, user); err != nil {
		return s.gateRefused(err)
	}
	settings := &agent.Settings{FetchRemote: s.config.FetchRemote, Report: s.report}
	ctx := agent.WithCall(r.Context(), user, settings)
	if s.config.WithUser != nil {
		ctx = s.config.WithUser(ctx, user)
	}
	if s.config.ReadOnly != nil && s.config.ReadOnly(r, user) {
		ctx = context.WithValue(ctx, readOnlyKey{}, true)
	}
	r = r.WithContext(ctx)
	raw, err := io.ReadAll(io.LimitReader(r.Body, 16<<20))
	if err != nil {
		return rpcError(nil, -32700, "Invalid JSON-RPC request.", http.StatusOK)
	}

	return s.serveRPC(r, raw)
}

var defaultPort = regexp.MustCompile(`^(http://[^/]+):80$|^(https://[^/]+):443$`)

// normalizeOrigin drops a scheme's default port, as browsers do in Origin.
func normalizeOrigin(origin string) string {
	o := strings.TrimRight(strings.ToLower(origin), "/")

	return defaultPort.ReplaceAllString(o, "$1$2")
}

func (s *Server) originAllowed(origin string) bool {
	return slices.ContainsFunc(s.config.AllowedOrigins, func(allowed string) bool {
		return normalizeOrigin(allowed) == normalizeOrigin(origin)
	})
}

var mcpVersions = []string{"2025-06-18", "2025-03-26", "2024-11-05"}

const mcpInstructions = `An panel panel, acting as the signed-in user with exactly their permissions.
Start with ` + "`search`" + ` to list pages and what each offers; ` + "`search`" + ` with a page (and its params)
for a record page. Read rows with ` + "`query`" + `, then run actions and forms with ` + "`execute`" + `.`

// mcpHostInstructions are the default with NoPanelTools: the panel tools
// are not served, so the guide to them would mislead.
const mcpHostInstructions = `An panel panel, acting as the signed-in user with exactly their permissions. ` +
	`Use the tools listed; each says what it does.`

// instructions are what initialize tells the agent.
func (s *Server) instructions() string {
	switch {
	case s.config.Instructions != "":
		return s.config.Instructions
	case s.config.NoPanelTools:
		return mcpHostInstructions
	}

	return mcpInstructions
}

func rpcError(id any, code int, message string, status int) *web.Response {
	return web.JSON(rpcErrorBody(id, code, message)).WithStatus(status)
}

func rpcErrorBody(id any, code int, message string) map[string]any {
	return map[string]any{"jsonrpc": "2.0", "id": id, "error": map[string]any{"code": code, "message": message}}
}

// serveRPC is streamable HTTP, stateless: one JSON-RPC message or a batch,
// answered as JSON; notifications and client responses alone get 202.
func (s *Server) serveRPC(r *web.Request, raw []byte) *web.Response {
	var parsed any
	if json.Unmarshal(raw, &parsed) != nil {
		return rpcError(nil, -32700, "Invalid JSON-RPC request.", http.StatusOK)
	}
	batch, isBatch := parsed.([]any)
	if !isBatch {
		answer := s.rpcMessage(r, parsed)
		if answer == nil {
			return web.NoContent().WithStatus(http.StatusAccepted)
		}

		return web.JSON(answer)
	}
	if len(batch) == 0 {
		return rpcError(nil, -32600, "Invalid JSON-RPC request.", http.StatusOK)
	}
	answers := []any{}
	for _, message := range batch {
		if answer := s.rpcMessage(r, message); answer != nil {
			answers = append(answers, answer)
		}
	}
	if len(answers) == 0 {
		return web.NoContent().WithStatus(http.StatusAccepted)
	}

	return web.JSON(answers)
}

func (s *Server) rpcMessage(r *web.Request, raw any) map[string]any {
	message, ok := raw.(map[string]any)
	if !ok || message["jsonrpc"] != "2.0" {
		return rpcErrorBody(nil, -32600, "Invalid JSON-RPC request.")
	}
	method, ok := message["method"].(string)
	if !ok {
		_, hasID := message["id"]
		_, hasResult := message["result"]
		_, hasError := message["error"]
		if hasID && (hasResult || hasError) {
			return nil
		}

		return rpcErrorBody(nil, -32600, "Invalid JSON-RPC request.")
	}
	id, hasID := message["id"]
	if !hasID {
		return nil
	}
	params := bag(message["params"])
	result := func(v any) map[string]any { return map[string]any{"jsonrpc": "2.0", "id": id, "result": v} }
	switch method {
	case "initialize":
		version := mcpVersions[0]
		if asked, ok := params["protocolVersion"].(string); ok && slices.Contains(mcpVersions, asked) {
			version = asked
		}

		return result(map[string]any{
			"protocolVersion": version,
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": "Feluqa Host", "version": "1.0.0"},
			"instructions":    s.instructions(),
		})
	case "ping":
		return result(map[string]any{})
	case "tools/list":
		return result(map[string]any{"tools": s.list(r)})
	case "tools/call":
		name, _ := params["name"].(string)
		value, found, err := s.call(r, name, bag(params["arguments"]))
		if !found {
			return rpcErrorBody(id, -32602, fmt.Sprintf("Unknown tool %q.", name))
		}

		return result(s.answer(value, err))
	}

	return rpcErrorBody(id, -32601, fmt.Sprintf("Method %q not found.", method))
}

// list is the tools a caller sees: the panel's, then the host's; a read-only
// caller sees only those that change nothing.
func (s *Server) list(r *web.Request) []any {
	ro := readOnly(r)
	var out []any
	var panel []any
	if !s.config.NoPanelTools {
		panel = s.tools().List()
	}
	for _, tool := range panel {
		if name, _ := bag(tool)["name"].(string); ro && name == "execute" {
			continue
		}
		out = append(out, tool)
	}
	for _, tool := range s.config.Tools {
		if ro && !tool.ReadOnly {
			continue
		}
		schema := tool.InputSchema
		if schema == nil {
			schema = map[string]any{"type": "object", "properties": map[string]any{}}
		}
		out = append(out, map[string]any{
			"name": tool.Name, "description": tool.Description, "inputSchema": schema,
			"annotations": map[string]any{"readOnlyHint": tool.ReadOnly},
		})
	}

	return out
}

// call runs a panel or host tool; a read-only caller is refused the ones
// that change data.
func (s *Server) call(r *web.Request, name string, args map[string]any) (any, bool, error) {
	for _, tool := range s.config.Tools {
		if tool.Name != name {
			continue
		}
		if readOnly(r) && !tool.ReadOnly {
			return nil, true, readOnlyRefusal{name}
		}
		value, err := tool.Call(r, args)

		return value, true, err
	}
	if s.config.NoPanelTools {
		return nil, false, nil
	}
	if readOnly(r) && name == "execute" {
		return nil, true, readOnlyRefusal{name}
	}

	return s.tools().Call(r, name, args)
}

// answer turns outcomes an agent can act on into tool errors with a readable
// message; anything else (and any 5xx) is reported and answered generically.
func (s *Server) answer(value any, err error) map[string]any {
	text := func(v any) map[string]any {
		raw, _ := json.Marshal(v)

		return map[string]any{"content": []any{map[string]any{"type": "text", "text": string(raw)}}}
	}
	fail := func(message string, extra map[string]any) map[string]any {
		body := map[string]any{"message": message}
		for k, v := range extra {
			body[k] = v
		}
		out := text(body)
		out["isError"] = true

		return out
	}
	if err == nil {
		return text(value)
	}
	var message agent.Message
	if errors.As(err, &message) {
		return fail(message.AgentMessage(), nil)
	}
	var httpErr *panelpkg.HTTPError
	if !errors.As(err, &httpErr) || httpErr.Status >= 500 {
		s.report(err)

		return fail("Server error; see the application log.", nil)
	}
	switch {
	case httpErr.Status == 422 && httpErr.Body["errors"] != nil:
		return fail("Validation failed; nothing was run.", map[string]any{"errors": httpErr.Body["errors"]})
	case httpErr.Status == 401:
		return fail("Unauthenticated.", nil)
	case httpErr.Status == 403:
		return fail("Forbidden: "+or(httpErr.Message, "This action is unauthorized."), nil)
	}

	return fail(or(httpErr.Message, fmt.Sprintf("HTTP %d", httpErr.Status)), nil)
}

func or(value, fallback string) string {
	if value == "" {
		return fallback
	}

	return value
}

func bag(value any) map[string]any {
	if m, ok := value.(map[string]any); ok {
		return m
	}

	return map[string]any{}
}

func isNil(u any) bool {
	if u == nil {
		return true
	}
	v := reflect.ValueOf(u)

	return (v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface || v.Kind() == reflect.Map) && v.IsNil()
}

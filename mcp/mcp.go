// Package mcp serves a feluqa panel panel to AI agents over the Model Context
// Protocol: search, query and execute tools over the panel's pages, acting as
// the user Authenticate returns, with exactly that user's permissions. Install
// it beside the panel in bootstrap/app.go:
//
//	p := panel.Panel()
//	Packages: []laravel.Package{
//		panel.New(p),
//		mcp.New(p, mcp.Config{Authenticate: tokenUser}),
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
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strings"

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
// set the context); an HTTPFailure answers like the built-in tools'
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
	provider ToolProvider
	config   Config
}

// New returns the MCP server of a tool provider.
func New(provider ToolProvider, config Config) *Server {
	return &Server{provider: provider, config: config}
}

// Register adds POST /api/{prefix}/{path} to the API group.
func (s *Server) Register(app *laravel.Registrar) error {
	if s.provider == nil {
		return errors.New("mcp: New needs a tool provider")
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

func (s *Server) tools() Tools {
	return s.provider.MCPTools()
}

func (s *Server) path() string { return strings.Trim(or(s.config.Path, "mcp"), "/") }

// gateRefused preserves expected provider and authentication refusals; any other
// error is a failure, reported and answered 500.
func (s *Server) gateRefused(err error) *web.Response {
	var httpErr HTTPFailure
	var denial *auth.Denial
	switch {
	case errors.As(err, &httpErr):
		status := httpErr.MCPStatus()
		if status == 0 {
			status = http.StatusForbidden
		}

		return rpcError(nil, -32001, or(httpErr.MCPMessage(), "This action is unauthorized."), status)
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
	if err := s.provider.Admits(r, user); err != nil {
		return s.gateRefused(err)
	}
	settings := &Settings{FetchRemote: s.config.FetchRemote, Report: s.report}
	ctx := WithCall(r.Context(), user, settings)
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

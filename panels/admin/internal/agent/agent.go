// Package agent is the seam between package admin, which owns the MCP tools
// (they read a panel's pages from the inside), and package admin/mcp, which
// owns the protocol, its auth and its settings. Nothing here is public API.
package agent

import (
	"context"
	"net/http"

	"go.laravel.com/web"
)

// Settings are what the tools read from the MCP server serving the call.
type Settings struct {
	// FetchRemote downloads an upload field's {url}; nil keeps upload fields off MCP.
	FetchRemote func(ctx context.Context, url string) (*http.Response, error)
	// Report receives unexpected tool failures.
	Report func(err error)
}

// Tools answers the tools of one panel.
type Tools interface {
	// List is the tools/list result.
	List() []any
	// Call runs a tool; found is false for an unknown name.
	Call(r *web.Request, name string, args map[string]any) (result any, found bool, err error)
	// Paths are the panel's prefix and its page paths, for the route and its collision check.
	Paths() (prefix string, pages []string)
}

// Of is set by package admin: the tools of a *admin.Panel.
var Of func(panel any) Tools

type userKey struct{}

type settingsKey struct{}

// WithCall marks ctx as an MCP call acting as user, under settings.
func WithCall(ctx context.Context, user any, settings *Settings) context.Context {
	return context.WithValue(context.WithValue(ctx, userKey{}, user), settingsKey{}, settings)
}

// User is the user an MCP call acts as, nil outside one.
func User(ctx context.Context) any { return ctx.Value(userKey{}) }

// SettingsOf are the MCP settings of the call, zero outside one.
func SettingsOf(ctx context.Context) *Settings {
	if s, ok := ctx.Value(settingsKey{}).(*Settings); ok && s != nil {
		return s
	}

	return &Settings{}
}

// Message is an error the agent can fix: its text goes back verbatim.
type Message interface {
	error
	AgentMessage() string
}

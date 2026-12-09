package mcp

import (
	"context"
	"net/http"

	"go.laravel.com/web"
)

// Settings are the request-scoped capabilities available to a tool provider.
type Settings struct {
	FetchRemote func(context.Context, string) (*http.Response, error)
	Report      func(error)
}

// Tools exposes a provider's tools and route information to the protocol server.
type Tools interface {
	List() []any
	Call(*web.Request, string, map[string]any) (any, bool, error)
	Paths() (prefix string, pages []string)
}

// ToolProvider bridges a domain package to the MCP protocol without coupling
// the protocol package to the provider's implementation package.
type ToolProvider interface {
	Admits(*web.Request, any) error
	MCPTools() Tools
}

// Message is an expected, actionable tool error whose text may be shown to a caller.
type Message interface {
	error
	AgentMessage() string
}

type userKey struct{}
type settingsKey struct{}

// WithCall marks a context as an MCP call acting as user under settings.
func WithCall(ctx context.Context, user any, settings *Settings) context.Context {
	return context.WithValue(context.WithValue(ctx, userKey{}, user), settingsKey{}, settings)
}

// User returns the user associated with an MCP call, or nil outside one.
func User(ctx context.Context) any { return ctx.Value(userKey{}) }

// SettingsOf returns the settings for an MCP call, or empty settings otherwise.
func SettingsOf(ctx context.Context) *Settings {
	if settings, ok := ctx.Value(settingsKey{}).(*Settings); ok && settings != nil {
		return settings
	}
	return &Settings{}
}

// HTTPFailure lets a tool provider expose an expected HTTP refusal without
// making the protocol package depend on the provider's HTTP error type.
type HTTPFailure interface {
	error
	MCPStatus() int
	MCPMessage() string
	MCPBody() map[string]any
}

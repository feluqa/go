package mcpsurface

import (
	"context"
	"log/slog"

	mcppkg "go.feluqa.numerimondes.com/mcp"
	"go.laravel.com/web"
)

// Tool invokes one panel operation.
type Tool func(*web.Request, map[string]any) (any, error)

// Tools connects the protocol registry to a panel's handlers and page paths.
type Tools struct {
	Handlers  map[string]Tool
	PagePaths func() (string, []string)
}

func (t Tools) List() []any { return mcppkg.PanelTools() }

func (t Tools) Call(r *web.Request, name string, args map[string]any) (any, bool, error) {
	run, ok := t.Handlers[name]
	if !ok {
		return nil, false, nil
	}
	value, err := run(r, args)

	return value, true, err
}

func (t Tools) Paths() (string, []string) { return t.PagePaths() }

// AllowsFiles is whether this MCP call may fill upload fields from {url}s.
func AllowsFiles(ctx context.Context) bool { return mcppkg.SettingsOf(ctx).FetchRemote != nil }

// ReportFailure reports a failed tool operation.
func ReportFailure(ctx context.Context, err error) {
	if report := mcppkg.SettingsOf(ctx).Report; report != nil {
		report(err)

		return
	}
	slog.Error("panel: MCP tool failed", "error", err)
}

package panel

import (
	"context"
	"log/slog"

	mcppkg "go.feluqa.numerimondes.com/mcp"
	"go.laravel.com/web"
)

// MCPTools adapts this panel's tools to the protocol package.
func (p *Panel) MCPTools() mcppkg.Tools {
	return panelTools{p: p}
}

type panelTools struct {
	p *Panel
}

func (t panelTools) List() []any { return mcppkg.PanelTools() }

func (t panelTools) Call(r *web.Request, name string, args map[string]any) (any, bool, error) {
	run, ok := t.p.mcpTools()[name]
	if !ok {
		return nil, false, nil
	}
	value, err := run(r, args)

	return value, true, err
}

func (t panelTools) Paths() (string, []string) {
	pages := make([]string, len(t.p.Pages))
	for i, page := range t.p.Pages {
		pages[i] = page.Path
	}

	return t.p.prefix(), pages
}

func agentErr(format string, args ...any) error { return mcppkg.AgentErrorf(format, args...) }

// mcpFiles is whether this MCP call may fill upload fields from {url}s.
func mcpFiles(ctx context.Context) bool { return mcppkg.SettingsOf(ctx).FetchRemote != nil }

func reportAgentFailure(ctx context.Context, err error) {
	if report := mcppkg.SettingsOf(ctx).Report; report != nil {
		report(err)

		return
	}
	slog.Error("panel: MCP tool failed", "error", err)
}

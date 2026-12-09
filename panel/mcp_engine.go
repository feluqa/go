package admin

import (
	"context"
	"fmt"
	"log/slog"

	"go.feluqa.numerimondes.com/panels/admin/internal/agent"
	"go.laravel.com/web"
)

// The MCP protocol lives in package admin/mcp; the tools stay here because
// they read a panel's pages from the inside.
func init() {
	agent.Of = func(panel any) agent.Tools { return panelTools{panel.(*Panel)} }
}

type panelTools struct{ p *Panel }

func (t panelTools) List() []any { return mcpToolList() }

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

// agentError is a tool call the agent can fix; its message goes back verbatim.
type agentError struct{ message string }

func (e *agentError) Error() string        { return e.message }
func (e *agentError) AgentMessage() string { return e.message }

func agentErr(format string, args ...any) error { return &agentError{fmt.Sprintf(format, args...)} }

// mcpFiles is whether this MCP call may fill upload fields from {url}s.
func mcpFiles(ctx context.Context) bool { return agent.SettingsOf(ctx).FetchRemote != nil }

func reportAgentFailure(ctx context.Context, err error) {
	if report := agent.SettingsOf(ctx).Report; report != nil {
		report(err)

		return
	}
	slog.Error("admin: MCP tool failed", "error", err)
}

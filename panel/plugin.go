package panel

import (
	"fmt"
	"strings"
)

// Plugin contributes resources to a panel during startup.
//
// Register runs for every plugin before any plugin's Boot method runs.
type Plugin interface {
	ID() string
	Register(p *Panel)
	Boot(p *Panel)
}

func (p *Panel) registerPlugins() error {
	seen := make(map[string]struct{}, len(p.Plugins))
	for i, plugin := range p.Plugins {
		if plugin == nil {
			return fmt.Errorf("panel: Plugins[%d] is nil", i)
		}
		id := strings.TrimSpace(plugin.ID())
		if id == "" {
			return fmt.Errorf("panel: Plugins[%d] has an empty ID", i)
		}
		if _, ok := seen[id]; ok {
			return fmt.Errorf("panel: duplicate plugin ID %q", id)
		}
		seen[id] = struct{}{}
		plugin.Register(p)
	}
	return nil
}

func (p *Panel) bootPlugins() {
	for _, plugin := range p.Plugins {
		plugin.Boot(p)
	}
}

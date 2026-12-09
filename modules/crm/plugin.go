package crm

import "go.feluqa.numerimondes.com/panel"

type modulePlugin struct{}

// Plugin returns the empty CRM plugin boundary.
func Plugin() panel.Plugin { return modulePlugin{} }

func (modulePlugin) ID() string            { return "crm" }
func (modulePlugin) Register(*panel.Panel) {}
func (modulePlugin) Boot(*panel.Panel)     {}

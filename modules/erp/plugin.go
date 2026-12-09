package erp

import "go.feluqa.numerimondes.com/panel"

type modulePlugin struct{}

// Plugin returns the empty ERP plugin boundary.
func Plugin() panel.Plugin { return modulePlugin{} }

func (modulePlugin) ID() string            { return "erp" }
func (modulePlugin) Register(*panel.Panel) {}
func (modulePlugin) Boot(*panel.Panel)     {}

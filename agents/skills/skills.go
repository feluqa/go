// Package skills embeds the agent skills that ship with the panel module.
// The panel's skills:install command writes them into an app's
// .agents/skills/; an app has no reason to import this package itself.
package skills

import "embed"

// FS holds one folder per skill (feluqa-panel/SKILL.md and its files).
//
//go:embed all:feluqa-panel
var FS embed.FS

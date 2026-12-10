package page

import (
	"fmt"
	formspkg "go.feluqa.numerimondes.com/forms"
	"strings"
)

// DisplayTitle resolves the title callback or translates the configured title.
func (p *Page) DisplayTitle(ctx *PageCtx) string {
	if p.TitleFn != nil {
		return p.TitleFn(ctx)
	}

	return ctx.Text(p.Title)
}

// DisplaySubtitle resolves the subtitle callback or translates the configured subtitle.
func (p *Page) DisplaySubtitle(ctx *PageCtx) string {
	if p.SubtitleFn != nil {
		return p.SubtitleFn(ctx)
	}

	return ctx.Text(p.Subtitle)
}

// HasParams reports whether the page path contains route parameters.
func (p *Page) HasParams() bool { return strings.Contains(p.Path, "{") }

// check fails on an appearance the client cannot render.
func (a Appearance) Check() error {
	for _, err := range []error{
		Allowed(string(a.DefaultThemeMode), []string{"light", "dark", "system"}, "theme mode"),
		Allowed(string(a.MaxContentWidth), maxWidths, "max content width"),
		Allowed(string(a.Density), []string{"default", "compact"}, "density"),
		Allowed(string(a.StylePreset), stylePresets, "style preset"),
	} {
		if err != nil {
			return err
		}
	}

	return nil
}

var maxWidths = []string{"sm", "md", "lg", "xl", "2xl", "3xl", "4xl", "5xl", "6xl", "7xl", "full", "prose"}

var stylePresets = []string{"vega", "nova", "maia", "lyra", "mira", "luma", "sera", "rhea"}

// Allowed validates an optional value against its supported configuration values.
func Allowed(value string, list []string, what string) error {
	if value == "" || formspkg.Contains(list, value) {
		return nil
	}

	return fmt.Errorf("panel: unknown %s %q; expected one of: %s", what, value, strings.Join(list, ", "))
}

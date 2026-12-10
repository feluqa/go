package panel

import (
	"context"
	"fmt"
	"go.feluqa.numerimondes.com/panel/internal/delivery"
	pagebuilder "go.feluqa.numerimondes.com/panel/page"
	"go.feluqa.numerimondes.com/support"
	"go.laravel.com/web"
	"slices"
	"strings"
)

type shellKey struct{}

// shellOverride is one request's change to the panel's shell.
type shellOverride struct {
	appearance *pagebuilder.Appearance
	navigation string
}

func shellOf(ctx context.Context) shellOverride {
	o, _ := ctx.Value(shellKey{}).(shellOverride)

	return o
}

// WithAppearance changes the panel's Appearance for the rest of one request,
// from Panel.Middleware: a visitor's saved style preset, density or theme. The
// panel is shared by every request, so this is the way to vary it per visitor.
// A value the client cannot render panics, as on the Panel itself.
func WithAppearance(r *web.Request, panel *Panel, change func(a *pagebuilder.Appearance)) *web.Request {
	o := shellOf(r.Context())
	a := panel.Appearance
	if o.appearance != nil {
		a = *o.appearance
	}
	change(&a)
	if err := a.Check(); err != nil {
		panic(err)
	}
	o.appearance = &a

	return r.WithContext(context.WithValue(r.Context(), shellKey{}, o))
}

// WithNavigation changes the panel's Navigation layout for the rest of one
// request, as WithAppearance does for the appearance.
func WithNavigation(r *web.Request, layout support.Navigation) *web.Request {
	if !slices.Contains(navigations, string(layout)) {
		panic(fmt.Errorf("panel: unknown navigation %q; expected one of: %s", layout, strings.Join(navigations, ", ")))
	}
	o := shellOf(r.Context())
	o.navigation = string(layout)

	return r.WithContext(context.WithValue(r.Context(), shellKey{}, o))
}

// Navigations are the layouts Panel.Navigation takes.
func Navigations() []support.Navigation {
	return []support.Navigation{support.NavSidebar, support.NavTopbar, support.NavTopbarSidebar, support.NavRailSidebar}
}

// StylePresets are the shadcn styles Appearance.StylePreset takes.
func StylePresets() []support.StylePreset {
	return []support.StylePreset{support.StyleVega, support.StyleNova, support.StyleMaia, support.StyleLyra, support.StyleMira, support.StyleLuma, support.StyleSera, support.StyleRhea}
}

func (p *Panel) appearanceFor(r *web.Request) pagebuilder.Appearance {
	if o := shellOf(r.Context()); o.appearance != nil {
		return *o.appearance
	}

	return p.Appearance
}

func (p *Panel) navigationFor(r *web.Request) string {
	if o := shellOf(r.Context()); o.navigation != "" {
		return o.navigation
	}

	return delivery.FallbackTo(string(p.Navigation), "sidebar")
}

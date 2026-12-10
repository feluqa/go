package panel

import (
	"fmt"
	pagebuilder "go.feluqa.numerimondes.com/panel/page"
	"slices"
	"strings"
)

// pageMod is one Panel.Modify call; host marks a call made outside ExtendPanel.
type pageMod struct {
	name string
	fn   func(page *pagebuilder.Page)
	host bool
}

// Modify changes the page named name: its route name within the panel, such
// as "cms.dashboard" or "posts.edit" (route:list shows it after the panel's
// ID). fn gets the page as its package built it, to change its fields (Nav,
// TitleFn, Authorize, Middleware, View for a whole new body) or to add
// EditView edits:
//
//	panel.Modify("blog.posts.edit", func(p *panel.Page) {
//		p.EditView(func(s *panel.PageBuilder, ctx *panel.PageCtx, v *panel.View) error {
//			v.Section("seo").After(s.Section(s.DisplayValue(url)).Title("Telegram"))
//			return nil
//		})
//	})
//
// A host calls it before panel.New; a package may call it from ExtendPanel,
// also for another package's page. panel.New runs every fn after all the
// packages' ExtendPanel, the packages' calls first and then the host's, each
// group in call order, so the host's edits see the packages' ones. A name no
// page has stops the application's start.
func (p *Panel) Modify(name string, fn func(page *pagebuilder.Page)) {
	if p.extended && !p.extending {
		panic(fmt.Sprintf("panel: Panel.Modify(%q) after panel.New: modify the panel before installing it", name))
	}
	p.mods = append(p.mods, pageMod{name: name, fn: fn, host: !p.extending})
}

// applyMods runs the Modify calls: the packages' first, then the host's.
func (p *Panel) applyMods() error {
	ordered := make([]pageMod, 0, len(p.mods))
	for _, host := range []bool{false, true} {
		for _, mod := range p.mods {
			if mod.host == host {
				ordered = append(ordered, mod)
			}
		}
	}
	for _, mod := range ordered {
		if mod.fn == nil {
			return fmt.Errorf("panel: Modify(%q) got a nil func", mod.name)
		}
		page := p.pageNamed(mod.name)
		if page == nil {
			return fmt.Errorf("panel: Modify(%q): no page has that name; pages: %s", mod.name, strings.Join(p.pageNames(), ", "))
		}
		mod.fn(page)
	}

	return nil
}

func (p *Panel) pageNamed(name string) *pagebuilder.Page {
	for _, page := range p.Pages {
		if page != nil && page.ResolvedRouteName() == name {
			return page
		}
	}

	return nil
}

func (p *Panel) pageNames() []string {
	names := []string{}
	for _, page := range p.Pages {
		if page != nil {
			names = append(names, page.ResolvedRouteName())
		}
	}
	slices.Sort(names)

	return names
}

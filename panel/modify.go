package panel

import (
	"fmt"
	"slices"
	"strings"
)

/* Page edits: a host (or another package) changes a package's page without the
package offering a slot for it. Panel.Modify finds the page by name once, at
start; Page.EditView changes the page's tree on every request, right after View,
so the render, form submits, actions, table data and MCP all see the edit. */

// ViewEdit changes a page's tree for one request; see Page.EditView.
type ViewEdit func(s *PageBuilder, ctx *PageCtx, v *View) error

// pageMod is one Panel.Modify call; host marks a call made outside ExtendPanel.
type pageMod struct {
	name string
	fn   func(page *Page)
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
func (p *Panel) Modify(name string, fn func(page *Page)) {
	if p.extended && !p.extending {
		panic(fmt.Sprintf("panel: Panel.Modify(%q) after panel.New: modify the panel before installing it", name))
	}
	p.mods = append(p.mods, pageMod{name: name, fn: fn, host: !p.extending})
}

// EditView adds an edit that runs on every request after View and the page's
// earlier edits. The edit finds nodes by key (View.Section, View.Field,
// View.Action…) and inserts, replaces or removes around them; an error it
// returns fails the request like an error from View. A node an edit names and
// the page lacks fails the request too, naming the keys the page has: mark a
// node that is only sometimes there with Optional.
func (page *Page) EditView(edit ViewEdit) {
	if edit == nil {
		panic(fmt.Sprintf("panel: page %q: EditView got a nil edit", page.Path))
	}
	page.edits = append(page.edits, edit)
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

func (p *Panel) pageNamed(name string) *Page {
	for _, page := range p.Pages {
		if page != nil && page.routeName() == name {
			return page
		}
	}

	return nil
}

func (p *Panel) pageNames() []string {
	names := []string{}
	for _, page := range p.Pages {
		if page != nil {
			names = append(names, page.routeName())
		}
	}
	slices.Sort(names)

	return names
}

// applyEdits runs the page's edits on one request's tree and header actions.
func (page *Page) applyEdits(s *PageBuilder, ctx *PageCtx, tree any, header []any) (any, []any, error) {
	v := &View{page: page, ctx: ctx.Ctx, root: tree, header: header}
	fields := formFieldNames(ctx.Ctx, tree)
	for _, edit := range page.edits {
		if err := edit(s, ctx, v); err != nil {
			return nil, nil, err
		}
		if v.err != nil {
			return nil, nil, fmt.Errorf("panel: page %q: %w", page.routeName(), v.err)
		}
	}

	if err := markAddedFields(ctx.Ctx, fields, v.root); err != nil {
		return nil, nil, fmt.Errorf("panel: page %q: %w", page.routeName(), err)
	}

	return v.root, v.header, nil
}

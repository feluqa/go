package delivery

import (
	"go.feluqa.numerimondes.com/panel/dsl/node"

	pagebuilder "go.feluqa.numerimondes.com/panel/page"
	"go.feluqa.numerimondes.com/panel/request"
	"go.feluqa.numerimondes.com/schemas"

	"go.laravel.com/web"

	"slices"
	"sort"
	"strings"
)

type navEntry struct {
	page    *pagebuilder.Page
	item    map[string]any
	allowed bool
}

// buildNav is the sidebar: pages with a Nav and no params, gated by Authorize,
// nested by Parent, plus the panel's own links; badges resolve per request.
func (p *Server) buildNav(r *web.Request, ctx *request.Ctx) ([]any, error) {
	entries := map[string]*navEntry{}
	order := []string{}
	for _, page := range p.Services.Pages() {
		if page.Nav == nil || page.HasParams() {
			continue
		}
		pctx := &pagebuilder.PageCtx{Ctx: ctx, Params: map[string]string{}, Request: r}
		item, err := p.pageItem(ctx, page)
		if err != nil {
			return nil, err
		}
		entries[page.Path] = &navEntry{page: page, item: item, allowed: page.Authorize == nil || page.Authorize(pctx)}
		order = append(order, page.Path)
	}
	groups := map[string][]map[string]any{}
	groupOrder := []string{}
	push := func(group, section string, item map[string]any) {
		if _, ok := groups[group]; !ok {
			groupOrder = append(groupOrder, group)
		}
		if group != "" && section != "" {
			item["section"] = section
		}
		groups[group] = append(groups[group], item)
	}
	for _, path := range order {
		entry := entries[path]
		// The home page's path is "", so a root page's empty Parent must not find it.
		var parent *navEntry
		if entry.page.Nav.Parent != "" {
			parent = entries[entry.page.Nav.Parent]
		}
		if entry.allowed && (parent == nil || !parent.allowed) {
			push(entry.page.Nav.Group, entry.page.Nav.Section, withChildren(path, entries, order))
		}
	}
	for _, link := range p.allowedLinks(r, ctx, p.Services.NavigationItems()) {
		item := linkItem(ctx, link)
		item["order"] = link.Sort
		push(link.Group, link.Section, item)
	}

	return p.assembleGroups(ctx, groups, groupOrder), nil
}

func (p *Server) pageItem(ctx *request.Ctx, page *pagebuilder.Page) (map[string]any, error) {
	nav := page.Nav
	label := labelText(ctx, nav.Label, nav.LabelFn)
	if label == "" {
		label = ctx.Text(page.Title)
	}
	item := map[string]any{"label": label, "href": p.Services.PageURL(page.Path), "order": nav.Order}
	if nav.Icon != "" {
		item["icon"] = schemas.IconValue(nav.Icon, nil)
	}
	badge := nav.Badge
	if nav.BadgeFn != nil {
		var err error
		if badge, err = nav.BadgeFn(ctx); err != nil {
			return nil, err
		}
	}
	if badge != "" {
		item["badge"] = badge
		node.SetText(item, "badgeColor", string(nav.BadgeColor))
	}

	return item, nil
}

func withChildren(path string, entries map[string]*navEntry, order []string) map[string]any {
	children := []map[string]any{}
	for _, child := range order {
		entry := entries[child]
		if entry.page.Nav.Parent != "" && entry.page.Nav.Parent == path && entry.allowed {
			children = append(children, withChildren(child, entries, order))
		}
	}
	sortItems(children)
	item := entries[path].item
	if len(children) > 0 {
		list := make([]any, len(children))
		for i, c := range children {
			list[i] = c
		}
		item["children"] = list
	}

	return item
}

func sortItems(items []map[string]any) {
	sort.SliceStable(items, func(i, j int) bool { return toInt(items[i]["order"]) < toInt(items[j]["order"]) })
}

func toInt(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case float64:
		return int(n)
	}

	return 0
}

func (p *Server) assembleGroups(ctx *request.Ctx, groups map[string][]map[string]any, seen []string) []any {
	rank := func(key string) int {
		if key == "" {
			return -1
		}
		for i, def := range p.Services.NavigationGroups() {
			if def.Key == key {
				return i
			}
		}

		return 1 << 30
	}
	keys := slices.Clone(seen)
	sort.SliceStable(keys, func(i, j int) bool { return rank(keys[i]) < rank(keys[j]) })
	out := []any{}
	for _, key := range keys {
		out = append(out, p.wireGroup(ctx, key, groups[key]))
	}

	return out
}

func (p *Server) navGroup(key string) *pagebuilder.NavGroup {
	for i := range p.Services.NavigationGroups() {
		if p.Services.NavigationGroups()[i].Key == key {
			return &p.Services.NavigationGroups()[i]
		}
	}

	return nil
}

func (p *Server) groupLabel(ctx *request.Ctx, key string) string {
	if def := p.navGroup(key); def != nil {
		if label := labelText(ctx, def.Label, def.LabelFn); label != "" {
			return label
		}
	}

	return key
}

func (p *Server) wireGroup(ctx *request.Ctx, key string, items []map[string]any) map[string]any {
	sortItems(items)
	def := p.navGroup(key)
	out := map[string]any{"key": key, "group": nil}
	if key != "" {
		out["group"] = p.groupLabel(ctx, key)
	}
	declared := [][2]string{}
	if def != nil {
		for _, d := range def.Sections {
			declared = append(declared, [2]string{d[0], ctx.Text(d[1])})
		}
		if def.Icon != "" {
			out["icon"] = schemas.IconValue(def.Icon, nil)
		}
		if def.Collapsible || def.Collapsed {
			out["collapsible"] = true
		}
		if def.Collapsed {
			out["collapsed"] = true
		}
		node.SetText(out, "description", ctx.Text(def.Description))
	}
	arranged, sections := arrangeSections(items, declared)
	out["items"] = arranged
	if len(sections) > 0 {
		out["sections"] = sections
	}

	return out
}

// arrangeSections: unsectioned, then declared, then undeclared in first-seen order.
func arrangeSections(items []map[string]any, declared [][2]string) ([]any, []any) {
	keys := []string{}
	labels := map[string]string{}
	for _, d := range declared {
		keys = append(keys, d[0])
		labels[d[0]] = d[1]
	}
	buckets := map[string][]map[string]any{}
	out := []any{}
	for _, item := range items {
		section, _ := item["section"].(string)
		if section == "" {
			out = append(out, item)

			continue
		}
		if !slices.Contains(keys, section) {
			keys = append(keys, section)
		}
		buckets[section] = append(buckets[section], item)
	}
	sections := []any{}
	for _, key := range keys {
		if len(buckets[key]) == 0 {
			continue
		}
		for _, item := range buckets[key] {
			out = append(out, item)
		}
		label := labels[key]
		if label == "" {
			label = key
		}
		sections = append(sections, map[string]any{"key": key, "label": label})
	}

	return out, sections
}

func (p *Server) allowedLinks(r *web.Request, ctx *request.Ctx, links []pagebuilder.NavLink) []pagebuilder.NavLink {
	out := []pagebuilder.NavLink{}
	pctx := &pagebuilder.PageCtx{Ctx: ctx, Params: map[string]string{}, Request: r}
	for _, link := range links {
		if link.Authorize == nil || link.Authorize(pctx) {
			out = append(out, link)
		}
	}

	return out
}

func linkItem(ctx *request.Ctx, link pagebuilder.NavLink) map[string]any {
	item := map[string]any{"label": labelText(ctx, link.Label, link.LabelFn), "href": link.URL}
	if link.Icon != "" {
		item["icon"] = schemas.IconValue(link.Icon, nil)
	}
	if link.NewTab {
		item["newTab"] = true
	}

	return item
}

func (p *Server) linkItems(r *web.Request, ctx *request.Ctx, links []pagebuilder.NavLink) []any {
	out := []any{}
	for _, link := range p.allowedLinks(r, ctx, links) {
		out = append(out, linkItem(ctx, link))
	}

	return out
}

// firstPageHref is where the bare panel URL lands: the first in-panel sidebar link.
func firstPageHref(groups []any, prefix string) string {
	var walk func(items []any) string
	walk = func(items []any) string {
		for _, raw := range items {
			item := bag(raw)
			href, _ := item["href"].(string)
			if strings.HasPrefix(href, prefix+"/") && item["newTab"] != true {
				return href
			}
			children, _ := item["children"].([]any)
			if found := walk(children); found != "" {
				return found
			}
		}

		return ""
	}
	for _, group := range groups {
		items, _ := bag(group)["items"].([]any)
		if found := walk(items); found != "" {
			return found
		}
	}

	return ""
}

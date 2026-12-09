---
name: feluqa-admin
description: Builds Feluqa admin panels in Go (go.feluqa.numerimondes.com/panels/admin) from the installed module's doc comments. Use when writing or changing admin pages, forms, tables, actions, custom field kinds, client plugins, panel packages, or admintest tests.
---

# Feluqa admin panel for Go

## 1. Read the installed version first

The doc comments of the version this app depends on are the reference. Read them before using or changing an admin API; the PHP package and older Go versions differ.

```sh
go doc go.feluqa.numerimondes.com/panels/admin             # overview: panels, S, forms, tables, extending, testing
go doc go.feluqa.numerimondes.com/panels/admin Panel       # one type, with its fields
go doc -all go.feluqa.numerimondes.com/panels/admin/admintest
```

For source, runnable examples (`example_test.go`) and the demo's real usage, open the module directory:

```sh
.agents/skills/feluqa-admin/scripts/source-path.sh
```

| Need | Where |
| --- | --- |
| Whole surface, by topic | `go doc <admin>` overview, then `go doc <admin> S` for every builder |
| A builder's options | `go doc <admin> TextField`, `go doc <admin> FieldBase`, `go doc <admin> TableBuilder` |
| Client side of the panel, plugins | `README.md` in the module directory |
| Agent access over MCP | `go doc <admin>/mcp` |

Done when the API you are about to call is in `go doc` output for the installed version.

## 2. Concepts

- **Panel** — one admin area under a prefix. The host owns auth: the panel only reads `Panel.User`; `Gates` decide who may enter.
- **Page** — a path with `View(s, page)`. View runs on every request with a fresh `S`; closures are found again by **name**, never serialized. Names stay stable and unique within a page.
- **S** — the builder: fields, layout, forms, tables, actions, widgets. Fluent options.
- **Rules** — Laravel rule strings, checked on the server. Client checks are feedback only.
- **Outcome** — what a handler returns: `*Effects` (closed set), `Redirect`, or nil.
- **Package** — a library that adds its part of a panel in `ExtendPanel` (the cms does this); with `Skills() fs.FS` it also ships agent skills (`admin.SkillsPackage`).
- **Client** — the panel serves an embedded prebuilt React client; custom field components arrive as `Panel.ClientPlugins`.

## 3. Practices

- Typed forms: `s.FormFor[Input]` + `OnSubmit(func(ctx, in Input) …)`. Field names must match the struct's JSON names; a mismatch panics when the page is built.
- Scope tables with `Scope(...)`: it narrows rows, counts, tabs, export and actions together. Per-row authorization goes there, not in the column list.
- `RequiredIf` adds a server rule only for `=`, `!=`, `in`, `not in`, `empty`, `not empty`, `truthy`; `HiddenIf`/`DisabledIf` change only the screen, so validate hidden fields as if they were visible.
- `unique`/`exists` need `Panel.HostRules` (`admin.DatabaseHostRules()` for SQL).
- A new client behaviour is a custom client handler or a server redirect; the effect set stays closed.
- Change a package's page with `panel.Modify("cms.dashboard", func(p *admin.Page) { p.EditView(...) })`, not a copy of the page and not a new slot in the package. Address nodes by key (`v.Section("seo")`, `v.Field("slug")`, `v.Table("posts").Columns()`), keep the host's data in its own table (`Form.Fill`, `AfterSubmit`), and give `Optional()` to a node only some records show. A section you want hosts to reach gets `.Key(...)`, and that key is API.
- A DSL misuse panics at build time. Every panel gets one test with `admintest.New(...).CheckPages(panel, params)` so it fails in `go test`, not in a request.
- Test through `admintest` (visit, fill, submit, run actions): it hits the real endpoints, so gates, `authorize()` and validation run.
- This skill is installed by `skills:install`; rerun it after upgrading the module, never edit the installed copy.

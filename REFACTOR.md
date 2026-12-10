# EXECUTE NOW

## Current continuation state (2026-12-09)

This is the live refactor plan. Stay on `main`, do not create a branch or commit, and preserve
pre-existing changes in the sibling app. Avoid repeating the full suite for each small batch; use
focused checks and run the complete gate at Step 14. See `RESTRUCTURE_LOG.md` for current details.

- Complete: Steps 0–5, frontend build foundation, retrofit R0–R2.
- Partial Step 6: support, schemas, data, forms, tables, actions, notifications, widgets, media,
  MCP boundaries, and skills have begun moving to concept packages. Panel-coupled builders and
  HTTP adapters remain. Review `panel/` for responsibility boundaries; raw file count is not a
  completion criterion.
- Frontend: UI SDK replaced Radix/TanStack; table, media, rich-text, charts, drag reorder, and
  Inertia helpers are present. Auth pages are schema-driven. `@feluqa/frontend@0.3.0` is published
  and is intended for Go, Rust, and future Feluqa backends. CRM/ERP frontend source belongs inside
  each module's own tree. Simple sites use native HTML templates.
- The sibling app's Vite setup and `platform` workspace/standalone mode are updated. Go discovers
  `public/build` automatically; there is no app embed Go file or `.feluqa.dev` marker. Auth app
  migration and the full Step 14 gate remain open.
- New package-ownership contract: every Go package owns an npm `package.json`, using npm-standard
  identity/version/description/license fields plus nested `feluqa` catalog metadata (`id`, display
  `name`, icon, status, layer, release, dependencies). Remove the separate `feluqa.package.json` and avoid
  duplicating npm-standard fields. Package-specific frontend sources live at
  `<go-package>/frontend/{pages,components,blocks,templates,features,styles}` as needed. The
  shared `frontend/` package owns only common UI/runtime/build tooling and discovers/aggregates
  these extensions. The generated manifest and website `PackageCatalog` use the same metadata.
- Remaining: finish package extraction and architecture checks; complete panel auth integration,
  app migration, modules/release tooling/docs, final verification, and self-review. Never report
  completion while any step or blocker remains.

### Updated package layout and extraction

`panel/` is the assembly layer, not a god folder. Follow the Filament package shape: core
concepts have their own Go packages. Extract in this order:
`support`, `schemas`, `data`, `forms`, `tables`, `actions`, `notifications`, `widgets`,
`media`, `mcp`, and `agents/skills`. `panel/` keeps host/panel composition, routes, HTTP
adapters, Inertia/frontend wiring, and package registration.

The design target is Separation of Concerns (SoC), supported by SOLID and KISS. File count is a
diagnostic only: splitting one package into many same-package files does not establish a boundary,
and creating many tiny packages adds indirection without improving ownership.

- **SoC / SRP:** each package has one cohesive responsibility and a clear reason to change.
- **OCP:** add fields, actions, renderers, and package behavior through extension points instead
  of changing unrelated core logic.
- **LSP:** implementations of a package contract remain interchangeable without changing callers'
  expectations.
- **ISP:** keep interfaces narrow and specific to the operations a caller needs.
- **DIP:** high-level behavior depends on stable contracts, not concrete transport or storage
  details.
- **KISS:** use direct package APIs and avoid unnecessary layers, deep nesting, or clever
  indirection.

Keep the domain packages at the repository root as the primary ownership boundaries. In `panel/`,
separate concerns such as HTTP delivery, MCP adapters, media lifecycle, mutations/traversal, and
schema/field/table builders only when they have clear inputs, outputs, and ownership. Prefer moving
work into an existing owner package (`mcp`, `media`, `forms`, `tables`, `schemas`, `actions`, and
others) over creating a package just to reduce the number of files. Keep panel assembly and thin
request-aware adapters in `panel/` where they genuinely need panel-owned types.

Use a narrow interface at a package boundary when it lets a lower layer define the contract and an
upper layer provide the implementation. Do not copy implementations to break cycles. Keep a flat
package when its types and behavior form one cohesive concern; subdivide it when the package has
unrelated reasons to change. Tests stay beside the package they test, with HTTP-stack tests in
`internal/e2e`. Architecture checks enforce import direction, ownership, and test placement; raw
file counts inform review but do not define success.

### Updated frontend parity

The table, media/upload, rich-text, charts, drag reorder, and Inertia form/effect renderers are
implemented as lazy features. UI primitives use UI SDK. `Renderer.tsx` is split by concern, and
auth pages consume `forms.Schema`. Keep module source under `modules/<name>/frontend/`; preserve
the renderer-coverage and Vite smoke checks, then regenerate `panel/dist` through the build.

### Sibling app migration

After frontend parity, update `/home/yassine/Projects/Go/numerimondes_feluqa_new` on `main`
without stashing, committing, or overwriting pre-existing user changes. Use the single Feluqa
module at v0.3.0, current `panel` and `site` APIs, `.Auth(...)` when integrated, and the Vite
plugin. Keep the app's `go.mod` free of a panels-module replace; use the workspace for local
development and make `platform` work in both workspace and standalone module mode. Go discovers
`public/build` without app embedding code. Verify build, boot, panel serving, and an app page
override, then record the migration here and in `RESTRUCTURE_LOG.md`.

### Verification note

The source-term guard excludes this live plan because it documents retired names and
historical moves. Do not apply that exemption to Go, frontend, or runtime code.

> You are **Luna**, executing a full restructuring of the Feluqa repository. Read this entire document once, then execute Steps 0 to 14 in order, then the self-review loop (section 13). Start now. Never ask questions.

## Latest execution steering

The user has directed that this run stay on `main`, make no per-step commits, and avoid repeated full test suites; keep related work in the working tree and run focused checks as needed, then the full gate at Step 14. The npm package is `@feluqa/frontend`, a shared React/Inertia frontend for Go, Rust, and future Feluqa language implementations; it is not restricted to panel pages. Simple content sites may use native HTML templates. Use UI SDK in place of Radix and TanStack; module frontends are canonical under `modules/<name>/frontend/` and are included in the npm package during prepack; the dev server uses `FELUQA_DEV=1` on fixed localhost port 5173 and writes no `.feluqa.dev` marker. The Vite plugin checks Go version only when a `go.mod` exists. `platform` must support auto-detected Go workspaces and standalone module mode for the reusable starter. The user authorized publishing `@feluqa/frontend` publicly in this run.

## PART A: RESOLVED INPUTS (binding, already answered)

| # | Item | Value |
|---|------|-------|
| A1 | Laravel for Go module path | `go.laravel.com` |
| A2 | Laravel for Go series | `v0.3` |
| A3 | Feluqa version after this work | `0.3.0` |
| A4 | npm package name | `@feluqa/frontend` |
| A5 | Default panel URL prefix | `/panel` |
| A6 | Auth page locales | `en`, `uk` |
| A7 | Default login identifier | `email` (phone/username switchable by config) |
| A8 | OTP vendors | none; `Verifier` interface + dev `LogVerifier` only |
| A9 | Frontend directory | `frontend/` |
| A10 | CRM/ERP | empty skeletons only |
| A11 | `tbtop` relationship | reference only. Port/rebuild and audit parity. No npm/importmap runtime dependency on `@tbtop/inertia-admin`. |
| A12 | Dependency boundaries | dependencies stay local to their actual Go package or opt-in frontend feature; shared runtime deps (React, Inertia) are deduplicated; no repeated code; one seamless setup/build/runtime path |

Out of scope (do NOT do): CI/CD pipelines, deploying the website, writing CRM/ERP business logic.

### Inertia and `tbtop` clarification

`@tbtop/inertia-admin` (v0.9.1, MIT, repo `DiVotek/tbtop`, source in `../tbtop/packages/client`, entry `src/index.ts`, build `tsup.config.ts`, styles `src/styles.css` + `src/styles/*.css`) is a React renderer/integration for Inertia.js. It is not Inertia.js itself. Feluqa's Go server speaks the Inertia protocol through `go.laravel.com/inertia`.

Feluqa's current checkout has three separate things: `panels/ui/` (checked-in React UI primitives/composites/layouts/styles), `panels/admin/client/bundle/` (generated runtime assets + an importmap entry `@feluqa/inertia-admin`; the Vite manifest points to `../src/...` TSX files that are NOT in this checkout), and `panels/admin/client/views/app.html`. The importmap key `@feluqa/inertia-admin` proves nothing about a dependency on, or a source-level port of, `@tbtop/inertia-admin`.

The refactor removes this ambiguity: one canonical checked-in frontend in `frontend/src/` (UI, Inertia bootstrap/renderer, fields, pages), `panel/dist/` built from it, importmap and `shared-*` chunks deleted. `tbtop` is a parity reference, never a runtime dependency or second source tree.

---

## DISCOVERY FACTS (from DISCOVERY.md; binding inputs, do NOT re-investigate)

1. **Modules.** Root `go.mod`: `go.feluqa.numerimondes.com`, Go `1.27`, direct deps `github.com/spatie/laravel-permission-go v0.1.3`, `go.laravel.com v0.3.0`. `panels/go.mod`: module `.../panels`, also requires `go.laravel.com v0.3.0`, root Feluqa `v0.3.0` (local `replace` to `..`), plus `nativewebp v1.3.0`, `regexp2 v1.12.0`, `bluemonday v1.0.27`, `jsonschema/v6 v6.0.3`, `goldmark v1.8.7`, `x/image v0.48.0`. A `vendor/` directory exists (contains `go.laravel.com`).
2. **Baseline.** Root: build/vet/test PASS. `panels`: build/vet PASS, **`go test ./...` FAILS**: many admin HTTP tests return 500 because template `feluqa::layouts.simple-page` is missing. Cause: view-registration contract mismatch. `panels/admin/client/views/app.html` references that layout and `client_root.go` registers views through root `feluqa.RegisterViews`; the layout lives in the root `view/` templates which the panels test binary does not register.
3. **Auth today.** `panels/admin/auth_pages.go` builds login/register/forgot/reset as Go `Page` values using the `S` DSL (server-described forms). `Admin.New` calls `installAuthPages()`. Login enabled by `Panel.LoginPath` inside the prefix; register needs `Panel.Registration`; forgot/reset need `Panel.PasswordReset.Send` and `.Reset`. There is NO TSX auth page source. `panels/ui/primitives/input-otp.tsx` and `composites/password-input.tsx` exist.
4. **Laravel for Go v0.3.0 auth primitives** (in `vendor/go.laravel.com`): `auth.Users[U]` (`Find`, `FindForLogin`, `UpdatePassword`, `UpdateRememberToken`), `auth.ModelUsers[U]`, optional `auth.EmailVerifier[U]`, registered via Laravel `Options.Users`; `auth.Session[U]`, `auth.User[U](ctx)`, `auth.Check`, `auth.ID`, `auth.Authenticated`, `auth.WithUser[U]`, `auth.Attempt`, `auth.Login[U]`, `auth.Logout`, `auth.CheckPassword`, `auth.Via[U]`, `auth.Authenticate`, `auth.RedirectIfAuthenticated`; `hash.Hasher`, `hash.From`, `hash.Make`, `hash.Check`, `hash.NeedsRehash`; `auth.SendResetLink[U,P]`, `auth.SendResetLinkWith[U]`, `auth.ValidateResetToken[U]`, `auth.ResetPassword[U]`, `auth.ResetPasswordEmail`; `mail.Send`, `mail.Mailer`, `mail.Mailable`; `rate.Limit`, `rate.PerSecond/PerMinute/PerHour/PerDay/Per`, `rate.Attempt`, `rate.Check`, `rate.Hit`, `rate.Clear`, `rate.Quota`, `rate.TooManyAttemptsError`. Laravel's package is also named `auth`: import it with the alias `lauth`.
5. **File roles.** `s.go` = `S` page DSL builder. `package.go` = Laravel package `Admin` (constructs panels, validates/registers routes, services, commands, client assets, views). `hostrules_db.go` = `unique`/`exists` validation rules backed by the request DB (panel rules override defaults). `intended_test.go` = unauthenticated user returns to intended page after sign-in (KEEP, must pass with the new auth). `kitchensink_test.go` = broad DSL fixture, ported from a PHP KitchenSinkPage fixture (KEEP; preserve its attribution comment). `panels/ui/config.go` = `init` calling `feluqa.ExposeViews(...)` to expose `panels/ui` to the old build registry (DELETE with that mechanism). `internal/agent/agent.go` = private boundary types between tools and the MCP protocol package. `frontend_build.go` = registers the `frontend:build` console command that runs `frontend/build.mjs` (DELETE).
6. **Old frontend build.** `frontend/build.mjs` + `vite.library.mjs` build library packages and produce `shared-*` chunks; `importmap.json` maps `react`, `react-dom`, `@inertiajs/react`, `@feluqa/inertia-admin` to them; `client.go` reads it with the Vite manifest and `client_root.go` rewrites assets to vendor URLs and emits the importmap. Apps today extend via Go `init` + `ExposeViews`/`FrontendSource` + `frontend:build` + `Panel.ClientPlugins`/`HostClient`.
7. **"admin" volume** (excl. node_modules, icons, .git; vendor and generated assets included): ~1,034 Go identifiers, 187 paths, 854 strings, 146 comments, 4 JSON keys. The rename is large and must be mechanical.
8. **Public API to keep by name** (log mapping): `admin.New(panels ...*Panel)`, `Panel`, `Page`, `Package`/`Panel.Packages`, `View func(*S,*PageCtx)(Node,error)`, `PageCtx`, `Ctx`, `ActionCtx`, `Outcome`, `Node`, field/layout/table DSL builders, `NewS`, `NewCustomField`, `NewAction`, `NewEffects`, `NewEmbed`, `NewTab`, `NewNode`, `NewNotification`, `From(ctx)`, `Timezone(ctx)`, `Admin.Panel`, `Admin.Panels`, `Panel.URL`, `Ctx.URL`, `WithAppearance`, `WithNavigation`.
9. **Frontend dependency map.** Updated user direction: use `@ui-sdk/react` + `@ui-sdk/core` for accessible React behaviors/components; remove Radix, TanStack, and `cmdk`. Data-table behavior is implemented in Feluqa against its Go props, with UI SDK controls/behaviors. Keep `input-otp` -> OTP; `lucide-react` icons; `class-variance-authority`, `clsx`, `tailwind-merge` styling utils; `sonner` toasts; `tw-animate-css` + Tailwind v4 styling. `react-hook-form` remains only while `ui/primitives/form.tsx` imports it. Build-only: `@vitejs/plugin-react`, `@tailwindcss/vite`, `vite`, `typescript`, type packages.
10. **tbtop parity.** tbtop source areas: app shell/auth user, render/block registry, structure/table, field renderers, Inertia form/effect/data helpers, media, UI, theme styles; broader field/table interactions (rich text, upload, drag reorder, charts, effects) than Feluqa's checked-in sources. Feluqa renderer parity is opaque (generated bundle only). No tbtop attribution exists in Feluqa frontend files; tbtop is MIT.

---

## 0. OPERATING RULES (binding)

1. **Never ask the human a question.** If ambiguous: use Part A, otherwise pick the option that best matches this document, write one line in `RESTRUCTURE_LOG.md` under `## Decisions`, continue.
2. **No backward compatibility.** No shims, aliases, deprecated wrappers, re-exports, old paths. Delete, don't deprecate.
3. **No per-step commits in this run.** Keep work on `main` and group related changes for review. Pure moves should remain mechanically identifiable in the diff.
4. **Focused checks while editing; full gate at Step 14.** Avoid repeating the full Go/npm suites after every small change. Record any known failures and run the full Go, npm, architecture, and manifest checks together at the end.
5. **If a gate fails**: fix it (up to 3 attempts). If still red, write the blocker under `## Blockers`, leave the work uncommitted, and report the blocker without claiming completion.
6. **Never edit compiled files** in `panel/dist/`. Regenerate them.
7. **Never copy code** to break an import cycle (section 4).
8. **API spellings here are illustrative; shapes are binding.** If the repo already has a public name (Discovery fact 8), keep it and log the mapping. Planned mapping: package `admin` -> `panel`; type `Admin` -> `panel.Host`; `admin.New` -> `panel.New`; `admin.From` -> `panel.From`; constructors move with their concept (`NewAction` -> `actions.NewAction`, `NewNotification` -> `notifications.NewNotification`, `NewTab/NewNode/NewEmbed` -> `schemas`, `NewCustomField` -> `forms`). Removed by design (replaced, not aliased): `Panel.LoginPath`, `Panel.Registration`, `Panel.PasswordReset` (-> `.Auth(...)`), `Client`, `DefaultClient`, `HostClient`, `Panel.ClientPlugins` (-> `.Frontend(...)` and Vite modules), `ExposeViews`, `ViewConfig`, `FrontendSource`, `frontend:build`.
9. **Dirty working tree**: stay on `main`; do not create a branch or commit in this run. Preserve all existing user changes. Never run destructive git commands.
10. **Vendor directory**: if `vendor/` is committed, keep it consistent after every `go.mod` change (`go mod tidy && go mod vendor`); delete `panels/vendor` if it exists. `vendor/` is always excluded from greps, the architecture test, and the "admin" rule.
11. **Output style**: no long console dumps in replies. Details go to `RESTRUCTURE_LOG.md`. Final report format: section 14.
12. **Resumable**: append completed work under `## Progress` in `RESTRUCTURE_LOG.md`; this run does not require an intermediate commit hash. If the session restarts, read the log and continue from the first unchecked step; never redo a checked step.
13. **Self-feedback**: after each work batch, run its checklist in section 12 ("Verify") and write any deviation in the log. After Step 14 run the self-review loop (section 13).

---

## 1. DECISIONS AND WHY

| # | Decision | Why |
|---|----------|-----|
| 1 | One Go module at the repo root. Delete `panels/go.mod` and `panels/go.sum`. | One module = one version, one tag, one `go.sum`. Two modules cause version skew and `replace` hacks (the current `replace => ..` is exactly that). Packages are the unit of modularity, not modules. |
| 2 | One Go package per concept (Filament model: `forms`, `tables`, `actions`, `schemas`, `notifications`, `widgets`, `support`, then the assembling `panel`). | "Where is X?" has one answer; that keeps an LLM agent reliable. Each package keeps only the dependencies it uses (e.g. `bluemonday` in `support/svg`, `x/image` + `nativewebp` in `media`, `goldmark` where markdown renders, `jsonschema` where used). |
| 3 | The word "admin" disappears from code, paths, routes, components. The assembly package is `panel`. | Feluqa hosts back-offices, portals, CRM, ERP. "Admin" is one use case. |
| 4 | Strict layers, enforced by a failing test. | Unenforced rules erode. |
| 5 | Auth is a package (`auth`) of Flows, Steps, Verifiers in a registry. Pages are schema-driven React components. | Apps differ (phone/OTP/registration). Defaults work with zero config; each variation is one line. |
| 6 | One canonical frontend source and integration, built by the app's own Vite in one pass. | One build, one React instance, one dev server. No importmap hacks, no separate library build. Feature-only dependencies stay feature-scoped. |
| 7 | Built bundle for zero-Node apps lives in `panel/dist/` (committed, generated). | `go get` downloads git sources, so `go:embed` assets must be in the tag. |
| 8 | CRM and ERP are plugins under `modules/`. Core never imports them. | Core must not know what a "deal" or "invoice" is. |
| 9 | `feluqa.json` is the single hand-edited version source. `feluqa.manifest.json` is generated. | Nothing drifts. |
| 10 | Feluqa and Laravel for Go are versioned independently, linked by a declared series. The real version is read from `go.mod`. | `go.mod` is the truth; a guard fails the build on mismatch. |
| 11 | `releases/`: hand-written notes for every `x.y.0`, auto entries for patches. | The website timeline needs human highlights/images; patches stay cheap. |

---

## 2. TARGET TREE

```
feluqa/
├── AGENTS.md  RULES.md  README.md  LICENSE  THIRD_PARTY_NOTICES.md
├── Makefile                   # web, package, manifest, test, check, sync
├── feluqa.json                # INPUT: version + Laravel for Go series
├── build-manifest.sh          # generates dist/feluqa.manifest*.json
├── go.mod / go.sum  (+ vendor/ if it was committed)   # ONE module: go.feluqa.numerimondes.com
├── feluqa.go                  # ONLY feluqa.Run(...). Nothing else at root.
├── package.json               # npm metadata + nested feluqa catalog metadata
│
├── support/                   # L0: enum mime names svg text netguard
├── config/  i18n/  icons/  permissions/      # L0
├── schemas/  data/                           # L1
├── forms/ tables/ actions/ notifications/ widgets/ media/ auth/   # L2
├── mcp/                                      # L3
├── panel/                     # L4: Panel, Host, Plugin, routing, HTTP, Inertia glue
│   ├── dist/                  #     GENERATED bundle (committed, linguist-generated)
│   ├── views/app.html         #     self-contained (no feluqa::layouts.simple-page dependency)
│   ├── lang/
│   └── internal/agent/
├── testkit/                   # L4 (was admintest)
├── modules/{common,crm,erp}/  # L5 plugins (skeletons)
├── site/                      # was simplesite/ + view/  (layer by actual imports)
│   └── templates/{components,layouts}/
├── agents/skills/             # Go skill installer + feluqa-panel/ skill (layer by actual imports)
│
├── frontend/                  # ALL frontend source = ONE npm package (section 5)
│   ├── package.json
│   ├── src/{ui,runtime}/       # shared frontend only
│   ├── vite/                  # the Vite plugin (compiled to frontend/dist/vite, gitignored)
│   └── tsconfig*.json
│
├── docs/
├── releases/v0.3.0/{release.json, notes.md, assets/}
└── internal/e2e/              # architecture_test.go, kitchensink, app/ (sample app)
```

Every Go package directory contains `doc.go`, `package.json` with `feluqa` catalog metadata, `lang/` if it has strings, tests next to the code, and an optional package-owned `frontend/` tree. Packages under `internal/` are exempt from `doc.go`/metadata but inherit their parent's layer for import checks.

---

## 3. MOVE MAP

Verify each move against real imports (`go list -deps`) before executing. Sources are relative to `panels/admin/` unless noted.

| From | To |
|---|---|
| whole `panels/admin` | first to `panel/` (step 3), then split (step 6) |
| `panels/enum` | `support/enum` |
| `names.go`, `mime.go`, `svg_sanitize.go`, `text.go`, `kindformat.go`, `consts.go`, `internal/netguard` | `support/{names,mime,svg,text,netguard}` |
| `layout.go`, `blocks.go`, `cond.go`, `rules.go`, `rulecheck.go`, `rulewalk.go`, `rule_messages.go`, `walk.go`, `meta.go`, `model_meta.go` | `schemas/` |
| `driver.go`, `driver_sql.go`, `modify*.go`, `like.go`, `replace.go`, `hostrules_db.go` | `data/` (if `hostrules_db.go` needs panel types: Cycle procedure, interface in `data/`) |
| `field.go`, `fields_*.go`, `form.go`, `form_typed.go`, `decode.go`, `options*.go`, `validation*.go` | `forms/` |
| `column.go`, `table.go`, `table_model.go`, `server_export.go` | `tables/` |
| `action.go`, `actions_*.go` | `actions/` |
| `notifications*.go` | `notifications/` |
| `widgets.go` | `widgets/` |
| `media*.go`, `uploads_config.go` | `media/` |
| `mcp_*.go`, `mcp/*` | `mcp/` |
| `auth_pages.go` | **delete**; replaced by `auth/` (step 9) |
| `server*.go`, `client*.go`, `shell_request.go`, `views_config.go`, `wire.go`, `extend.go`, `ctx.go`, `panel.go`, `package.go`, `s.go`, `options.go`, `intended_test.go`, `kitchensink_test.go` | stay in `panel/` (`client*.go` rewritten in step 8) |
| `admintest/*` | `testkit/` |
| `internal/agent` | `panel/internal/agent` |
| `skills_install*.go`, `panels/skills/*` | `agents/skills/` (skill folder `feluqa-admin` -> `feluqa-panel`) |
| `lang/{en,uk}.json` | split by owning package into `<pkg>/lang/` |
| `panels/ui/*` (TSX, CSS, hooks, lib, package.json) | `frontend/src/ui/` (its deps merge into `frontend/package.json`) |
| `panels/ui/config.go` | **delete** (it only feeds the removed `ExposeViews` registry) |
| old `frontend/*` (build.mjs, vite.library.mjs, typescript*.json) | `frontend/_old/` temporarily, deleted in step 8 |
| `client/bundle` | `panel/dist` (replaced by regeneration in step 8) |
| `client/views` | `panel/views` |
| root `config.go`, `i18n.go`, `icons.go`, `view.go`, `frontend_build.go` | **delete** (move useful content into its target package first) |
| `simplesite/`, `view/` | `site/` |

Unknown files: read them, place by what they do, log each decision. Packages not listed in the layer table (`site`, `agents/skills`, root `feluqa`) get the lowest layer their real imports allow; the root `feluqa` package is layer 6 (entry point, may import anything); log each.

---

## 4. LAYERS (enforced by test)

```
L0  support config i18n icons permissions   imports: stdlib + third party only
L1  schemas data                            imports: L0
L2  forms tables actions notifications
    widgets media auth                      imports: L0, L1, plus ONLY these L2 edges:
                                            tables->forms, actions->forms, media->forms, auth->forms
L3  mcp                                     imports: L0-L2
L4  panel testkit                           panel imports L0-L3; testkit imports L0-L3 + declared panel edge
L5  modules/*                               imports: L0-L4; no module imports another except via a declared dependency
L6  root feluqa (entry)                     imports: anything
```

`auth` must NOT import `panel`. `testkit -> panel` is declared in `testkit/package.json` because tests exercise the real HTTP surface. Core never imports `modules/*`. Third-party imports (including `go.laravel.com/...`) are unrestricted at any layer.

`internal/e2e/architecture_test.go` runs `go list -json ./...` (vendor is excluded by Go), maps each package to its layer (from `package.json`), and fails on:
- any upward or forbidden import;
- any non-`internal` package missing `doc.go` or `package.json`;
- any path or Go identifier containing `admin` (case-insensitive; scan identifiers with `go/parser`);
- any catch-all directory named `utils`, `helpers`, `misc`, `common` (except `modules/common`).

**Cycle procedure**: never copy code. Either (a) move the shared type down to the lower package, or (b) define a small interface in the lower package and implement it in the upper one. Log the choice.

---

## 5. FRONTEND: ONE PACKAGE, ONE BUILD

**Goal**: an app runs `npm run build` (or `npm run dev`) at ITS root. One Vite run compiles the app's pages AND Feluqa's UI/pages. No separate Feluqa build, no importmap, one React instance.

`frontend/` is ONE npm package (name from A4) shipping **TypeScript/TSX source** plus a compiled Vite plugin (`dist/vite`, built by `prepack`, gitignored).

**Dependency boundaries (A12)**: one package does not mean every app installs every feature dependency.
- *Regular dependencies* (always installed, used by shell/auth/core UI): `@ui-sdk/react`, its `@ui-sdk/core` peer, `class-variance-authority`, `clsx`, `tailwind-merge`, `lucide-react`, `sonner`, `tw-animate-css`, and `input-otp`.
- *Optional peer dependencies* (`peerDependenciesMeta.<dep>.optional = true`, one feature each): keep only dependencies used by the enabled optional feature and listed with their setup error. Feluqa owns sorting/search/pagination/selection behavior for tables; no TanStack dependency.
- Required peers: `react`, `react-dom`, `@inertiajs/react`, `vite`, `tailwindcss` with **real version ranges** taken from the versions the repo already uses.
- `react-hook-form`: remove unless the new `SchemaForm`/`form` primitive actually imports it; log the outcome.
- The plugin option `features` (default: every feature whose optional deps resolve) controls what is bundled. The plugin generates the virtual page/field registry **from a filesystem scan of enabled features** (not a blind `import.meta.glob`), so disabled features never reach resolution. Enabling a feature whose optional dependency is missing fails with a clear setup message naming the dependency. Heavy features load through dynamic `import()` (lazy chunks).
- The standalone build for `panel/dist` enables every feature (this repo has all deps as devDependencies).

**Canonical source map**

| Current location | New canonical location | Treatment |
|---|---|---|
| `panels/ui/{primitives,composites,layouts,hooks,lib,styles}/` | `frontend/src/ui/` | Move checked-in React UI source (step 3, pure `git mv`). |
| `panels/admin/client/bundle/` | generated `panel/dist/` | Output only. Never hand-edit minified assets. |
| TSX sources named in `bundle/.vite/manifest.json` (`../src/...`), absent from the checkout | owning Go package's `<package>/frontend/` tree | **Use the old manifest's file names as the target layout** (renamed to drop "admin"); place each page, feature, and renderer beside its Go concept. Port/rebuild from `tbtop/packages/client` (MIT) adapted to the Go-emitted Inertia props, with provenance recorded. |
| `bundle/importmap.json`, `shared-*` chunks | none | Removed after the unified build passes. |

**Provenance / license (MIT)**: any code reused from `tbtop` keeps its copyright and MIT notice. Add `THIRD_PARTY_NOTICES.md` (tbtop copyright + full MIT text) and a header comment `// Adapted from @tbtop/inertia-admin (MIT), see THIRD_PARTY_NOTICES.md` on every adapted file. Record in `RESTRUCTURE_LOG.md` a `## tbtop parity map` table: tbtop source area -> Feluqa file -> status (`ported`, `rebuilt`, `n/a`, `missing`) -> notes.

**Parity acceptance (the self-check that replaces "trust the bundle")**: (1) every node/field/column/widget/layout `type` string that the Go side can emit (enumerate it from `schemas/`, `forms/`, `tables/`, `widgets/`, and the kitchensink fixture) must have a registered renderer in the frontend registry; add a Go test that dumps the emitted type list to a JSON file and a TS test that fails if any type has no renderer. (2) The old bundle's manifest entry list must each map to a new source file or be justified as dropped in the log. Gaps are `missing` entries in the parity map plus a clear fallback renderer that shows the unsupported type (never a blank page).

Keep Inertia protocol integration distinct from the renderer: Go produces page data, React consumes it. `@tbtop/inertia-admin` is not used by the new build.

`frontend/package.json` (shape; use real versions):

```json
{
  "name": "@feluqa/frontend",
  "version": "0.3.0",
  "type": "module",
  "files": ["src", "dist"],
  "exports": {
    ".": "./src/runtime/index.ts",
    "./ui": "./src/ui/index.ts",
    "./ui/*": "./src/ui/*",
    "./packages/*/frontend/*": "./dist/packages/*/frontend/*",
    "./styles.css": "./src/ui/styles/index.css",
    "./vite": { "types": "./dist/vite/index.d.ts", "default": "./dist/vite/index.js" }
  },
  "dependencies": { "...": "regular deps listed above" },
  "peerDependencies": { "react": "^<real>", "react-dom": "^<real>", "@inertiajs/react": "^<real>", "vite": "^<real>", "tailwindcss": "^<real>" },
  "peerDependenciesMeta": { "react-day-picker": { "optional": true }, "...": "one entry per optional feature dep" },
  "scripts": {
    "build": "vite build --config vite/standalone.config.ts",
    "build:plugin": "tsc -p vite/tsconfig.json",
    "prepack": "npm run build:plugin",
    "typecheck": "tsc --noEmit"
  }
}
```

**The Vite plugin** (`@feluqa/frontend/vite`), what the app writes:

```ts
// app/vite.config.ts
import { defineConfig } from "vite";
import feluqa from "@feluqa/frontend/vite";

export default defineConfig({
  plugins: [
    feluqa({
      pages: "resources/js/pages",   // app pages; same name overrides a Feluqa page
      modules: ["crm"],              // opt-in module frontends; omit if unused
      features: undefined,           // default: all features whose optional deps resolve
      outDir: "public/build",
    }),
  ],
});
```

```json
{ "dev": "vite", "build": "vite build" }
```

The plugin:
1. Registers React, Tailwind, and the aliases for `@feluqa/frontend/*`; dedupes `react`, `react-dom`, `@inertiajs/react`.
2. Exposes the virtual module `virtual:feluqa/pages` (lazy imports) over (a) Feluqa pages, (b) enabled module pages, (c) the app's `pages` dir. **Resolution order: app first, then module, then Feluqa.** Component names are `feluqa/<package>/<Page>`.
3. Generates the entry (`createFeluqaApp({ resolve })`), so apps write no bootstrap code.
4. Emits Vite's `manifest.json` in `outDir` for the Go side.
5. **Version lock**: when the app root contains `go.mod`, startup runs `go list -m -f '{{.Version}}' go.feluqa.numerimondes.com` and compares it to the npm package version. A mismatch fails with `Go module vX but npm package vY: update both`. Other language implementations do not need Go installed. Opt-out only via `feluqa({ strictVersion: false })`.
6. In dev, uses the fixed localhost port `5173`; set `FELUQA_DEV=1` on the Go app process. No marker file is written.

**Go side (3 sources, same contract)**:

| Mode | When | What the panel serves |
|---|---|---|
| Embedded default | app has no custom pages | `panel/dist` (zero Node for the app) |
| App build | app ran `vite build` | the app's `outDir` embedded by the app with `//go:embed all:public/build`, read through its `manifest.json` |
| Dev | `FELUQA_DEV=1` | script tags to the Vite dev server at `http://localhost:5173` (HMR) |

Option (spelling illustrative): `panel.New("app").Frontend(panel.EmbeddedBuild(buildFS))`. Default is the embedded `panel/dist`. Rewrite `client.go`/`client_root.go` to read the Vite manifest directly (no importmap); the Inertia asset version is a hash of the manifest.

**This repo's own build** uses the same plugin in standalone mode: `make web` writes `panel/dist/`. Old `build.mjs`, `vite.library.mjs`, `typescript*.json`, importmap/`shared-*` are deleted once the new build passes the smoke test.

**Dev inside this repo**: `frontend/` is an npm workspace root; the sample app `internal/e2e/app/` consumes it via `"@feluqa/frontend": "workspace:*"` (or `file:../../frontend`); no `go.work`.

**Renames**: `AdminErrorPage` -> `ErrorPage` (`panel/frontend/pages/ErrorPage.tsx`); `@feluqa/inertia-admin` and its shared chunk disappear.

`.gitattributes`: `panel/dist/** linguist-generated=true -diff`. `.gitignore`: `frontend/dist`, `node_modules`. CI check (document in `Makefile`): `make web && git diff --exit-code panel/dist`.

---

## 6. AUTH (default AND extensible)

Goal: `login`, `register`, `forgot-password`, `reset-password`, `verify-email` work with zero config. An app can add, replace, disable, reconfigure any. Phone: none, optional, or required, with or without OTP.

Replaces the old Go-DSL `auth_pages.go` (Discovery fact 3). The new flows emit component name + props (section 7), not `S` pages. `intended_test.go` (return to intended page after sign-in) must keep passing.

```go
package auth   // imports: stdlib, support, i18n, data, forms, go.laravel.com/* (alias lauth for its auth). NEVER panel.

type Flow interface {
    ID() string                         // "login", "register", ...
    Path() string                       // default "/login" (under the panel prefix)
    Component() string                  // "feluqa/auth/Login"
    Schema(r *Request) forms.Schema
    Submit(r *Request, d forms.Data) (Outcome, error)
}

type Step interface {
    ID() string
    Needed(r *Request) bool
    Run(r *Request, s *State) (Outcome, error)
}

type Verifier interface {
    Start(ctx context.Context, target string) (challengeID string, err error)
    Check(ctx context.Context, challengeID, code string) error
}

type ChallengeStore interface { /* Save, Load, Delete; default SQL through data/ */ }
```

Builder:

```go
panel.New("app").Auth(
    auth.New().
        Register(auth.RegisterDefault().With(auth.Phone().Required().Verify(auth.OTP(mySMS)))).
        Replace("login", myLoginFlow).
        Disable("verify-email"),
)
// No verification: auth.Phone().Optional() or .Required()
// Login by phone:  auth.New().LoginWith(auth.Email, auth.Phone)
```

Rules:
- `auth.New()` starts from `Defaults()`. Mutation verbs: `Add`, `Replace`, `Disable`, `With(step)`.
- Unknown ID in `Replace`/`Disable` = **startup error**, never a silent no-op.
- Register is a pipeline `Form -> [PhoneVerify] -> [EmailVerify] -> CreateUser -> Login`; bracketed steps exist only if configured.
- Build on Laravel for Go's primitives (Discovery fact 4): `lauth.Users[U]`, `lauth.Attempt`, `lauth.Login`, `lauth.Logout`, `hash.*`, `lauth.SendResetLink*`/`ValidateResetToken`/`ResetPassword`, `mail.Send`, `rate.*`. The user type `U` is generic in Laravel: keep the public builder non-generic by resolving `U` from Laravel's `Options.Users` at panel mount (or use `auth.New[U]()` if that is impossible); log the choice. Where something is missing (user creation, email-verification marking), define a minimal interface in `auth/` (`UserStore`, `Mailer`), give a default implementation over `data/`, and log it.
- Ship `auth.LogVerifier` (dev only, prints codes). No vendor SMS (A8).

Security (all mandatory, all tested):
- Forgot-password returns the same response and similar timing class whether or not the account exists.
- OTP codes hashed at rest, TTL 5 min, max 5 attempts per challenge, constant-time compare, resend cooldown 30 s.
- Rate-limit login, forgot-password, OTP start, OTP check per IP and per target (use `rate.*`).
- Reset tokens single-use, hashed at rest, TTL 60 min.
- Login/register errors never reveal which field was wrong beyond validation messages.

Translations: `auth/lang/{en,uk}.json`; every user-facing string goes through `i18n`.

---

## 7. AUTH PAGES (React, built from scratch)

Location `auth/frontend/pages/`. Built only from shared `frontend/src/ui` primitives (`form`, `input`, `input-otp`, `button`, `card`, `alert`, `label`) and composites (`password-input`).

- `AuthLayout.tsx`: centered card, logo slot, locale switcher, dark mode.
- `SchemaForm.tsx`: renders a serialized `forms.Schema` (text, email, password, tel, checkbox, select) with server errors.
- `FlowPage.tsx`: `AuthLayout` + `SchemaForm` + footer links.
- `Login.tsx`, `Register.tsx`, `ForgotPassword.tsx`, `ResetPassword.tsx`, `VerifyEmail.tsx`: thin wrappers around `FlowPage` (thin on purpose so apps override one page without touching others).
- `VerifyPhone.tsx`: OTP entry with `input-otp`, resend with cooldown, "wrong number" link.

Props contract (Go emits exactly this, nothing else):

```ts
type FlowProps = {
  flow: { id: string; title: string; description?: string; action: string; method: "post" };
  schema: SerializedSchema;
  links: { flow: string; href: string; label: string }[];
  status?: string;
  verify?: { channel: "sms" | "email" | "whatsapp"; target: string; resendIn: number };
  errors: Record<string, string>;
};
```

Adding a phone field in Go needs zero frontend change. Go never emits markup. Accessibility: labels bound to inputs, `aria-live` errors, focus first invalid field, autocomplete attributes (`username`, `current-password`, `new-password`, `one-time-code`).

---

## 8. PLUGIN CONTRACT (apps, CRM, ERP)

```go
package panel

type Plugin interface {
    ID() string
    Register(p *Panel)   // add resources, pages, widgets, auth flows, nav items
    Boot(p *Panel)       // after all plugins are registered
}
```

`modules/crm` and `modules/erp` each expose `func Plugin() panel.Plugin`; each module owns its frontend under `modules/<name>/frontend/`, bundled only when listed in `feluqa({ modules: [...] })`. The npm prepack includes generated copies of these canonical sources under `dist/packages/modules/<name>/frontend/`; no module components are authored under `frontend/src/modules`. Shared primitives (Money, Address, Party, Tax) go in `modules/common`. **Empty skeletons only** (`doc.go`, package `package.json` with nested `feluqa` metadata, `Plugin()` stub, empty frontend folder with a README line). No business logic.

---

## 9. VERSIONING, MANIFEST, RELEASES

`feluqa.json`:

```json
{
  "version": "0.3.0",
  "laravelGo": { "module": "go.laravel.com", "series": "v0.3" }
}
```

Rules:
- Feluqa and Laravel for Go versions are independent. `laravelGo.series` is the `MAJOR.MINOR` this release is built and tested against. The actual version is read from `go.mod`; mismatch makes `build-manifest.sh` fail.
- The npm package version MUST equal the Feluqa version (`make sync` writes it, the script verifies it).
- MAJOR = breaking public API; MINOR = new feature/package or new Laravel for Go series; PATCH = fixes. Before 1.0, MINOR may break; no deprecation shims.
- Every `x.y.0` needs `releases/vX.Y.0/` with hand-written notes.

```
releases/v0.3.0/
├── release.json   {"version","date","title","summary","highlights":[],"breaking":[],"images":["assets/hero.png"],"laravelGo":{"series":"v0.3"}}
├── notes.md
└── assets/
```

Outputs (in `dist/`, deterministic: commit date only, no wall-clock time):
- `feluqa.manifest.json`: schema version; Feluqa version/commit/dirty; Laravel for Go version (go.mod) + series; npm name/version; Go toolchain; **packages** (id, name, description, icon, status, layer, import path, dir, internal deps); **external Go dependencies**; optional dependency graph; frontend deps (regular + optional peers) and bundle hash; pointer to the timeline.
- `feluqa.manifest.timeline.json`: all releases newest first, with notes, images (copied to `dist/timeline-assets/<version>/`), content digest per release. **Append-only**: with `PREVIOUS_TIMELINE=<published file>` the script fails if a published release disappeared or changed.

Per-package `package.json` (npm fields stay at the top level; Feluqa catalog metadata is nested):

```json
{
  "name": "@feluqa/forms",
  "version": "0.3.0",
  "description": "Field types, validation and decoding.",
  "license": "EPL-2.0",
  "private": true,
  "feluqa": {
    "id": "forms", "name": "Forms", "icon": "lucide:text-cursor-input",
    "status": "beta", "layer": 2, "since": "0.3.0", "dependsOn": []
  }
}
```

`status` is `stable | beta | experimental`. Give every package a sensible lucide icon. Modules also declare `"dependsOn": []`.

### `build-manifest.sh` (repo root, `chmod +x`)

```bash
#!/usr/bin/env bash
# Generates dist/feluqa.manifest.json and dist/feluqa.manifest.timeline.json
# Usage: ./build-manifest.sh   (env: OUT_DIR, WITH_GRAPH=1, PREVIOUS_TIMELINE=path)
set -euo pipefail
shopt -s nullglob

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"
OUT="${OUT_DIR:-dist}"
WITH_GRAPH="${WITH_GRAPH:-0}"
PREVIOUS_TIMELINE="${PREVIOUS_TIMELINE:-}"

fail() { echo "error: $*" >&2; exit 1; }
for bin in go jq git sha256sum; do command -v "$bin" >/dev/null || fail "missing tool: $bin"; done
[[ -f feluqa.json ]] || fail "feluqa.json not found"
[[ -f frontend/package.json ]] || fail "frontend/package.json not found"

# A committed vendor/ directory breaks `go list -m all` and `go mod graph`; list from the module cache instead.
export GOFLAGS="${GOFLAGS:--mod=mod}"

TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT
mkdir -p "$OUT/timeline-assets"

MODULE="$(go list -m)"
FELUQA_VERSION="$(jq -r .version feluqa.json)"
LG_MODULE="$(jq -r .laravelGo.module feluqa.json)"
LG_SERIES="$(jq -r .laravelGo.series feluqa.json)"
LG_VERSION="$(go list -m -f '{{.Version}}' "$LG_MODULE" 2>/dev/null)" \
  || fail "Laravel for Go module '$LG_MODULE' not found in go.mod"
NPM_NAME="$(jq -r .name frontend/package.json)"
NPM_VERSION="$(jq -r .version frontend/package.json)"

# Guard 1: go.mod must satisfy the declared series (v0.3 matches v0.3.*, not v0.30.*).
case "$LG_VERSION" in
  "$LG_SERIES".*) ;;
  *) fail "go.mod resolves Laravel for Go $LG_VERSION but feluqa.json declares series $LG_SERIES" ;;
esac

# Guard 2: every x.y.0 release needs hand-written notes.
if [[ "$FELUQA_VERSION" =~ ^[0-9]+\.[0-9]+\.0$ && ! -d "releases/v$FELUQA_VERSION" ]]; then
  fail "releases/v$FELUQA_VERSION/ is required for a minor/major release"
fi

# Guard 3: npm and Feluqa versions move together.
[[ "$NPM_VERSION" == "$FELUQA_VERSION" ]] \
  || fail "frontend/package.json is $NPM_VERSION but feluqa.json is $FELUQA_VERSION (run: make sync)"

COMMIT="$(git rev-parse HEAD)"
COMMITTED_AT="$(git log -1 --format=%cI)"
DIRTY=0; [[ -n "$(git status --porcelain)" ]] && DIRTY=1

# ---- package metadata ------------------------------------------------------
while IFS= read -r -d '' f; do
  dir="$(dirname "$f")"; dir="${dir#./}"
  jq --arg dir "$dir" '. + {dir: $dir}' "$f"
done < <(find . -name package.json -not -path '*/node_modules/*' -not -path './vendor/*' -print0) \
  | jq -s '.' > "$TMP/meta.json"

go list -json ./... | jq -s --arg mod "$MODULE" --arg root "$ROOT" --slurpfile metafile "$TMP/meta.json" '
  ($metafile[0] | map({key: .dir, value: .}) | from_entries) as $byDir
  | map(select(.ImportPath | contains("/internal/") | not))
  | map(
      (if .Dir == $root then "." else (.Dir | ltrimstr($root + "/")) end) as $dir
      | ($byDir[$dir] // {}) as $m
      | ($m.feluqa // {}) as $f
      | {
          id: $f.id, name: $f.name, description: ($m.description // ""), icon: $f.icon,
          status: $f.status, layer: $f.layer, since: $f.since,
          importPath: .ImportPath, dir: $dir, goName: .Name, doc: (.Doc // ""),
          dependsOn: ($f.dependsOn // [])
        }
    )
  | sort_by(.importPath)' > "$TMP/packages.json"

MISSING="$(jq -r '.[] | select(.id == null or .name == null or .description == null or .icon == null or .status == null or .layer == null or .since == null) | .importPath' "$TMP/packages.json")"
[[ -z "$MISSING" ]] || { echo "$MISSING" >&2; fail "packages above lack package.json"; }

# ---- Go dependencies -------------------------------------------------------
go list -m -json all | jq -s '[.[] | select(.Main != true)
  | {path: .Path, version: .Version, indirect: (.Indirect // false)}]' > "$TMP/deps.json"

if [[ "$WITH_GRAPH" == "1" ]]; then
  go mod graph | jq -R -s 'split("\n") | map(select(length > 0) | split(" ") | {from: .[0], to: .[1]})' > "$TMP/graph.json"
else
  echo null > "$TMP/graph.json"
fi

# ---- frontend --------------------------------------------------------------
BUNDLE_HASH=""
if [[ -d panel/dist ]]; then
  BUNDLE_HASH="$(find panel/dist -type f -print0 | sort -z | xargs -0 sha256sum | sha256sum | cut -d' ' -f1)"
fi
jq --arg h "$BUNDLE_HASH" '{
  dependencies: (.dependencies // {}),
  peerDependencies: (.peerDependencies // {}),
  peerDependenciesMeta: (.peerDependenciesMeta // {}),
  devDependencies: (.devDependencies // {}),
  bundleSha256: $h}' frontend/package.json > "$TMP/frontend.json"

# ---- timeline --------------------------------------------------------------
for dir in releases/v*/; do
  v="$(basename "$dir")"
  [[ -f "$dir/release.json" && -f "$dir/notes.md" ]] || fail "release $v needs release.json and notes.md"
  if [[ -d "$dir/assets" ]]; then
    mkdir -p "$OUT/timeline-assets/$v"; cp -R "$dir/assets/." "$OUT/timeline-assets/$v/"
  fi
  digest="$(find "$dir" -type f -print0 | sort -z | xargs -0 cat | sha256sum | cut -d' ' -f1)"
  jq --rawfile notes "$dir/notes.md" --arg id "$v" --arg digest "$digest" '
    . + {id: $id, notes: $notes, digest: $digest,
         images: ((.images // []) | map({src: ., url: ("timeline-assets/" + $id + "/" + sub("^assets/"; ""))}))}' \
    "$dir/release.json"
done | jq -s 'sort_by(.date) | reverse' > "$TMP/timeline.json"

# Guard 4: the timeline is append-only.
if [[ -n "$PREVIOUS_TIMELINE" && -f "$PREVIOUS_TIMELINE" ]]; then
  jq -e --slurpfile prev "$PREVIOUS_TIMELINE" '
    . as $cur | $prev[0].releases
    | all(.[]; . as $p | any($cur[]; .id == $p.id and .digest == $p.digest))' \
    "$TMP/timeline.json" >/dev/null || fail "published releases were modified or removed"
fi

jq -n --slurpfile releases "$TMP/timeline.json" --arg at "$COMMITTED_AT" \
  '{schemaVersion: 1, committedAt: $at, releases: $releases[0]}' > "$OUT/feluqa.manifest.timeline.json"

# ---- manifest --------------------------------------------------------------
jq -n \
  --slurpfile packages "$TMP/packages.json" --slurpfile deps "$TMP/deps.json" \
  --slurpfile graph "$TMP/graph.json" --slurpfile frontend "$TMP/frontend.json" \
  --slurpfile tl "$TMP/timeline.json" \
  --arg module "$MODULE" --arg fv "$FELUQA_VERSION" --arg commit "$COMMIT" \
  --arg at "$COMMITTED_AT" --arg dirty "$DIRTY" \
  --arg lgm "$LG_MODULE" --arg lgv "$LG_VERSION" --arg lgs "$LG_SERIES" \
  --arg npmName "$NPM_NAME" --arg npmVersion "$NPM_VERSION" \
  --arg goV "$(go env GOVERSION)" '
  {
    schemaVersion: 1,
    feluqa: {module: $module, version: $fv, commit: $commit, committedAt: $at, dirty: ($dirty == "1")},
    laravelGo: {module: $lgm, version: $lgv, series: $lgs, resolvedFrom: "go.mod"},
    npm: {name: $npmName, version: $npmVersion},
    toolchain: {go: $goV},
    packages: $packages[0],
    dependencies: $deps[0],
    dependencyGraph: $graph[0],
    frontend: $frontend[0],
    timeline: {file: "feluqa.manifest.timeline.json", count: ($tl[0] | length), latest: ($tl[0][0].version // null)}
  }' > "$OUT/feluqa.manifest.json"

echo "wrote $OUT/feluqa.manifest.json and $OUT/feluqa.manifest.timeline.json"
```

If the script misbehaves on this repo (jq/Go quirks), fix the script and log it; its guards must stay.

The website (`https://go.feluqa.numerimondes.com/`) consumes `feluqa.manifest.json` (package cards with `packages[].icon`, versions block, dependency view) and `feluqa.manifest.timeline.json` (timeline page). Image URLs resolve relative to the timeline file.

`Makefile` targets: `web` (build `panel/dist`), `package` (build the Vite plugin), `manifest` (`./build-manifest.sh`), `test` (`go build/vet/test` + `npm --prefix frontend run typecheck`), `sync` (`npm --prefix frontend pkg set version=$(jq -r .version feluqa.json)`), `check` (`sync`, `test`, `web`, `git diff --exit-code panel/dist`, `manifest`).

`docs/releasing.md`: edit `feluqa.json` -> `make sync` -> write `releases/vX.Y.0/` -> `make check` -> tag `vX.Y.Z` -> publish the matching npm package. `@feluqa/frontend@0.3.0` is already published.

---

## 10. `AGENTS.md` AND `RULES.md` (create verbatim)

`AGENTS.md`:

````markdown
# Agent entry point
Read `RULES.md` fully before any change. It is binding. Do not ask the human questions: apply the rules, log decisions in RESTRUCTURE_LOG.md (or the task's log), continue.
Before editing a package, read its `doc.go`. Architecture overview: `docs/architecture.md`.
Never edit `panel/dist/`. Never run destructive git commands. One task = one commit.
````

`RULES.md`:

````markdown
# Feluqa rules (binding)

1. Placement: code goes in the package that owns the concept (docs/architecture.md). Never create a catch-all package or file (utils, helpers, misc, stuff).
2. Layering: L0 support config i18n icons permissions; L1 schemas data; L2 forms tables actions notifications widgets media auth; L3 mcp; L4 panel testkit; L5 modules. A package imports only lower layers, plus the L2 edges tables->forms, actions->forms, media->forms, auth->forms. internal/e2e/architecture_test.go enforces this.
3. Naming: the word "admin" is forbidden in identifiers, paths, routes and component names. Use "panel".
4. File size: aim under 400 lines. One concept per file; the file name is the concept (field_text.go).
5. Every Go package has doc.go and package.json. New package = both files in the same commit.
6. No backward compatibility: no shims, aliases, deprecated wrappers, old-path re-exports. Delete, don't deprecate.
7. Moves and edits never share a commit. Moves use git mv. Import rewrites are mechanical and verified.
8. Every commit passes: go build ./... && go vet ./... && go test ./...
9. Frontend: edit frontend/ only. panel/dist is generated (make web). Pages are resolved app first, then module, then Feluqa, under the namespace feluqa/<package>/<Page>. There is ONE npm package and ONE build; never add a second build pipeline or an importmap.
10. Auth customization goes through auth.Flow / auth.Step / auth.Verifier. Never hard-code an auth page or field in panel/.
11. core never imports modules/*. Modules never import each other without a declared dependency in their package.json.
12. Versions: edit only feluqa.json, then run make sync. Never hand-edit dist/ or the manifest. Minor/major releases require releases/vX.Y.0/ with notes.
13. Tests live next to the code; cross-package tests live in internal/e2e.
14. Import cycle: move the shared type down a layer or define an interface in the lower package. Never duplicate code.
15. Ambiguity: apply the documented default, log the decision, continue. Do not stop to ask.
16. Dependencies stay at the smallest Go package or opt-in frontend feature that needs them. Shared runtime deps (React, Inertia) are deduplicated. Never add a feature-only dependency to the core.
17. Code reused from third parties keeps its license notice in THIRD_PARTY_NOTICES.md and a header comment on the file.
````

---

## 11. NEW `README.md` (create verbatim in step 13)

````markdown
# Feluqa

Feluqa is a framework for building back offices, internal tools, and business applications.
Its language implementations share an Inertia and React frontend package while keeping their
backend integrations in their own repositories and runtimes.

This repository contains the Go implementation, built on Laravel for Go. The frontend is
published separately as `@feluqa/frontend` and can be used by Go, Rust, and future implementations
that emit the shared Inertia page and component contract.

## Install

    go get go.feluqa.numerimondes.com@v0.3.0
    npm install @feluqa/frontend@0.3.0

## Start a Go application

    package main

    import (
        "app/bootstrap"
        feluqa "go.feluqa.numerimondes.com"
    )

    func main() { feluqa.Run(bootstrap.Options()) }

## Shared frontend

    import { defineConfig } from "vite";
    import feluqa from "@feluqa/frontend/vite";
    export default defineConfig({ plugins: [feluqa({ pages: "resources/js/pages" })] });

The package supplies the shared React/Inertia runtime, UI SDK components, feature renderers, and
Vite plugin. A Go app uses automatic `public/build` discovery; other language implementations use
the same runtime and Vite manifest contract.

## Simple sites

Simple content sites render HTML with native templates. The Go `site` package uses
`html/template` and does not need the React frontend.

See `docs/architecture.md`, `docs/frontend-build.md`, and `docs/custom-auth.md`.

## License

Eclipse Public License 2.0. See LICENSE. Bundled icon assets may carry their own upstream terms.
Portions adapted from `@tbtop/inertia-admin` are documented in THIRD_PARTY_NOTICES.md.
````

---

## 12. STEPS (execute in order; each ends with Verify, then the gate, then commit)

**Step 0: Baseline (only `RESTRUCTURE_LOG.md` is created).**
Create `RESTRUCTURE_LOG.md` with `## Progress`, `## Decisions`, `## Blockers`, `## Notes`, `## tbtop parity map`. DISCOVERY facts above are already known: do not re-investigate. Record the known baseline: root green; `panels` `go test` red with `feluqa::layouts.simple-page` (run `go test ./... 2>&1 | grep -E '^(--- FAIL|FAIL)'` in `panels/` and store the list of failing test names under `## Notes` as the baseline set). Verify: log file exists.

**Step 1: Safety.** Stay on `main`. Do not create a branch, commit, or tag in this run. Preserve existing worktree changes.

**Step 2: Single module.** Merge `panels/go.mod` requirements into root `go.mod` (`nativewebp`, `regexp2`, `bluemonday`, `jsonschema/v6`, `goldmark`, `x/image`; drop the self `require`/`replace` of Feluqa), delete `panels/go.mod`, `panels/go.sum`, `panels/vendor` if any, rewrite import paths from `.../panels/...` to the root module, `go mod tidy` (+ `go mod vendor` if `vendor/` is committed). Gate = no new failure versus baseline.

**Step 3: Rename the monolith and relocate trees (pure moves, per section 3).** `git mv panels/admin panel` then rename `package admin` -> `package panel` and rewrite imports in a separate content commit. Moves: `panels/enum` -> `support/enum`; `panels/skills` -> `agents/skills`; `panels/ui` -> `frontend/src/ui` (old `frontend/*` -> `frontend/_old/`); `panel/client/bundle` -> `panel/dist`; `panel/client/views` -> `panel/views`; `panel/admintest` -> `testkit`; `panel/mcp` -> `mcp`; delete `panels/ui/config.go`; delete the empty `panels/`. Fix `go:embed` paths. Gate = no new failure versus baseline.

**Step 4: Delete root shims and fix the baseline.** Remove root `config.go`, `i18n.go`, `icons.go`, `view.go`, `frontend_build.go` (the `ExposeViews`/`RegisterViews`/`FrontendSource` mechanism and the `frontend:build` command go away). Move `simplesite/` and `view/` into `site/`. `feluqa.go` keeps only `Run`. Make `panel/views/app.html` self-contained (no `feluqa::layouts.simple-page`) and have `panel` register its own views directly with Laravel's view API. **The step is done only when `go test ./...` is fully green** (the baseline failure must be gone; if a residual failure is unrelated to views, log it under `## Blockers` after 3 attempts). Gate: full green from here on.

**Step 5: Remove "admin".** `grep -rniI admin .` excluding `vendor`, `node_modules`, `icons/`, `releases/`, `panel/dist` (regenerated in step 8), `LICENSE`, `THIRD_PARTY_NOTICES.md`, `RULES.md`, `AGENTS.md`, `RESTRUCTURE_LOG.md`, `DISCOVERY.md`. Mechanical, word-boundary-aware rename in this order: Go identifiers (use `gofmt -r` or `gopls rename`, never blind `sed` on identifiers inside vendored/third-party text), then paths, strings, comments, JSON keys, TSX/HTML. Apply the mapping in rule 0.8 (`Admin` -> `Host`, `AdminErrorPage` -> `ErrorPage`, skill `feluqa-admin` -> `feluqa-panel`, role names -> `owner`). Default route prefix per A5. Gate: grep empty, then build/vet/test.

**Step 6: Extract packages bottom-up**, in order: `support`, `schemas`, `data`, `forms`, `tables`, `actions`, `notifications`, `widgets`, `media`, `mcp`. For each: move files, fix package names/imports, apply the Cycle procedure, add `doc.go` + `package.json`, and split `lang/*.json` keys into `<pkg>/lang/`. Keep moves mechanically identifiable. Third-party imports move with their code. Run focused checks during extraction and the full gate at Step 14.

**Step 7: Architecture test.** Add `internal/e2e/architecture_test.go` (section 4), including the layer assignment for `site`, `agents/skills` and the root package. Fix every violation. Gate.

**Step 8: Unified frontend build (sub-steps, focused checks; no commits in this run).**
- **8a** workspace + `frontend/package.json` (merge `panels/ui` deps, apply the dependency boundaries of section 5, real peer ranges), tsconfigs, `.gitignore`, `.gitattributes`.
- **8b** Vite plugin (`frontend/vite/`), runtime (`createFeluqaApp`, app-first resolver, virtual registry from a filesystem scan), `vite/standalone.config.ts`, `Makefile` `web`/`package`.
- **8c** Renderer/fields/pages port: audit `../tbtop/packages/client` against the old bundle manifest; port/rebuild in feature batches (app shell + registry, structure/table, field renderers, Inertia form/effect/data helpers, media/upload, theme styles), headers + `THIRD_PARTY_NOTICES.md`, `## tbtop parity map` filled, unsupported types use a visible fallback renderer. Add the parity tests from section 5 (Go dumps emitted types; TS test checks renderer coverage).
- **8d** Go side: `panel.Frontend(...)` with the three modes, rewrite `client.go`/`client_root.go` to use the Vite manifest, delete `Client`, `DefaultClient`, `HostClient`, `ClientPlugins`.
- **8e** Sample app `internal/e2e/app/` + smoke test: `vite build` succeeds and a same-named app page overrides a Feluqa page; test that the version lock fires on mismatch.
- **8f** Delete `frontend/_old/`, importmap, `shared-*`; run `make web` to regenerate `panel/dist`.
Do not import `@tbtop/inertia-admin`. Gate: `make web` succeeds, then build/vet/test + typecheck.

**Step 9: Auth package (Go).** Section 6: `auth` package, default flows, `Verifier`, `ChallengeStore`, `LogVerifier`, builder, `panel.Auth(...)`. Delete `Panel.LoginPath`/`Registration`/`PasswordReset` and any remaining use of `auth_pages.go`. Tests (use `testkit`): defaults work with zero config; phone required + OTP; phone required without OTP; phone optional; wrong/expired/over-attempted OTP; `Replace`/`Disable` of unknown ID fails at startup; forgot-password gives identical responses for known/unknown accounts; rate limiting; reset token single-use; `intended_test.go` still passes. Gate.

**Step 10: Auth pages (React).** Section 7 in `auth/frontend/pages/`. Typecheck plus a render test per page if the repo has a test runner (otherwise typecheck only, logged). `make web` regenerates `panel/dist`. Smoke test through `testkit`: each flow's component name resolves to a page. Gate.

**Step 11: Plugin contract + module skeletons.** Section 8. Gate + architecture test.

**Step 12: Versioning and releases.** `feluqa.json` (A1-A3), `releases/v0.3.0/` (`release.json`, `notes.md` describing this restructuring as **breaking**: every Go import path, package `admin` -> `panel`, single module, the npm package, the Vite-based build, removed `Client`/`ClientPlugins`/`ExposeViews`/`frontend:build`, the new auth package and `.Auth()` option), `build-manifest.sh` (`chmod +x`), `Makefile`, `docs/releasing.md`. `make sync`, then `./build-manifest.sh`. Gate: script exits 0, every package listed, none missing metadata. The first npm publication of `@feluqa/frontend@0.3.0` has already been completed and verified; do not publish a second time in this step.

**Step 13: Docs and rules.** `AGENTS.md`, `RULES.md` (section 10), `docs/architecture.md` (tree, layers, rationale from section 1), replace `README.md` (section 11), fold `docs/README.en.md` and `docs/views.md` into `docs/` pages, point `agents/skills/feluqa-panel/SKILL.md` to `RULES.md`. Add `docs/custom-auth.md` and `docs/frontend-build.md` (include the feature/optional-dependency table and the three Go frontend modes).

**Step 14: Final verification.** Full build/vet/test; `npm --prefix frontend run typecheck`; `make check`; architecture test green; admin-grep empty (same exclusions as Step 5 **except `panel/dist`, which must now be clean too**); `go list ./...` matches the target layout; verify the worktree contains only intentional restructuring changes and preserved user changes. No commits in this run.

---

## 13. SELF-REVIEW LOOP (run after Step 14, up to 3 iterations)

Check each item; fix what fails in the shared worktree; stop when all pass or after 3 iterations (then list leftovers under `## Blockers`):

1. No `admin` anywhere outside the exclusion list (including `panel/dist`).
2. No file named or package named `utils|helpers|misc|common` except `modules/common`; no file over ~400 lines without a logged reason.
3. No leftover of: `panels/`, `frontend/_old/`, `importmap`, `shared-`, `ExposeViews`, `ClientPlugins`, `HostClient`, `DefaultClient`, `auth_pages`, `@feluqa/inertia-admin`, `@tbtop/inertia-admin` as a dependency (mentions in `THIRD_PARTY_NOTICES.md`, comments and the log are fine).
4. Every Go package has `doc.go` + `package.json`; `./build-manifest.sh` lists them all.
5. Every public name in Discovery fact 8 is either kept (possibly in its new package) or mapped in `## Decisions`.
6. Every security requirement in section 6 has a test that fails if the behavior is removed.
7. The parity map has no unexplained `missing`; the renderer coverage test is green.
8. Feature dependencies: `frontend/package.json` has no feature-only dependency in `dependencies` that is not used by the core; optional peers are marked optional; no duplicate implementation of the renderer or UI primitives exists.
9. `RULES.md` and `AGENTS.md` match section 10 and rule 17 notices exist where tbtop code was adapted.
10. Re-read this document's Steps and confirm each "Verify"/deliverable exists on disk.

---

## 14. FINAL REPORT (the only long output you produce)

Reply with exactly:
1. Result of Step 14 (pass/fail per check) and the self-review loop outcome.
2. `tree -L 2` of the repo (excluding node_modules and vendor).
3. The `## Decisions` list from `RESTRUCTURE_LOG.md`.
4. Blockers and TODOs, if any, plus the `## tbtop parity map` summary (counts of ported / rebuilt / missing).
5. The generated `dist/feluqa.manifest.json` header (first 40 lines).

# NOW EXECUTE: START AT STEP 0.

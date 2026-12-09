# FELUQA RESTRUCTURE: EXECUTE NOW

How to use this file:

1. **Part A**: fill in the "Your answer" column (leave blank = the default is used).
2. **Part B (optional, Session 1)**: paste the DISCOVERY prompt to Luna. It writes facts to `DISCOVERY.md`, changes nothing.
3. **Part C (Session 2)**: paste everything from `# EXECUTE NOW` downward to Luna. It never asks questions.

---

# PART A: OPEN ITEMS (human fills these in)

| # | Item | Default if blank | Your answer |
|---|------|------------------|-------------|
| A1 | Laravel for Go module path | auto-detect from `go.mod` (the `require` whose path contains `laravel`) | `go.laravel.com` |
| A2 | Laravel for Go series (`MAJOR.MINOR`) | auto-detect from `go.mod` (currently `v0.2`) | `v0.2` |
| A3 | Feluqa version after this work | `0.3.0` | `0.3.0` |
| A4 | npm package name (must be one you can publish) | `@numerimondes/feluqa` | `@numerimondes/feluqa` |
| A5 | Default panel URL prefix | `/panel` | `/panel` |
| A6 | Locales shipped for new auth pages | `en`, `uk` (the existing ones) | `en`, `uk` |
| A7 | Default login identifier | `email` (phone/username switchable by config) | `email` |
| A8 | OTP vendors bundled | none. Only the `Verifier` interface + a dev `LogVerifier` that prints codes | none; `Verifier` + dev `LogVerifier` only |
| A9 | Frontend directory name | `frontend/` (kept, it already exists) | `frontend/` |
| A10 | CRM/ERP in this work | empty skeletons only | empty skeletons only |
| A11 | Relationship to `tbtop`'s `@tbtop/inertia-admin` | use as a reference for a feature-by-feature port audit; Feluqa owns one canonical frontend implementation under `frontend/src/`; do not add the npm package or its generated chunks as runtime dependencies. Preserve upstream license/attribution for any code reused. | use as reference only; port/rebuild and audit parity; no npm/importmap runtime dependency |
| A12 | Dependency boundaries | dependencies may stay specific to the package/feature that uses them; avoid duplicated implementations and unused/transitive frontend baggage; integrations should work through one documented setup | keep dependencies local to their actual Go package or opt-in frontend feature; deduplicate shared runtime dependencies; no repeated code; one seamless setup/build/runtime path |

### Inertia and `tbtop` clarification

`@tbtop/inertia-admin` is a published npm package whose source lives in `tbtop/packages/client`. It is a React renderer/integration for Inertia.js; it is not Inertia.js itself. Feluqa's Go server uses the separate `go.laravel.com/inertia` package to speak the Inertia protocol.

The current Feluqa checkout is split across three different things: `panels/ui/` contains checked-in React UI primitives and styles; `panels/admin/client/bundle/` contains generated runtime assets plus an importmap entry named `@feluqa/inertia-admin`; the manifest points to `../src/...` TSX files that are not present in this checkout. That internal `@feluqa/inertia-admin` entry is not the published `@tbtop/inertia-admin` package, and the bundle alone is not enough evidence to claim a complete source-level port or feature parity.

The refactor must remove this ambiguity: keep one canonical, checked-in Feluqa frontend in `frontend/src/` (UI, Inertia bootstrap/renderer, fields, and pages), build the embedded `panel/dist/` from it, and remove the importmap/`shared-*` runtime indirection. Before reusing or recreating code, compare Feluqa's current behavior with `tbtop/packages/client`, record the feature mapping and any source/license provenance in `RESTRUCTURE_LOG.md`, and preserve applicable upstream notices. `tbtop` is a reference for parity, not a runtime dependency or a second source tree.

Unification means one canonical source tree, dependency graph, build, and integration path; it does not mean every feature must import every dependency. Keep a dependency at the smallest package or opt-in feature that needs it, share/dedupe runtime dependencies such as React, and do not maintain parallel implementations of the same renderer or UI behavior. The host app should get one documented, seamless setup and runtime.

Out of scope (do NOT do): CI/CD pipelines, publishing to npm, deploying the website, writing CRM/ERP business logic.

---

# PART B: SESSION 1, DISCOVERY PROMPT (optional, read-only)

```
You are Luna. READ-ONLY task. Change nothing in the repo. Ask no questions.
Write your findings to ./DISCOVERY.md (the only file you may create), then stop.

Answer each item with file paths and 2-5 lines of evidence:
1. go.mod: module path, Go version, the Laravel for Go module path and exact version, every other direct dependency.
2. Run the build, vet, and test commands separately in BOTH Go modules: from the repository root, run `go build ./...`, `go vet ./...`, and `go test ./...`; then repeat all three from `./panels`. Report each command's pass/fail and concise error summary by module. Do not let one failed command prevent checking the other module.
3. Auth UI: where do login / forgot-password / reset / register pages come from? Run
   grep -rniE "forgot|login|password|otp" --include=*.go --include=*.tsx --include=*.ts --include=*.html . -l | grep -v node_modules
   Is there TSX source in the repo, or only the compiled bundle? How does panels/admin/auth_pages.go register them?
4. What auth primitives does Laravel for Go expose (user model, guard, session, password hasher, mailer, rate limiter)? List the exact types/functions.
5. For each of these files say what it actually does in one line: s.go, package.go, hostrules_db.go, intended_test.go, kitchensink_test.go, panels/ui/config.go, internal/agent/agent.go, frontend_build.go.
6. frontend/build.mjs and frontend/vite.library.mjs: how do they work? In particular, how are the "shared-*" chunks and importmap.json produced and consumed at runtime? How would an app add its own pages today?
7. Count occurrences of "admin" (case-insensitive) outside node_modules and icons/, grouped by kind (Go identifier, path, string, comment, JSON key, TSX).
8. List any public Go API that apps already use (constructors, options) so the new design can keep their names.
9. Compare `../tbtop/packages/client` (`@tbtop/inertia-admin`) with Feluqa's `panels/ui/` and `panels/admin/client/`: identify the package's source entry points and feature areas, which Feluqa frontend sources are checked in versus only represented in generated assets, whether the `@feluqa/inertia-admin` importmap entry proves a direct dependency or source-level port, and a concise feature/parity map. Report paths and license/attribution evidence; do not copy or modify source.
10. Map every frontend dependency to the Go package or frontend feature that uses it. Flag duplicate implementations/dependencies, unnecessary dependencies spread across unrelated features, or setup/runtime steps that fragment host integration. Recommend the smallest package/feature boundaries that preserve one seamless build and runtime without pulling unused dependencies into applications.
```

---

# EXECUTE NOW

> You are **Luna**, executing a full restructuring of the Feluqa repository. Read this entire document once, then execute Steps 0 to 14 in order. Start now.

## 0. OPERATING RULES (binding)

1. **Never ask the human a question.** If something is ambiguous: use the Part A default, otherwise pick the option that best matches the rules in this document, write one line in `RESTRUCTURE_LOG.md` under `## Decisions`, and continue.
2. **No backward compatibility.** No shims, aliases, deprecated wrappers, re-exports, or old paths left behind. Delete, don't deprecate.
3. **One step = one commit** (`restructure(stepN): <summary>`). Moves (`git mv`) and content edits never share a commit.
4. **Gate** after every step: `go build ./... && go vet ./... && go test ./...`. Do not commit on red.
5. **If a gate fails**: fix it (up to 3 attempts). If still red, write the blocker in `RESTRUCTURE_LOG.md` under `## Blockers`, commit nothing broken, and stop with a short report.
6. **Never edit compiled files** in `panel/dist/`. Regenerate them.
7. **Never copy code** to break an import cycle (see Cycle procedure, section 4).
8. **API spellings in this document are illustrative; shapes are binding.** If the repo already has a public constructor or option name, keep it and log the mapping.
9. **Dirty working tree**: the repo has uncommitted changes. On the new branch, commit them first as `chore: snapshot before restructure`. Never discard anything.
10. **Output style**: no long console dumps in your replies. Write details to `RESTRUCTURE_LOG.md`. Final report format is in section 12.

---

## 1. DECISIONS AND WHY

| # | Decision | Why |
|---|----------|-----|
| 1 | One Go module at the repo root. Delete `panels/go.mod` and `panels/go.sum`. | One module = one version, one tag, one `go.sum`. Two modules cause version skew and `replace` hacks, and the manifest could not say what "Feluqa vX" means. Packages are the unit of modularity, not modules. |
| 2 | One Go package per concept, named after the concept (Filament model: `forms`, `tables`, `actions`, `schemas`, `notifications`, `widgets`, `support`, then the assembling `panel`). | Today a feature can hide in any of ~200 files in one namespace. Afterwards "where is X?" has one answer. That is what keeps an LLM agent reliable. Each package may keep dependencies used only by that concept; do not copy implementations or pull feature-only dependencies into unrelated packages. |
| 3 | The word "admin" disappears from code, paths, routes and components. The assembly package is `panel`. | Feluqa will host back-offices, customer portals, CRM and ERP. "Admin" is one use case, not the product. |
| 4 | Strict layers, enforced by a failing test. | Rules that are not enforced erode. The test makes it impossible for Luna (or a human) to add an upward import silently. |
| 5 | Auth is a package (`auth`) made of Flows, Steps and Verifiers in a registry. Pages are schema-driven React components. | Apps differ (phone yes/no, OTP yes/no, registration yes/no). Defaults work with zero config; each variation is one line of config instead of a fork. |
| 6 | **One canonical frontend source and integration, built by the app's own Vite in one pass.** | One build, one React instance, one dev server, one command (`npm run build`) in the app. No importmap sharing hacks, no separate library build to keep in sync. Feature-only dependencies remain feature-scoped so apps do not receive unused frontend baggage. See section 5. |
| 7 | Built bundle for zero-Node apps lives in `panel/dist/` (committed, generated). | `go get` downloads git sources, not build output, so `go:embed` assets must be in the tag. Apps with no custom pages need no Node at all. |
| 8 | CRM and ERP are plugins under `modules/`. Core never imports them. | Core must not know what a "deal" or an "invoice" is. Modules depend on core, never the reverse. |
| 9 | `feluqa.json` is the single hand-edited version source. `feluqa.manifest.json` is generated. | Humans edit one small file. Everything else is derived, so nothing drifts. |
| 10 | Feluqa and Laravel for Go are versioned independently, linked by a declared compatibility series. The real Laravel for Go version is read from `go.mod`. | `go.mod` already is the truth. We duplicate nothing: the manifest reports what Go resolved, and a guard fails the build if it disagrees with the declared series. |
| 11 | `releases/` folder: hand-written notes for every `x.y.0`, auto entries for patches. | The website timeline needs images and highlights that only a human writes well. Patches stay cheap. |

---

## 2. TARGET TREE

```
feluqa/
├── AGENTS.md                  # agent entry point -> RULES.md
├── RULES.md                   # binding rules (section 10)
├── README.md                  # section 11
├── LICENSE
├── Makefile                   # web, package, manifest, test, check, sync
├── feluqa.json                # INPUT: version + Laravel for Go series
├── build-manifest.sh          # generates dist/feluqa.manifest*.json
├── go.mod / go.sum            # ONE module: go.feluqa.numerimondes.com
├── feluqa.go                  # ONLY feluqa.Run(...). Nothing else at root.
├── feluqa.package.json        # metadata of the root package
│
├── support/                   # L0 leaves, no Feluqa imports
│   └── enum/ mime/ names/ svg/ text/ netguard/
├── config/                    # L0 typed config tree
├── i18n/                      # L0 locale context, catalogs
├── icons/                     # L0 icon sets (custom, heroicons, lucide, simple-icons)
├── permissions/               # L0
│
├── schemas/                   # L1 layout, blocks, conditions, rules, tree walking
├── data/                      # L1 Driver interface, SQL driver, modify, like, replace
│
├── forms/                     # L2 fields, validation, options, decoding
├── tables/                    # L2 columns, table model, query, export
├── actions/                   # L2 Action, prebuilt, typed
├── notifications/             # L2 (+ http, sql stores)
├── widgets/                   # L2
├── media/                     # L2 ingest, store, images, regenerate, import, upload config
├── auth/                      # L2 Flows, Steps, Verifiers, defaults
│
├── mcp/                       # L3 MCP surface
├── panel/                     # L4 assembly: Panel, Plugin, routing, HTTP, Inertia glue
│   ├── dist/                  #    GENERATED bundle (committed, linguist-generated)
│   ├── views/app.html
│   └── lang/
├── testkit/                   # L4 test helpers (was admintest)
│
├── modules/                   # L5 optional plugins
│   ├── common/                #    Money, Address, Party, Tax primitives
│   ├── crm/
│   └── erp/
│
├── site/                      # was simplesite/ + view/
│   └── templates/{components,layouts}/
├── agents/skills/feluqa-panel/   # was panels/skills/feluqa-admin
│
├── frontend/                  # ALL frontend source = ONE npm package (section 5)
│   ├── package.json           # name from A4, version = feluqa.json version
│   ├── src/
│   │   ├── ui/                # primitives, composites, layouts, hooks, lib, styles
│   │   ├── runtime/           # createFeluqaApp, page resolver, Inertia bootstrap
│   │   ├── pages/             # auth/, resources/, errors/ (namespace feluqa/<pkg>/<Page>)
│   │   └── modules/           # crm/, erp/ (opt-in, empty skeletons now)
│   ├── vite/                  # the Vite plugin (compiled to frontend/dist/vite)
│   └── tsconfig*.json
│
├── docs/
├── releases/v0.3.0/{release.json, notes.md, assets/}
└── internal/e2e/              # cross-package tests (architecture_test.go, kitchensink)
```

Every Go package directory contains: `doc.go` (mandatory package comment), `feluqa.package.json`, `lang/` if it has strings, tests next to the code.

---

## 3. MOVE MAP

Verify each move against real imports (`go list -deps`) before executing. Source paths are relative to `panels/admin/` unless noted.

| From | To |
|---|---|
| whole `panels/admin` | first to `panel/` (step 3), then split (step 6) |
| `panels/enum` | `support/enum` |
| `names.go`, `mime.go`, `svg_sanitize.go`, `text.go`, `kindformat.go`, `consts.go`, `internal/netguard` | `support/{names,mime,svg,text,netguard}` |
| `layout.go`, `blocks.go`, `cond.go`, `rules.go`, `rulecheck.go`, `rulewalk.go`, `rule_messages.go`, `walk.go`, `meta.go`, `model_meta.go` | `schemas/` |
| `driver.go`, `driver_sql.go`, `modify*.go`, `like.go`, `replace.go`, `hostrules_db.go` | `data/` |
| `field.go`, `fields_*.go`, `form.go`, `form_typed.go`, `decode.go`, `options*.go`, `validation*.go` | `forms/` |
| `column.go`, `table.go`, `table_model.go`, `server_export.go` | `tables/` |
| `action.go`, `actions_*.go` | `actions/` |
| `notifications*.go` | `notifications/` |
| `widgets.go` | `widgets/` |
| `media*.go`, `uploads_config.go` | `media/` |
| `mcp_*.go`, `mcp/*` | `mcp/` |
| `auth_pages.go` | `auth/` (rewritten, step 9) |
| `server*.go`, `client*.go`, `shell_request.go`, `views_config.go`, `wire.go`, `extend.go`, `ctx.go`, `panel.go`, `package.go`, `s.go`, `options.go` | stay in `panel/` |
| `admintest/*` | `testkit/` |
| `internal/agent` | `panel/internal/agent` |
| `skills_install*.go`, `panels/skills/*` | `agents/skills/` |
| `lang/{en,uk}.json` | split by owning package into `<pkg>/lang/` |
| `panels/ui/*` (TSX, CSS, hooks, lib) | `frontend/src/ui/` |
| `frontend/*` (old build scripts) | replaced by the unified build (step 8) |
| `client/bundle`, `client/views` | `panel/dist`, `panel/views` |
| `panels/ui/config.go` | decide by what it does: if it embeds frontend files for Go, it goes where those files are consumed (`panel/`); log the decision |
| root `config.go`, `i18n.go`, `icons.go`, `view.go`, `frontend_build.go` | **delete** (keep useful content only by moving it into the target package) |
| `simplesite/`, `view/` | `site/` |

Unknown files (`s.go`, `package.go`, `hostrules_db.go`, `intended_test.go`, `kitchensink_test.go`): read them, place by what they do, not by name. Log each decision.

---

## 4. LAYERS (enforced by test)

```
L0  support config i18n icons permissions   imports: stdlib + third party only
L1  schemas data                            imports: L0
L2  forms tables actions notifications
    widgets media auth                      imports: L0, L1, plus ONLY these L2 edges:
                                            tables->forms, actions->forms, media->forms, auth->forms
L3  mcp                                     imports: L0-L2
L4  panel testkit                           imports: L0-L3
L5  modules/*                               imports: L0-L4; no module imports another except via a declared dependency
```

`auth` must NOT import `panel`. `core` never imports `modules/*`.

Write `internal/e2e/architecture_test.go`. It runs `go list -json ./...`, maps each package to its layer (read from `feluqa.package.json`), and fails on:

- any upward or forbidden import;
- any package missing `doc.go` or `feluqa.package.json`;
- any path or Go identifier containing `admin` (case-insensitive);
- any new catch-all directory named `utils`, `helpers`, `misc`, `common` (except `modules/common`).

**Cycle procedure** (extraction breaks the build): never copy code. Either (a) move the shared type down to the lower package, or (b) define a small interface in the lower package and implement it in the upper one. Log the choice.

---

## 5. FRONTEND: ONE PACKAGE, ONE BUILD

**Goal**: one unified developer experience. An app runs `npm run build` (or `npm run dev`) at ITS root. That single Vite run compiles the app's pages AND Feluqa's UI/pages together. No separate Feluqa build, no importmap tricks, one React instance.

**How**: `frontend/` is ONE npm package (name from A4) that ships **TypeScript/TSX source** plus a compiled Vite plugin. The app's Vite compiles everything in one module graph.

One published package does not require every app to install or load every feature dependency. Keep feature-only dependencies optional and scoped to the feature/subpath that needs them; the shared React/Inertia runtime must resolve to one instance. If an app enables a feature without its optional dependency, fail with a clear setup message. Do not duplicate a dependency or implementation merely to preserve package boundaries.

**Canonical source map** (this resolves the current UI/client split):

| Current location | New canonical location | Treatment |
|---|---|---|
| `panels/ui/{primitives,composites,layouts,hooks,lib,styles}/` | `frontend/src/ui/` | Move checked-in React UI source here; keep the import surface under Feluqa's package. |
| `panels/admin/client/bundle/` | generated `panel/dist/` | Treat as build output only. Do not move or edit minified assets by hand; regenerate from canonical source. |
| TSX sources named by `panels/admin/client/bundle/.vite/manifest.json` (`../src/...`) | `frontend/src/runtime/`, `frontend/src/fields/`, `frontend/src/pages/` as appropriate | Source is absent from this checkout. Audit `tbtop/packages/client` and the bundle behavior, then explicitly port/rebuild the missing renderer, fields, and pages with provenance recorded; do not pretend a bundle is editable source. |
| `panels/admin/client/bundle/importmap.json` and `shared-*` chunks | none | Remove after the unified build replaces it; React, Inertia adapter, and Feluqa runtime resolve through the single Vite graph. |

Keep the Inertia protocol integration distinct from the renderer package: the Go server continues to produce Inertia page data, while the canonical React frontend consumes it. The package name `@tbtop/inertia-admin` is not used by the new build.

`frontend/package.json` (shape):

```json
{
  "name": "@numerimondes/feluqa",
  "version": "0.3.0",
  "type": "module",
  "files": ["src", "dist"],
  "exports": {
    ".": "./src/runtime/index.ts",
    "./ui": "./src/ui/index.ts",
    "./ui/*": "./src/ui/*",
    "./pages/*": "./src/pages/*",
    "./modules/*": "./src/modules/*",
    "./styles.css": "./src/ui/styles/index.css",
    "./vite": { "types": "./dist/vite/index.d.ts", "default": "./dist/vite/index.js" }
  },
  "peerDependencies": {
    "react": "*", "react-dom": "*", "@inertiajs/react": "*", "vite": "*", "tailwindcss": "*"
  },
  "scripts": {
    "build": "vite build --config vite/standalone.config.ts",
    "build:plugin": "tsc -p vite/tsconfig.json",
    "typecheck": "tsc --noEmit"
  }
}
```

Use the real dependency versions already used by the current ui/ and build scripts. Peer ranges must be real ranges, not `*`.

**The Vite plugin** (`@numerimondes/feluqa/vite`), what the app writes:

```ts
// app/vite.config.ts
import { defineConfig } from "vite";
import feluqa from "@numerimondes/feluqa/vite";

export default defineConfig({
  plugins: [
    feluqa({
      pages: "resources/js/pages",   // app pages; same name overrides a Feluqa page
      modules: ["crm"],              // opt-in module frontends; omit if unused
      outDir: "public/build",
    }),
  ],
});
```

```json
// app/package.json scripts
{ "dev": "vite", "build": "vite build" }
```

The plugin does all of this, so the app does not:

1. Registers React, Tailwind, and the aliases for `@numerimondes/feluqa/*`; dedupes `react`, `react-dom`, `@inertiajs/react`.
2. Exposes the virtual module `virtual:feluqa/pages` built with `import.meta.glob` over (a) Feluqa pages, (b) enabled module pages, (c) the app's `pages` dir. **Resolution order: app first, then module, then Feluqa.** Component names are `feluqa/<package>/<Page>`.
3. Generates the entry (`createFeluqaApp({ resolve })`), so apps write no bootstrap code.
4. Emits Vite's `manifest.json` in `outDir` for the Go side.
5. **Version lock**: at startup it runs `go list -m -f '{{.Version}}' go.feluqa.numerimondes.com` in the app root and compares to its own package version. Mismatch = build error with a clear message (`Go module vX but npm package vY: update both`). Opt-out only via `feluqa({ strictVersion: false })`.

**Go side (3 frontend sources, same contract)**:

| Mode | When | What the panel serves |
|---|---|---|
| Embedded default | app has no custom pages | `panel/dist` (built from this repo, zero Node for the app) |
| App build | app ran `vite build` | the app's `outDir` embedded by the app with `//go:embed all:public/build`, read through its `manifest.json` |
| Dev | `FELUQA_DEV=1` or Vite dev server detected | script tags pointing at the Vite dev server (HMR) |

Expose it as a panel option (spelling illustrative): `panel.New("app").Frontend(panel.EmbeddedBuild(buildFS))`. Default is the embedded `panel/dist`.

**This repo's own build** uses the same plugin (no second pipeline): `make web` runs Vite with the plugin in standalone mode (no app pages) and writes `panel/dist/`. The old `build.mjs`, `vite.library.mjs`, `typescript.json`, `typescript.declarations.json` and the importmap/`shared-*` mechanism are deleted once the new build passes the smoke test.

**Dev inside this repo**: `frontend/` is an npm workspace root, a sample app in `internal/e2e/app/` consumes it via `"@numerimondes/feluqa": "workspace:*"` (or `file:../../frontend`), and `go.work` is NOT used. It exists only to prove the unified build works.

**Renames**: the importmap entry `@feluqa/inertia-admin` and its `shared-feluqa-inertia-admin` chunk disappear with the importmap; this is Feluqa's current generated runtime label, not `@tbtop/inertia-admin`. `AdminErrorPage` becomes `ErrorPage` (`src/pages/errors/ErrorPage.tsx`).

`.gitattributes`: `panel/dist/** linguist-generated=true -diff`.
CI check (document it in `Makefile`, don't write CI): `make web && git diff --exit-code panel/dist`.

---

## 6. AUTH (default AND extensible)

Goal: `login`, `register`, `forgot-password`, `reset-password`, `verify-email` work out of the box with zero config. An app can add, replace, disable, or reconfigure any of them. Phone collection can be none, optional or required, with or without OTP.

**The auth page sources are NOT in the repo (assume only compiled output exists). BUILD THEM (step 10). If step 0 finds real sources, reuse them instead.**

```go
package auth   // imports: stdlib, support, i18n, data, forms. NEVER panel.

// Flow = one page + its submit handler.
type Flow interface {
    ID() string                         // "login", "register", ...
    Path() string                       // default "/login" (under the panel prefix)
    Component() string                  // "feluqa/auth/Login"
    Schema(r *Request) forms.Schema     // fields shown (serialized to the page)
    Submit(r *Request, d forms.Data) (Outcome, error)
}

// Step = one stage of a multi-stage flow (register, login with MFA).
type Step interface {
    ID() string
    Needed(r *Request) bool             // skipped when false
    Run(r *Request, s *State) (Outcome, error)
}

// Verifier = pluggable proof of ownership (SMS, WhatsApp, email, TOTP).
type Verifier interface {
    Start(ctx context.Context, target string) (challengeID string, err error)
    Check(ctx context.Context, challengeID, code string) error
}

// ChallengeStore persists pending verifications with TTL. Default: SQL through data/.
type ChallengeStore interface { /* Save, Load, Delete */ }
```

Builder (what apps write):

```go
panel.New("app").Auth(
    auth.New().                                   // defaults: login, register, forgot, reset, verify-email
        Register(
            auth.RegisterDefault().
                With(auth.Phone().Required().Verify(auth.OTP(mySMS))),
        ).
        Replace("login", myLoginFlow).
        Disable("verify-email"),
)
// No verification:  auth.Phone().Optional()   or   auth.Phone().Required()
// Login by phone:   auth.New().LoginWith(auth.Email, auth.Phone)
```

Rules:
- `auth.New()` starts from `Defaults()`. The only mutation verbs: `Add`, `Replace`, `Disable`, `With(step)`.
- Unknown ID in `Replace` or `Disable` = **startup error**, never a silent no-op.
- Register is a pipeline `Form -> [PhoneVerify] -> [EmailVerify] -> CreateUser -> Login`; bracketed steps exist only if configured.
- Use whatever user model, hasher, session, mailer and rate limiter Laravel for Go already exposes. If something is missing, define a minimal interface in `auth/` (`UserStore`, `Hasher`, `Mailer`), provide a default implementation over `data/`, and log it.
- Ship `auth.LogVerifier` (dev only, prints codes). No vendor SMS integrations (see A8).

Security requirements (all mandatory, all tested):
- Forgot-password returns the same response whether or not the account exists (no user enumeration).
- OTP codes stored hashed, TTL 5 min, max 5 attempts per challenge, constant-time compare, resend cooldown 30 s.
- Rate-limit login, forgot-password, OTP start and OTP check per IP and per target.
- Reset tokens single-use, hashed at rest, TTL 60 min.
- Login and register errors never reveal which field was wrong beyond validation messages.

Translations: `auth/lang/{en,uk}.json` (A6). All user-facing strings go through `i18n`.

**Why this design**: it is the Filament plugin model translated to Go. A decision like "phone required with OTP" is one line of config, not a fork, and the page needs no change because it renders from the serialized schema.

---

## 7. AUTH PAGES (React, built from scratch)

Location: `frontend/src/pages/auth/`. Built only from `src/ui` primitives (`form`, `input`, `input-otp`, `button`, `card`, `alert`, `label`) and composites (`password-input`).

Files:
- `AuthLayout.tsx`: centered card, logo slot, locale switcher, dark mode.
- `SchemaForm.tsx`: renders a serialized `forms.Schema` (text, email, password, tel, checkbox, select) with server errors.
- `FlowPage.tsx`: generic page = `AuthLayout` + `SchemaForm` + footer links.
- `Login.tsx`, `Register.tsx`, `ForgotPassword.tsx`, `ResetPassword.tsx`, `VerifyEmail.tsx`: thin wrappers around `FlowPage` (thin on purpose so apps override one page without touching the others).
- `VerifyPhone.tsx`: OTP entry with `input-otp`, resend button with cooldown, "wrong number" link.

Props contract (Go emits exactly this, nothing else):

```ts
type FlowProps = {
  flow: { id: string; title: string; description?: string; action: string; method: "post" };
  schema: SerializedSchema;                 // fields, labels, rules, placeholders
  links: { flow: string; href: string; label: string }[];   // e.g. "Forgot password?"
  status?: string;                          // flash message
  verify?: { channel: "sms" | "email" | "whatsapp"; target: string; resendIn: number };
  errors: Record<string, string>;
};
```

Because pages are schema-driven, adding a phone field in Go needs **zero** frontend change. Go never emits markup, only component name + props.

Accessibility: labels bound to inputs, `aria-live` for errors, focus first invalid field, autocomplete attributes (`username`, `current-password`, `new-password`, `one-time-code`).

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

`modules/crm` and `modules/erp` each expose `func Plugin() panel.Plugin`. Their frontend pages (later) live in `frontend/src/modules/{crm,erp}/` and are bundled only when the app lists them in `feluqa({ modules: [...] })`. Shared primitives (Money, Address, Party, Tax) go in `modules/common`. **Create empty skeletons only** (`doc.go`, `feluqa.package.json`, `Plugin()` stub, empty frontend folder with a README line). No business logic.

---

## 9. VERSIONING, MANIFEST, RELEASES

`feluqa.json` (the only hand-edited version file):

```json
{
  "version": "0.3.0",
  "laravelGo": { "module": "<path from go.mod, A1>", "series": "v0.2" }
}
```

Rules:
- Feluqa and Laravel for Go versions are independent. `laravelGo.series` is the `MAJOR.MINOR` this Feluqa release is built and tested against.
- The actual Laravel for Go version is read from `go.mod`. If it does not match the series, `build-manifest.sh` fails.
- The npm package version MUST equal the Feluqa version (`make sync` writes it, the script verifies it).
- Feluqa MAJOR = breaking public API; MINOR = new feature/package or new Laravel for Go series; PATCH = fixes only. Before 1.0, MINOR may break and no deprecation shims are kept.
- Every `x.y.0` needs `releases/vX.Y.0/` with hand-written notes. Patches use auto entries only.

Release folder:

```
releases/v0.3.0/
├── release.json   {"version","date","title","summary","highlights":[],"breaking":[],"images":["assets/hero.png"],"laravelGo":{"series":"v0.2"}}
├── notes.md
└── assets/
```

Outputs (both in `dist/`, deterministic: commit date only, no wall-clock time):
- `feluqa.manifest.json`: schema version; Feluqa version, commit, dirty flag; Laravel for Go version (from go.mod) + series; npm package name and version; Go toolchain; **packages** (id, name, description, icon, status, layer, import path, dir, internal deps); **external Go dependencies**; optional dependency graph; frontend deps and bundle hash; pointer to the timeline.
- `feluqa.manifest.timeline.json`: all releases, newest first, with notes, images (copied to `dist/timeline-assets/<version>/`), and a content digest per release. **Cumulative and append-only**: with `PREVIOUS_TIMELINE=<published file>` the script fails if a published release disappeared or changed.

Two files because the manifest is small and cache-friendly (package cards, dependency view) while the timeline grows with every release and carries images.

Per-package metadata, `feluqa.package.json` in every package directory (the website icon comes from `icon`, using the `icons/` sets):

```json
{ "id": "forms", "name": "Forms", "description": "Field types, validation and decoding.",
  "icon": "lucide:text-cursor-input", "status": "beta", "layer": 2, "since": "0.3.0" }
```

`status` is `stable | beta | experimental`. Give every package a sensible lucide icon.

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

# Guard 1: go.mod must satisfy the declared series (v0.2 matches v0.2.*, not v0.20.*).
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
done < <(find . -name feluqa.package.json -not -path '*/node_modules/*' -print0) \
  | jq -s '.' > "$TMP/meta.json"

go list -json ./... | jq -s --arg mod "$MODULE" --arg root "$ROOT" --slurpfile metafile "$TMP/meta.json" '
  ($metafile[0] | map({key: .dir, value: .}) | from_entries) as $byDir
  | map(select(.ImportPath | contains("/internal/") | not))
  | map(
      (if .Dir == $root then "." else (.Dir | ltrimstr($root + "/")) end) as $dir
      | ($byDir[$dir] // {}) as $m
      | {
          id: $m.id, name: $m.name, description: $m.description, icon: $m.icon,
          status: $m.status, layer: $m.layer, since: $m.since,
          importPath: .ImportPath, dir: $dir, goName: .Name, doc: (.Doc // ""),
          dependsOn: ([(.Imports // [])[] | select(startswith($mod))] | unique)
        }
    )
  | sort_by(.importPath)' > "$TMP/packages.json"

MISSING="$(jq -r '.[] | select(.id == null) | .importPath' "$TMP/packages.json")"
[[ -z "$MISSING" ]] || { echo "$MISSING" >&2; fail "packages above lack feluqa.package.json"; }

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

The website (`https://go.feluqa.numerimondes.com/`) consumes `feluqa.manifest.json` (package cards with `packages[].icon`, versions block, dependency view) and `feluqa.manifest.timeline.json` (timeline page, replacing "No updates yet"). Image URLs resolve relative to the timeline file.

`Makefile` targets: `web` (build `panel/dist`), `package` (build the Vite plugin), `manifest` (`./build-manifest.sh`), `test` (`go build/vet/test` + frontend typecheck), `sync` (`npm --prefix frontend pkg set version=$(jq -r .version feluqa.json)`), `check` (`sync`, `test`, `web`, `git diff --exit-code panel/dist`, `manifest`).

Release flow to document in `docs/releasing.md`: edit `feluqa.json` -> `make sync` -> write `releases/vX.Y.0/` -> `make check` -> tag `vX.Y.Z` -> `npm publish` from `frontend/` (manual, out of scope here).

---

## 10. `AGENTS.md` AND `RULES.md` (create these files verbatim)

`AGENTS.md`:

```markdown
# Agent entry point
Read `RULES.md` fully before any change. It is binding. Do not ask the human questions: apply the rules, log decisions in RESTRUCTURE_LOG.md (or the task's log), continue.
Before editing a package, read its `doc.go`. Architecture overview: `docs/architecture.md`.
Never edit `panel/dist/`. Never run destructive git commands. One task = one commit.
```

`RULES.md`:

```markdown
# Feluqa rules (binding)

1. Placement: code goes in the package that owns the concept (docs/architecture.md). Never create a catch-all package or file (utils, helpers, misc, stuff).
2. Layering: L0 support config i18n icons permissions; L1 schemas data; L2 forms tables actions notifications widgets media auth; L3 mcp; L4 panel testkit; L5 modules. A package imports only lower layers, plus the L2 edges tables->forms, actions->forms, media->forms, auth->forms. internal/e2e/architecture_test.go enforces this.
3. Naming: the word "admin" is forbidden in identifiers, paths, routes and component names. Use "panel".
4. File size: aim under 400 lines. One concept per file; the file name is the concept (field_text.go).
5. Every Go package has doc.go and feluqa.package.json. New package = both files in the same commit.
6. No backward compatibility: no shims, aliases, deprecated wrappers, old-path re-exports. Delete, don't deprecate.
7. Moves and edits never share a commit. Moves use git mv. Import rewrites are mechanical and verified.
8. Every commit passes: go build ./... && go vet ./... && go test ./...
9. Frontend: edit frontend/ only. panel/dist is generated (make web). Pages are resolved app first, then module, then Feluqa, under the namespace feluqa/<package>/<Page>. There is ONE npm package and ONE build; never add a second build pipeline or an importmap.
10. Auth customization goes through auth.Flow / auth.Step / auth.Verifier. Never hard-code an auth page or field in panel/.
11. core never imports modules/*. Modules never import each other without a declared dependency in their feluqa.package.json.
12. Versions: edit only feluqa.json, then run make sync. Never hand-edit dist/ or the manifest. Minor/major releases require releases/vX.Y.0/ with notes.
13. Tests live next to the code; cross-package tests live in internal/e2e.
14. Import cycle: move the shared type down a layer or define an interface in the lower package. Never duplicate code.
15. Ambiguity: apply the documented default, log the decision, continue. Do not stop to ask.
```

---

## 11. NEW `README.md` (create verbatim in step 13)

```markdown
# Feluqa

Feluqa is a Go framework for building back-offices, internal tools and custom business
applications, with CRM and ERP modules planned as plugins. It is built on Laravel for Go, uses
Inertia and React for the interface, and is organised as small packages that compose: declare your
data, forms, tables and actions in Go and Feluqa renders a complete application.

Feluqa and Laravel for Go are versioned independently. Each Feluqa release declares the Laravel
for Go series it supports (`feluqa.json`, `feluqa.manifest.json`); the exact version is resolved
from `go.mod`.

## Install

    go get go.feluqa.numerimondes.com@v0.3.0

Apps with custom pages also install the frontend package (same version as the Go module):

    npm install @numerimondes/feluqa@0.3.0

## Start an application

    package main

    import (
        "app/bootstrap"
        feluqa "go.feluqa.numerimondes.com"
    )

    func main() { feluqa.Run(bootstrap.Options()) }

## Frontend (one build)

    // vite.config.ts
    import { defineConfig } from "vite";
    import feluqa from "@numerimondes/feluqa/vite";
    export default defineConfig({ plugins: [feluqa({ pages: "resources/js/pages" })] });

`npm run build` in your app compiles your pages and Feluqa's in a single pass. Apps without
custom pages need no Node at all: Feluqa embeds a prebuilt bundle.

## Packages

| Package | Purpose |
|---|---|
| `panel` | Panels: routing, HTTP server, Inertia integration, plugins |
| `auth` | Login, registration, password reset, phone/email verification (OTP), fully replaceable |
| `forms` | Field types, validation, decoding |
| `tables` | Columns, queries, exports |
| `actions` | Row, bulk and page actions |
| `schemas` | Layout, conditions and rules shared by forms and tables |
| `data` | Persistence drivers and record modification |
| `notifications`, `widgets`, `media` | Notifications, dashboard widgets, uploads and images |
| `mcp` | Model Context Protocol surface |
| `config`, `i18n`, `icons`, `permissions`, `support` | Foundations |
| `modules/crm`, `modules/erp` | Optional business modules (plugins) |
| `testkit` | Test helpers |

Each package's `feluqa.package.json` feeds the generated `feluqa.manifest.json` that powers
https://go.feluqa.numerimondes.com/.

## Extending

Panels are assembled from plugins and configured per application. Auth flows can be added,
replaced or disabled, for example a verified phone number in one app and none in another.
See `docs/architecture.md`.

## Contributing / agents

Read `RULES.md` first. Release notes live in `releases/`.

## License

Eclipse Public License 2.0. See LICENSE. Bundled icon assets may carry their own upstream terms.
```

---

## 12. STEPS (execute in order; the gate must pass before each commit)

**Step 0: Baseline (no repo change except `RESTRUCTURE_LOG.md`).**
Create `RESTRUCTURE_LOG.md` with sections `## Decisions`, `## Blockers`, `## Notes`. If `DISCOVERY.md` exists, read it and skip the matching investigation. Otherwise run the baseline gate and record the result, run the auth grep from the Discovery prompt (item 3), and note where auth page source lives. Do not stop on the answer: pages get built in step 10 either way.

**Step 1: Safety.** `git switch -c restructure/v0.3`; commit any dirty tree as `chore: snapshot before restructure`; `git tag pre-restructure`.

**Step 2: Single module.** Fold `panels/go.mod` requirements into root `go.mod`, delete `panels/go.mod` and `panels/go.sum`, rewrite import paths, `go mod tidy`. Gate.

**Step 3: Rename the monolith and relocate trees.** `git mv panels/admin panel`; `package admin` -> `package panel` everywhere; rewrite imports. Then `git mv` per the move map: `panels/enum` -> `support/enum`, `panels/skills` -> `agents/skills`, `panels/ui` -> `frontend/src/ui` (old `frontend/` scripts temporarily to `frontend/_old/`), `panel/client/bundle` -> `panel/dist`, `panel/client/views` -> `panel/views`, `panel/admintest` -> `testkit`, `panel/mcp` -> `mcp`. Delete the empty `panels/`. Fix `go:embed` paths. Gate.

**Step 4: Delete root shims.** Remove root `config.go`, `i18n.go`, `icons.go`, `view.go`, `frontend_build.go`; move `simplesite/` and `view/` into `site/`. `feluqa.go` keeps only `Run`. Gate.

**Step 5: Remove "admin".** `grep -rniI admin .` excluding `node_modules`, `icons/`, `releases/`, `LICENSE`, `RULES.md`, `AGENTS.md`, `RESTRUCTURE_LOG.md`, `DISCOVERY.md`. Rename every hit (types, routes, strings, the skill folder `feluqa-admin` -> `feluqa-panel`, `AdminErrorPage` -> `ErrorPage`, role names to a neutral word). Default route prefix per A5. Regenerate the bundle only if the old build still runs; otherwise defer to step 8. Gate: grep empty, then build/vet/test.

**Step 6: Extract packages bottom-up, one package per commit**, in this order: `support`, `schemas`, `data`, `forms`, `tables`, `actions`, `notifications`, `widgets`, `media`, `mcp`. For each: `git mv` per the move map, fix package names and imports, apply the Cycle procedure, add `doc.go` and `feluqa.package.json`, split `lang/*.json` keys into `<pkg>/lang/`. Gate after each.

**Step 7: Architecture test.** Add `internal/e2e/architecture_test.go` (section 4). Fix every violation. Gate.

**Step 8: Unified frontend build.** Implement section 5: `frontend/package.json`, the Vite plugin in `frontend/vite/`, the runtime (`createFeluqaApp`, app-first page resolver), the `panel.Frontend(...)` option with the three modes, `make web` writing `panel/dist`, `.gitattributes`. Move `panels/ui/` source into `frontend/src/ui/`; reconstruct/port the missing renderer and field/page sources using the Part A11 audit against `tbtop/packages/client`, and record parity/provenance in `RESTRUCTURE_LOG.md`. Do not import `@tbtop/inertia-admin` or preserve the old `@feluqa/inertia-admin` importmap chunk. Build the sample app in `internal/e2e/app/` and write a smoke test that `vite build` succeeds there and that a same-named app page overrides a Feluqa page. Delete `frontend/_old/` and the importmap mechanism. Gate: `make web` succeeds, then build/vet/test.

**Step 9: Auth package (Go).** Implement section 6: `auth` package, default flows, `Verifier`, `ChallengeStore`, `LogVerifier`, the builder. Delete `auth_pages.go` entirely. Tests (use `testkit`): defaults work with zero config; phone required + OTP; phone required without OTP; phone optional; wrong/expired/over-attempted OTP; `Replace`/`Disable` of unknown ID fails at startup; forgot-password gives identical responses for known and unknown accounts; rate limiting. Gate.

**Step 10: Auth pages (React).** Implement section 7 in `frontend/src/pages/auth/`. Add `typecheck` and a render test per page if the repo has a test runner (otherwise typecheck only and log it). `make web` to regenerate `panel/dist`. Smoke test through `testkit`: each flow's component name resolves to a page. Gate.

**Step 11: Plugin contract + module skeletons.** Section 8. Gate + architecture test.

**Step 12: Versioning and releases.** Add `feluqa.json` (A1-A3), `releases/v0.3.0/` (`release.json`, `notes.md` describing this restructuring as **breaking**: every Go import path, the npm package, the Vite-based build, and the new auth package), `build-manifest.sh` (section 9, `chmod +x`), `Makefile`, `docs/releasing.md`. Run `make sync` then `./build-manifest.sh`. Gate: script exits 0, every package listed, none missing metadata.

**Step 13: Docs and rules.** Add `AGENTS.md`, `RULES.md` (section 10), `docs/architecture.md` (tree, layers, rationale from section 1), replace `README.md` (section 11), fold `docs/README.en.md` and `docs/views.md` into `docs/` pages, point `agents/skills/feluqa-panel/SKILL.md` to `RULES.md`. Add a "Custom auth" and a "Frontend build" page to `docs/`.

**Step 14: Final verification.** Full build/vet/test; `make check`; architecture test green; admin-grep empty (same exclusions as step 5); `go list ./...` matches the target layout.

## 13. FINAL REPORT (the only long output you produce)

Reply with exactly:
1. Result of Step 14 (pass/fail per check).
2. `tree -L 2` of the repo (excluding node_modules).
3. The `## Decisions` list from `RESTRUCTURE_LOG.md`.
4. Blockers and TODOs, if any.
5. The generated `dist/feluqa.manifest.json` header (first 40 lines).

# NOW EXECUTE: START AT STEP 0.

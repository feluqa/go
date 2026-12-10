// Package panel is the Go port of feluqa/panel: panel pages written in a Go DSL
// serialize to the StructureNode JSON that the shared React client renders.
//
// Install it as a Laravel for Go package in bootstrap/app.go, with one or more
// panels, and the MCP server from package mcp when agents should reach it:
//
//	panel := panel.New()
//	Packages: []laravel.Package{
//		panelpkg.New(panel),
//		mcp.New(panel, mcp.Config{Authenticate: tokenUser}),
//	},
//
// Each page is a named GET route ("panelpkg.posts.edit"): ctx.URL("posts.edit", id)
// builds its path, and route:list shows it. Panel.Middleware and Page.Middleware
// wrap a page together with its endpoints (forms, tables, actions, uploads).
//
// The DSL mirrors the PHP and Node packages: fields and columns are named by
// strings, rules are Laravel rule strings, and every builder is fluent. A
// misuse of the DSL (an unknown option value, a duplicate name) panics while
// the page is built, the way regexp.MustCompile does: it is a bug in the page,
// and testkit.CheckPages, which builds every page of a panel, catches it.
//
// # Panels and pages
//
// A [Panel] is one panel area under a URL prefix: its pages, its sign-in
// (User, auth flows, Logout, Gates), its locales and its shell (navigation,
// brand, appearance). The host owns authentication: the panel only reads the
// signed-in user through Panel.User.
//
// A [Page] is a path with a View. View runs on every request with a fresh
// [PageBuilder] and returns the page's tree of [Node] values. Closures (a submit
// handler, a table query, an action) are never serialized: the endpoint that
// runs one builds the page again and finds the closure by its name. So names
// must be stable and unique within a page, and a View must not depend on
// state other than the request.
//
// # Authoring pages
//
// [PageBuilder] is the authoring surface: s.Text, s.Select, s.Repeater … for fields,
// s.Section, s.Grid, s.Tabs … for layout, s.Form and s.FormFor for forms,
// s.TableFor for tables, s.Action, s.RowAction and s.BulkAction for actions,
// s.Stat and s.Chart for widgets. Every builder returns itself, so options
// chain: s.Text("title").Label("Title").Required().Rules("max:120").
//
// # Forms and validation
//
// Rules are Laravel rule strings, checked on the server ([Validate]); the
// client's checks are only feedback. s.FormFor[F] binds a form to an input
// struct: its fields are checked against F's JSON names when the page is
// built, and OnSubmit receives the validated input as F. A handler returns an
// actions.Outcome: an actions.Effects sequence or an actions.Redirect,
// or nil. Rules only the host can check, such as unique and exists, come from
// Panel.HostRules (with forms.DatabaseHostRules defaults for SQL databases).
//
// Show, hide, disable or require a field from other fields' values with
// HiddenIf, DisabledIf and RequiredIf with conditions from the schemas package. The client
// evaluates the condition; only RequiredIf also adds a server rule
// (required_if and its kin, for =, !=, in, not in, empty, not empty and
// truthy; any other condition panics), so a hidden field is not a safe field.
//
// # Tables
//
// s.TableFor[T] lists models of type T through the data.QueryDriver interface
// (data.SQLDriver by default): columns ([Col]), search, filters, tabs,
// sorting, summaries, row and bulk actions, export and reordering. Scope
// narrows every query of the table, so a user's rows stay theirs in counts,
// tabs, exports and actions too.
//
// # Package boundaries and extension points
//
// [PageBuilder] composes a page and registers its named operations. [Ctx]
// supplies request services such as URL lookup and validation rules. The
// forms, tables and actions packages own the reusable behavior, while panel
// binds it to the request and keeps the transport adapters private.
//
// # Extending the panel
//
// A custom field kind is a Go builder ([InitField], [FieldBase]) plus a
// frontend renderer registered in the app's Vite build. A package that brings
// a panel feature implements [Package]; [Host] installs its ExtendPanel hook
// before startup checks. A package may provide agent skills through
// agents/skills.SourceProvider. The set of client effects is closed: use a server redirect
// instead of adding an unregistered effect.
//
// A host changes a package's page without the package offering a slot for
// it: [Panel.Modify] finds the page by name at start (an unknown name stops
// the start), and [Page.EditView] edits its tree on every request, finding
// nodes by key ([Meta.Key] on sections and containers, the names of forms,
// tables, fields and actions) to insert, replace, remove or wrap around them,
// add table columns, filters and actions, change a table's query, and fill
// and save the host's own fields beside a form ([FormEdit]). A key the page
// lacks fails the request with the page's keys; testkit.CheckPages catches it.
//
// # Testing
//
// Package testkit drives a panel the way the React client does: it visits
// pages, fills and submits forms, runs actions and reads tables through the
// real endpoints. testkit.CheckPages builds every page of a panel, so a DSL
// misuse fails a test instead of a request.
//
// # Reading the docs
//
// Every exported name carries its doc comment; read them for the installed
// version with go doc, for example:
//
//	go doc go.feluqa.numerimondes.com/panel Panel
//	go doc -all go.feluqa.numerimondes.com/testkit
//
// The source of that version is in the module cache:
// go list -m -f '{{.Dir}}' go.feluqa.numerimondes.com.
//
// The app's skills:install command writes the agent skills of the panel and of
// every panel package that ships some into .agents/skills, matched to the
// installed versions. Rerun it after an upgrade; --check fails in CI when they
// are out of date. Folders the app wrote itself are never touched.
package panel

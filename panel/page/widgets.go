package page

import (
	"fmt"
	formsview "go.feluqa.numerimondes.com/panel/dsl/forms"
	"go.feluqa.numerimondes.com/panel/dsl/node"
	widgetview "go.feluqa.numerimondes.com/panel/dsl/widgets"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/request"
)

// RegionRender is a live region's content: (deps, s) → display nodes.
type RegionRender func(ctx *request.Ctx, deps map[string]string, s *PageBuilder) ([]wire.Node, error)

// LiveRegion is a server-rendered region inside a form, re-rendered when declared fields change.
type LiveRegion struct {
	node.Meta[*request.Ctx, *LiveRegion]
	node.Gate[*request.Ctx, *LiveRegion]
	name        string
	deps        []string
	renderFn    RegionRender
	initialDeps map[string]string
}

// LiveRegion is a region re-rendered on the server when its DependsOn fields change.
func (s *PageBuilder) LiveRegion(name string) *LiveRegion {
	r := &LiveRegion{name: name, deps: []string{}, initialDeps: map[string]string{}}
	r.Meta.Bind(r)
	r.Gate.Bind(r)

	return r
}

// DependsOn is the form fields whose changes reload the region.
func (r *LiveRegion) DependsOn(fields ...string) *LiveRegion {
	r.deps = fields

	return r
}

// Render is the content: display nodes only, a pure function of the deps.
func (r *LiveRegion) Render(fn RegionRender) *LiveRegion {
	r.renderFn = fn

	return r
}

// Name is the region's name.
func (r *LiveRegion) Name() string { return r.name }

// DependsOnFields is the DependsOn list.
func (r *LiveRegion) DependsOnFields() []string { return r.deps }

// SeedRecord initializes record-dependent values for the first render.
func (r *LiveRegion) SeedRecord(record map[string]any) {
	r.initialDeps = formsview.DependencyValues(r.deps, record)
}

// RenderWith renders the region for a dependency bag (declared keys only).
func (r *LiveRegion) RenderWith(ctx *request.Ctx, bag map[string]any) ([]any, error) {
	if r.renderFn == nil {
		return nil, fmt.Errorf("liveRegion %q needs a Render closure", r.name)
	}
	rendered, err := r.renderFn(ctx, formsview.DependencyValues(r.deps, bag), NewPageBuilder(ctx))
	if err != nil {
		return nil, err
	}
	nodes := wire.ToAnyList(rendered)
	for _, node := range nodes {
		if err := displayOnly(r.name, node); err != nil {
			return nil, err
		}
	}

	return wire.IncludedList(ctx, nodes), nil
}

func displayOnly(region string, node any) error {
	if f, ok := node.(formsview.Field); ok {
		return fmt.Errorf("liveRegion %q render returned field %q; regions may contain display nodes only", region, f.FieldName())
	}
	for _, child := range formsview.Children(node) {
		if err := displayOnly(region, child); err != nil {
			return err
		}
	}

	return nil
}

// Wire implements Node.
func (r *LiveRegion) Wire(ctx *request.Ctx) (any, error) {
	initial, err := r.RenderWith(ctx, formsview.StringBag(r.initialDeps))
	if err != nil {
		return nil, err
	}
	options := map[string]any{"dependsOn": r.deps, "initialDeps": r.initialDeps, "initial": initial}

	return wire.NewNamedNode("liveRegion", options, r.name, r.ResolvedMeta(ctx)).Wire(ctx)
}

// Stat starts a stat tile.
func (s *PageBuilder) Stat(label string) *widgetview.StatBuilder[formsview.Field] {
	return register(s, kindStat, s.stats, label, widgetview.NewStat[formsview.Field](label))
}

// Chart starts a chart of the requested kind.
func (s *PageBuilder) Chart(name, chartType string) *widgetview.ChartBuilder[formsview.Field] {
	return register(s, kindChart, s.charts, name, widgetview.NewChart[formsview.Field](name, chartType))
}

// ListItem starts a row for a list widget.
func (s *PageBuilder) ListItem(title string) *widgetview.ListItem {
	return widgetview.NewListItem(title)
}

// List starts a list widget.
func (s *PageBuilder) List(name string) *widgetview.ListBuilder { return widgetview.NewList(name) }

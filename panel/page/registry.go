package page

import (
	"fmt"
	actionview "go.feluqa.numerimondes.com/panel/dsl/actions"
	formsview "go.feluqa.numerimondes.com/panel/dsl/forms"
	tableview "go.feluqa.numerimondes.com/panel/dsl/tables"
	widgetview "go.feluqa.numerimondes.com/panel/dsl/widgets"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/request"
	supportnames "go.feluqa.numerimondes.com/support/names"

	"strings"
)

// Registry kinds: a name is unique per kind on one page.
const (
	kindForm   = "form"
	kindTable  = "table"
	kindChart  = "chart"
	kindStat   = "stat"
	kindAction = "action"
)

// PageBuilder is the authoring surface, one per request: data builders register by name so
// endpoints resolve their closures without serializing them.
type PageBuilder struct {
	ctx     *request.Ctx
	forms   map[string]*formsview.FormBuilder
	actions map[string]*actionview.ActionBuilder
	tables  map[string]*tableview.TableBuilder
	charts  map[string]*widgetview.ChartBuilder[formsview.Field]
	stats   map[string]*widgetview.StatBuilder[formsview.Field]
	order   []*formsview.FormBuilder
	// named is every registration under "kind:name", in order; duplicates are
	// checked once the page is built (checkNames).
	named map[string][]wire.Includer
}

// NewPageBuilder starts an empty authoring surface for one request; nil ctx means the defaults.
func NewPageBuilder(ctx *request.Ctx) *PageBuilder {
	if ctx == nil {
		ctx = request.NewCtx(nil)
	}

	return &PageBuilder{
		ctx:     ctx,
		forms:   map[string]*formsview.FormBuilder{},
		actions: map[string]*actionview.ActionBuilder{},
		tables:  map[string]*tableview.TableBuilder{},
		charts:  map[string]*widgetview.ChartBuilder[formsview.Field]{},
		stats:   map[string]*widgetview.StatBuilder[formsview.Field]{},
		named:   map[string][]wire.Includer{},
	}
}

// Ctx is the request context the surface was built for.
func (s *PageBuilder) Ctx() *request.Ctx { return s.ctx }

func (s *PageBuilder) trans(key string, replace ...string) string {
	return s.ctx.Trans(key, replace...)
}

func register[T wire.Includer](s *PageBuilder, kind string, registry map[string]T, name string, builder T) T {
	registry[name] = builder
	key := kind + ":" + name
	s.named[key] = append(s.named[key], builder)

	return builder
}

// checkNames rejects duplicate names among included server-side endpoints.
func (s *PageBuilder) CheckNames(ctx *request.Ctx) {
	keys := make([]string, 0, len(s.named))
	for key, entities := range s.named {
		if clashing(ctx, entities) {
			keys = append(keys, key, key)
		}
	}
	key, ok := supportnames.Duplicate(keys)
	if !ok {
		return
	}
	kind, name, _ := strings.Cut(key, ":")
	panic(fmt.Sprintf("panel: duplicate %s name %q on one page: endpoints resolve a %s by name, so one would run the other's handler; give each a distinct name", kind, name, kind))
}

func clashing(ctx *request.Ctx, entities []wire.Includer) bool {
	if len(entities) < 2 {
		return false
	}
	count := 0
	for _, entity := range entities {
		if !entity.Included(ctx) {
			continue
		}
		if action, ok := entity.(*actionview.ActionBuilder); ok && action.ClientOnly() {
			continue
		}
		count++
	}
	return count > 1
}

package panel

import (
	"fmt"
	"sort"
	"strings"
)

// checkNames panics when two included entities of one kind share a name on a
// page. Endpoints resolve forms, tables, charts, stats and actions by name alone
// (the client posts /actions/{name}, /tables/{name}), so a second registration
// would silently take over the first: two tables with DeleteAction would both
// delete through the last one's handler, with the other table's ids.
//
// Same-named actions that never reach the server (a URL link, a Submit) are
// allowed: the client handles them, so SaveCancel may appear in two forms.
func (s *S) checkNames(ctx *Ctx) {
	keys := make([]string, 0, len(s.named))
	for key := range s.named {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if clashing(ctx, s.named[key]) {
			kind, name, _ := strings.Cut(key, ":")
			panic(fmt.Sprintf("panel: duplicate %s name %q on one page: endpoints resolve a %s by name, "+
				"so one would run the other's handler; give each a distinct name", kind, name, kind))
		}
	}
}

// clashing reports two or more included registrations an endpoint would resolve.
func clashing(ctx *Ctx, entities []includer) bool {
	if len(entities) < 2 {
		return false
	}
	count := 0
	for _, entity := range entities {
		if !entity.included(ctx) {
			continue
		}
		if action, ok := entity.(*ActionBuilder); ok && action.clientOnly() {
			continue
		}
		count++
	}

	return count > 1
}

// clientOnly is an action the client runs without an endpoint: a link or a form submit.
func (a *ActionBuilder) clientOnly() bool {
	if a.handler != nil || a.queryFn != nil || a.spec == nil {
		return false
	}
	kind, _ := a.spec["type"].(string)

	return kind == "visit" || kind == "submit"
}

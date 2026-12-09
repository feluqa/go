package panel

import (
	"fmt"
	"strings"

	supportnames "go.feluqa.numerimondes.com/support/names"
)

// checkNames rejects duplicate names among included server-side endpoints.
func (s *S) checkNames(ctx *Ctx) {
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

func (a *ActionBuilder) clientOnly() bool {
	if a.handler != nil || a.queryFn != nil || a.spec == nil {
		return false
	}
	kind, _ := a.spec["type"].(string)
	return kind == "visit" || kind == "submit"
}

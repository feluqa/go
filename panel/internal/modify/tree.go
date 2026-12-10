package modify

// EditLists applies an edit to each child list of one node.
type EditLists func(func([]any) []any)

// Tree traverses mutable lists through adapters supplied by the node owner.
type Tree struct {
	Lists   func(any) EditLists
	Include func(any) bool
}

func (t Tree) includes(node any) bool {
	return t.Include == nil || t.Include(node)
}

// Match is one found node: its owner, which of the owner's lists, its index.
type Match struct {
	owner EditLists
	slot  int
	index int
	Node  any
}

// Apply runs fn on the node's list again and keeps the result.
func (m Match) Apply(fn func(list []any, i int) []any) {
	slot := 0
	m.owner(func(list []any) []any {
		slot++
		if slot != m.slot || m.index >= len(list) {
			return list
		}

		return fn(list, m.index)
	})
}

// FindAll is every included node under scope that pred accepts.
func (t Tree) FindAll(scope any, pred func(any) bool) []Match {
	out := []Match{}
	t.Walk(scope, func(owner EditLists, slot int, list []any) {
		for i, item := range list {
			if t.includes(item) && pred(item) {
				out = append(out, Match{owner: owner, slot: slot, index: i, Node: item})
			}
		}
	})

	return out
}

// Walk visits each editable child list depth first, skipping excluded nodes.
func (t Tree) Walk(node any, visit func(owner EditLists, slot int, list []any)) {
	owner := t.Lists(node)
	if owner == nil {
		return
	}
	slot := 0
	owner(func(list []any) []any {
		slot++
		visit(owner, slot, list)
		for _, child := range list {
			if t.includes(child) {
				t.Walk(child, visit)
			}
		}

		return list
	})
}

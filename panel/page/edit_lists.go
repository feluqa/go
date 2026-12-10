package page

import (
	actionview "go.feluqa.numerimondes.com/panel/dsl/actions"
	"go.feluqa.numerimondes.com/panel/dsl/layout"
	"go.feluqa.numerimondes.com/panel/dsl/wire"

	"go.feluqa.numerimondes.com/panel/request"
	"slices"
	"strings"
)

// List is an ordered list of named entries a page edit changes by key: the
// page's header actions, a table's columns, filters and actions.
type List[T any] struct {
	v    *View
	what string
	// access is the list and its setter; false when its owner is missing.
	access func() ([]T, func([]T), bool)
	name   func(T) string
}

// Prepend puts entries first.
func (l *List[T]) Prepend(entries ...T) {
	if items, set, ok := l.access(); ok {
		set(append(slices.Clone(entries), items...))
	}
}

// Append puts entries last.
func (l *List[T]) Append(entries ...T) {
	if items, set, ok := l.access(); ok {
		set(append(items, entries...))
	}
}

// Before inserts entries before the entry named key.
func (l *List[T]) Before(key string, entries ...T) {
	l.at(key, func(list []T, i int) []T { return slices.Insert(list, i, entries...) })
}

// After inserts entries after the entry named key.
func (l *List[T]) After(key string, entries ...T) {
	l.at(key, func(list []T, i int) []T { return slices.Insert(list, i+1, entries...) })
}

// Replace puts entry in place of the entry named key.
func (l *List[T]) Replace(key string, entry T) {
	l.at(key, func(list []T, i int) []T {
		closeTree(list[i])
		list[i] = entry

		return list
	})
}

// Remove takes out the entry named key; a removed action cannot be called.
func (l *List[T]) Remove(key string) {
	l.at(key, func(list []T, i int) []T {
		closeTree(list[i])

		return slices.Delete(list, i, i+1)
	})
}

func (l *List[T]) at(key string, fn func(list []T, i int) []T) {
	items, set, ok := l.access()
	if !ok {
		return
	}
	names := []string{}
	for i, item := range items {
		name := l.name(item)
		if name == key {
			set(fn(items, i))

			return
		}
		if name != "" {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		names = []string{"none"}
	}
	l.v.fail("no %s %q; %ss here: %s", l.what, key, l.what, strings.Join(names, ", "))
}

// entryName is a list entry's key: an action's name, else its Key.
func entryName(item wire.Node) string {
	if action, ok := item.(*actionview.ActionBuilder); ok && action.Name() != "" {
		return action.Name()
	}

	return nodeKey(item)
}

// stackWith adds nodes to the page's root: into it when it is a stack, else
// in a new stack around it.
func stackWith(root any, nodes []any, first bool) any {
	if c, ok := root.(*layout.Container[*request.Ctx]); ok && c.Kind() == "stack" {
		if first {
			c.EditChildren(func(children []any) []any { return append(slices.Clone(nodes), children...) })
		} else {
			c.EditChildren(func(children []any) []any { return append(children, nodes...) })
		}

		return c
	}
	children := []any{}
	if root != nil {
		children = append(children, root)
	}
	if first {
		children = append(slices.Clone(nodes), children...)
	} else {
		children = append(children, nodes...)
	}

	return layout.NewContainer(wire.LayoutRenderer, "stack", children).Gap(6)
}

package panel

import (
	"fmt"
	"slices"
	"strings"
	"go.feluqa.numerimondes.com/schemas"
)

// Columns is a grid width: Cols(n) or per breakpoint with Breakpoints.
type Columns interface {
	columns() any
}

// Cols is a column count, 1-8.
type Cols int

func (c Cols) columns() any { return int(c) }

// Breakpoints is a column count per breakpoint; a zero entry is unset.
type Breakpoints struct {
	SM, MD, LG, XL int
}

func (b Breakpoints) columns() any {
	out := map[string]any{}
	for _, entry := range []struct {
		key   string
		value int
	}{{"sm", b.SM}, {"md", b.MD}, {"lg", b.LG}, {"xl", b.XL}} {
		if entry.value != 0 {
			out[entry.key] = entry.value
		}
	}

	return out
}

func validateColumns(value Columns, label string) any {
	switch v := value.(type) {
	case Cols:
		inRange(int(v), label)
	case Breakpoints:
		for key, n := range map[string]int{"sm": v.SM, "md": v.MD, "lg": v.LG, "xl": v.XL} {
			if n != 0 {
				inRange(n, label+"."+key)
			}
		}
	}

	return value.columns()
}

func inRange(value int, label string) {
	if value < 1 || value > 8 {
		panic(fmt.Sprintf("panel: invalid %s %d, must be between 1 and 8", label, value))
	}
}

func oneOf(value string, allowed []string, label string) string {
	if !slices.Contains(allowed, value) {
		panic(fmt.Sprintf("panel: invalid %s %q, allowed: %s", label, value, strings.Join(allowed, ", ")))
	}

	return value
}

func validateGap(value int, label string) int {
	if value < 0 || value > 12 {
		panic(fmt.Sprintf("panel: invalid %s %d, must be between 0 and 12", label, value))
	}

	return value
}

// Icon is a Lucide icon name; Position is "left" (default) or "right".
func iconWire(name string, position []string) map[string]any {
	pos := "left"
	if len(position) > 0 && position[0] != "" {
		pos = oneOf(position[0], []string{"left", "right"}, "icon position")
	}

	return map[string]any{"name": name, "position": pos}
}

// metaBag is node meta plus the client-side visibility ops every node builder shares.
type metaBag struct {
	meta       map[string]any
	disabledFn func(*Ctx) bool
}

func (m *metaBag) put(key string, value any) {
	if m.meta == nil {
		m.meta = map[string]any{}
	}
	m.meta[key] = value
}

// resolved is the meta as it goes on the wire: a deferred disabled() resolves.
func (m *metaBag) resolved(ctx *Ctx) map[string]any {
	out := map[string]any{}
	for key, value := range m.meta {
		out[key] = value
	}
	if m.disabledFn != nil {
		out["disabled"] = m.disabledFn(ctx)
	}

	return out
}

// Meta is embedded by builders that carry node meta; F is the builder for fluent returns.
type Meta[F any] struct {
	bag  metaBag
	self F
	key  string
}

func (m *Meta[F]) bind(self F) { m.self = self }

// SetMeta sets one node meta key directly: id, hidden, disabled, hiddenIf, disabledIf.
func (m *Meta[F]) SetMeta(key string, value any) F {
	m.bag.put(key, value)

	return m.self
}

// Key names the node for page edits (Page.EditView): a host finds it with
// View.Node or View.Section and inserts, replaces or removes around it. It is
// not sent to the client. A key a package sets is part of its API: renaming
// one breaks the hosts that edit around it.
func (m *Meta[F]) Key(key string) F {
	m.key = key

	return m.self
}

func (m *Meta[F]) editKey() string { return m.key }

// ID sets the node's DOM id.
func (m *Meta[F]) ID(id string) F { return m.SetMeta("id", id) }

// Hidden ships the node hidden; its value still submits.
func (m *Meta[F]) Hidden(hidden ...bool) F { return m.SetMeta("hidden", flag(hidden)) }

// Disabled is the server-decided initial disabled state: a starting state, not
// access control. Use DisabledIf for state that follows the form.
func (m *Meta[F]) Disabled(disabled ...bool) F { return m.SetMeta("disabled", flag(disabled)) }

// DisabledUsing decides the initial disabled state per request.
func (m *Meta[F]) DisabledUsing(fn func(ctx *Ctx) bool) F {
	m.bag.disabledFn = fn

	return m.self
}

// HiddenIf hides the node on the client while the condition holds; its value still submits.
func (m *Meta[F]) HiddenIf(cond schemas.Cond) F { return m.SetMeta("hiddenIf", cond) }

// DisabledIf disables the node on the client while the condition holds; its value still submits.
func (m *Meta[F]) DisabledIf(cond schemas.Cond) F { return m.SetMeta("disabledIf", cond) }

// Gate is embedded by builders a when() gate can drop.
type Gate[F any] struct {
	g    gate
	self F
}

func (g *Gate[F]) bind(self F) { g.self = self }

// When is the server-side existence gate: false drops the builder from the wire
// and 404s its endpoints.
func (g *Gate[F]) When(condition bool) F {
	g.g.set(condition)

	return g.self
}

func (g *Gate[F]) included(*Ctx) bool { return g.g.open() }

func (g *Gate[F]) closeGate() { g.g.set(false) }

func flag(values []bool) bool {
	return len(values) == 0 || values[0]
}

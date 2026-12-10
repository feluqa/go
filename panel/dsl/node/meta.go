package node

import (
	"go.feluqa.numerimondes.com/schemas"
)

// metaBag is node meta plus the client-side visibility ops every node builder shares.
type metaBag[C any] struct {
	meta       map[string]any
	disabledFn func(C) bool
}

func (m *metaBag[C]) put(key string, value any) {
	if m.meta == nil {
		m.meta = map[string]any{}
	}
	m.meta[key] = value
}

// resolved is the meta as it goes on the wire: a deferred disabled() resolves.
func (m *metaBag[C]) resolved(ctx C) map[string]any {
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
type Meta[C, F any] struct {
	bag  metaBag[C]
	self F
	key  string
}

// Bind sets the builder returned by fluent methods.
func (m *Meta[C, F]) Bind(self F) { m.self = self }

// SetMeta sets one node meta key directly: id, hidden, disabled, hiddenIf, disabledIf.
func (m *Meta[C, F]) SetMeta(key string, value any) F {
	m.bag.put(key, value)

	return m.self
}

// Key names the node for page edits (Page.EditView): a host finds it with
// View.Node or View.Section and inserts, replaces or removes around it. It is
// not sent to the client. A key a package sets is part of its API: renaming
// one breaks the hosts that edit around it.
func (m *Meta[C, F]) Key(key string) F {
	m.key = key

	return m.self
}

// EditKey returns the key used by page edits.
func (m *Meta[C, F]) EditKey() string { return m.key }

// ID sets the node's DOM id.
func (m *Meta[C, F]) ID(id string) F { return m.SetMeta("id", id) }

// Hidden ships the node hidden; its value still submits.
func (m *Meta[C, F]) Hidden(hidden ...bool) F { return m.SetMeta("hidden", Enabled(hidden)) }

// Disabled is the server-decided initial disabled state: a starting state, not
// access control. Use DisabledIf for state that follows the form.
func (m *Meta[C, F]) Disabled(disabled ...bool) F { return m.SetMeta("disabled", Enabled(disabled)) }

// DisabledUsing decides the initial disabled state per request.
func (m *Meta[C, F]) DisabledUsing(fn func(ctx C) bool) F {
	m.bag.disabledFn = fn

	return m.self
}

// HiddenIf hides the node on the client while the condition holds; its value still submits.
func (m *Meta[C, F]) HiddenIf(cond schemas.Cond) F { return m.SetMeta("hiddenIf", cond) }

// DisabledIf disables the node on the client while the condition holds; its value still submits.
func (m *Meta[C, F]) DisabledIf(cond schemas.Cond) F { return m.SetMeta("disabledIf", cond) }

// Gate is embedded by builders a when() gate can drop.
type Gate[C, F any] struct {
	g    Visibility
	self F
}

// Bind sets the builder returned by fluent methods.
func (g *Gate[C, F]) Bind(self F) { g.self = self }

// When is the server-side existence gate: false drops the builder from the wire
// and 404s its endpoints.
func (g *Gate[C, F]) When(condition bool) F {
	g.g.Set(condition)

	return g.self
}

// Included reports whether the node participates in the current request.
func (g *Gate[C, F]) Included(C) bool { return g.g.Open() }

// CloseGate removes the node from subsequent rendering and endpoint lookup.
func (g *Gate[C, F]) CloseGate() { g.g.Set(false) }

// Enabled returns the first supplied state, defaulting to true.
func Enabled(values []bool) bool {
	return len(values) == 0 || values[0]
}

// ResolvedMeta returns the metadata for the current request.
func (m *Meta[C, F]) ResolvedMeta(ctx C) map[string]any { return m.bag.resolved(ctx) }

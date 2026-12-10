package node

// Visibility is the when() state a builder holds; the zero value is open.
type Visibility struct {
	closed bool
}

// Set sets whether the node participates in a request.
func (g *Visibility) Set(condition bool) { g.closed = !condition }

// Open reports whether the node participates in a request.
func (g Visibility) Open() bool { return !g.closed }

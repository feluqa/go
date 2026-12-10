package node

// Renderer materializes one node in the host's request context.
type Renderer[C any] func(ctx C, kind string, options map[string]any, name string, meta map[string]any) (any, error)

// SetText adds a nonempty string to node options.
func SetText(out map[string]any, key, value string) {
	if value != "" {
		out[key] = value
	}
}

package layout

// OneNode returns the sole child or a stack holding all children.
func OneNode[C any](renderer Renderer[C], list []any) any {
	if len(list) == 1 {
		return list[0]
	}

	return NewContainer(renderer, "stack", list).Gap(6)
}

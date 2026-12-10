package schemas

// CopyableOptions returns the shared clipboard button options.
func CopyableOptions(message []string) map[string]any {
	text := "Copied"
	if len(message) > 0 {
		text = message[0]
	}

	return map[string]any{"message": text, "duration": 2000}
}

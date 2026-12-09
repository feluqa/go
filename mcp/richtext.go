package mcp

import "go.feluqa.numerimondes.com/forms"

// ValidateRichtextDocuments checks every submitted Lexical editor state at a
// form rule path, including repeated and translatable fields.
func ValidateRichtextDocuments(key string, input map[string]any, translatable bool) error {
	documents := []ValueAt{}
	if translatable {
		documents = append(documents, ValuesAt(key+".*", input)...)
	}
	for _, at := range ValuesAt(key, input) {
		if _, isMap := at.Value.(map[string]any); !translatable || !isMap {
			documents = append(documents, at)
		}
	}
	for _, at := range documents {
		if err := forms.AssertRichtextDocument(at.Path, at.Value); err != nil {
			return AgentErrorf("%s", err.Error())
		}
	}
	return nil
}

package panel

import "go.feluqa.numerimondes.com/forms"

// assertDocuments checks every rich-text document sent for a field.
func assertDocuments(field *RichtextField, key string, input map[string]any) error {
	translatable := field.core().IsTranslatable()
	documents := [][2]any{}
	if translatable {
		documents = sentAt(key+".*", input)
	}
	for _, at := range sentAt(key, input) {
		if _, isBag := at[1].(map[string]any); !translatable || !isBag {
			documents = append(documents, at)
		}
	}
	for _, at := range documents {
		if err := assertRichtextDocument(at[0].(string), at[1]); err != nil {
			return err
		}
	}
	return nil
}

func assertRichtextDocument(key string, value any) error {
	if err := forms.AssertRichtextDocument(key, value); err != nil {
		return agentErr("%s", err.Error())
	}
	return nil
}

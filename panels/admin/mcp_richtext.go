package admin

import (
	"slices"
	"strings"
)

var (
	richtextElement = []string{"children", "format", "indent", "direction"}
	richtextText    = []string{"text", "format", "detail", "mode", "style"}
	// richtextNodes are the node types the editor registers, with the keys Lexical reads on import.
	richtextNodes = map[string][]string{
		"paragraph": richtextElement, "text": richtextText, "linebreak": {}, "tab": richtextText,
		"heading": append(slices.Clone(richtextElement), "tag"), "quote": richtextElement,
		"list": append(slices.Clone(richtextElement), "listType", "start"), "listitem": append(slices.Clone(richtextElement), "value"),
		"code": richtextElement, "code-highlight": richtextText,
		"link": append(slices.Clone(richtextElement), "url"), "autolink": append(slices.Clone(richtextElement), "url"),
		"embed": {"id", "kind", "data", "version"},
	}
)

// assertDocuments checks every richtext document sent for field: one per locale when translatable.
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

// assertRichtextDocument refuses an agent-written editor state the editor could
// not open: it drops unknown nodes and fails on missing keys. nil is an empty editor.
func assertRichtextDocument(key string, value any) error {
	if value == nil {
		return nil
	}
	doc, _ := value.(map[string]any)
	root, _ := doc["root"].(map[string]any)
	if root == nil || root["type"] != "root" {
		return agentErr("%s: richtext must be a Lexical editor state {root: {...}}.", key)
	}

	return assertRichtextNode(key, root, "root", richtextElement)
}

func assertRichtextNode(key string, node map[string]any, at string, needs []string) error {
	kind := phpString(node["type"])
	for _, need := range needs {
		value, ok := node[need]
		if _, isList := value.([]any); !ok || (need == "children" && !isList) {
			return agentErr("%s: richtext node %q at %s needs %s.", key, kind, at, need)
		}
	}
	children, _ := node["children"].([]any)
	for i, raw := range children {
		path := at + ".children[" + phpString(i) + "]"
		child, _ := raw.(map[string]any)
		childType, ok := child["type"].(string)
		if !ok {
			return agentErr("%s: richtext node at %s needs type.", key, path)
		}
		childNeeds, known := richtextNodes[childType]
		if !known {
			return agentErr("%s: unknown richtext node %q at %s; allowed: %s.", key, childType, path, strings.Join(richtextNodeTypes, ", "))
		}
		if err := assertRichtextNode(key, child, path, childNeeds); err != nil {
			return err
		}
	}

	return nil
}

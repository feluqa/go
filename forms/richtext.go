package forms

import (
	"fmt"
	"slices"
	"strings"

	supportformat "go.feluqa.numerimondes.com/support/format"
)

var (
	richtextElement = []string{"children", "format", "indent", "direction"}
	richtextText    = []string{"text", "format", "detail", "mode", "style"}
	richtextNodes   = map[string][]string{
		"paragraph": richtextElement, "text": richtextText, "linebreak": {}, "tab": richtextText,
		"heading": append(slices.Clone(richtextElement), "tag"), "quote": richtextElement,
		"list": append(slices.Clone(richtextElement), "listType", "start"), "listitem": append(slices.Clone(richtextElement), "value"),
		"code": richtextElement, "code-highlight": richtextText,
		"link": append(slices.Clone(richtextElement), "url"), "autolink": append(slices.Clone(richtextElement), "url"),
		"embed": {"id", "kind", "data", "version"},
	}
	richtextNodeTypes = []string{"paragraph", "text", "linebreak", "tab", "heading", "quote", "list", "listitem", "code", "code-highlight", "link", "autolink", "embed"}
)

// RichtextNodeTypes returns the node kinds accepted in a rich-text editor state.
func RichtextNodeTypes() []string { return slices.Clone(richtextNodeTypes) }

// AssertRichtextDocument validates an editor state before it is persisted.
func AssertRichtextDocument(key string, value any) error {
	if value == nil {
		return nil
	}
	doc, _ := value.(map[string]any)
	root, _ := doc["root"].(map[string]any)
	if root == nil || root["type"] != "root" {
		return fmt.Errorf("%s: richtext must be a Lexical editor state {root: {...}}.", key)
	}
	return assertRichtextNode(key, root, "root", richtextElement)
}

func assertRichtextNode(key string, node map[string]any, at string, needs []string) error {
	kind := supportformat.ToString(node["type"])
	for _, need := range needs {
		value, ok := node[need]
		if _, isList := value.([]any); !ok || (need == "children" && !isList) {
			return fmt.Errorf("%s: richtext node %q at %s needs %s.", key, kind, at, need)
		}
	}
	children, _ := node["children"].([]any)
	for i, raw := range children {
		path := at + ".children[" + supportformat.ToString(i) + "]"
		child, _ := raw.(map[string]any)
		childType, ok := child["type"].(string)
		if !ok {
			return fmt.Errorf("%s: richtext node at %s needs type.", key, path)
		}
		childNeeds, known := richtextNodes[childType]
		if !known {
			return fmt.Errorf("%s: unknown richtext node %q at %s; allowed: %s.", key, childType, path, strings.Join(richtextNodeTypes, ", "))
		}
		if err := assertRichtextNode(key, child, path, childNeeds); err != nil {
			return err
		}
	}
	return nil
}

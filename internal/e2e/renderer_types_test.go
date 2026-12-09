package e2e

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func TestFrontendRendererTypes(t *testing.T) {
	root := filepath.Join("..", "..")
	entries, err := os.ReadDir(filepath.Join(root, "panel"))
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]bool{"chart:area": true, "chart:bar": true, "chart:line": true}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(root, "panel", entry.Name()), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			name := ""
			if fn, ok := call.Fun.(*ast.Ident); ok {
				name = fn.Name
			}
			index := -1
			switch name {
			case "newNode":
				index = 0
			case "build":
				index = 2
			case "simple":
				index = 0
			}
			if index >= 0 && len(call.Args) > index {
				if value, ok := call.Args[index].(*ast.BasicLit); ok && value.Kind == token.STRING {
					if text, err := strconv.Unquote(value.Value); err == nil {
						kinds[text] = true
					}
				}
			}
			return true
		})
	}
	list := make([]string, 0, len(kinds))
	for kind := range kinds {
		list = append(list, kind)
	}
	sort.Strings(list)
	path := filepath.Join(root, "internal", "e2e", "testdata", "contracts", "renderer-types.json")
	actual, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	actual = append(actual, '\n')
	if os.Getenv("UPDATE_RENDERER_TYPES") == "1" {
		if err := os.WriteFile(path, actual, 0644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(want) != string(actual) {
		t.Fatalf("renderer type list changed; run UPDATE_RENDERER_TYPES=1 go test ./internal/e2e -run TestFrontendRendererTypes")
	}
}

package architecture

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
)

type apiSymbol struct {
	Kind string
	File string
}

func inspectSources(module string, packages []listedPackage, byPath map[string]listedPackage) (map[apiKey]int, map[apiKey]apiSymbol, map[string][]string, error) {
	refs := map[apiKey]int{}
	apis := map[apiKey]apiSymbol{}
	filesByPackage := map[string][]string{}
	var sources []fileInfo
	fileSet := token.NewFileSet()
	for _, pkg := range packages {
		all := append(append(append(append([]string{}, pkg.GoFiles...), pkg.CgoFiles...), pkg.TestGoFiles...), pkg.XTestGoFiles...)
		for _, file := range unique(all) {
			path := filepath.Join(pkg.Dir, file)
			filesByPackage[pkg.ImportPath] = append(filesByPackage[pkg.ImportPath], path)
			tree, err := parser.ParseFile(fileSet, path, nil, 0)
			if err != nil {
				return nil, nil, nil, fmt.Errorf("parse %s: %w", path, err)
			}
			imports := map[string]string{}
			for _, spec := range tree.Imports {
				imp, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					continue
				}
				name := filepath.Base(imp)
				if target, ok := byPath[imp]; ok {
					name = target.Name
				}
				if spec.Name != nil {
					name = spec.Name.Name
				}
				if name != "_" && name != "." {
					imports[name] = imp
				}
			}
			sources = append(sources, fileInfo{path: path, owner: pkg.ImportPath, imports: imports, ast: tree})
		}
	}
	typesByPackage := map[string]map[string]bool{}
	for _, source := range sources {
		if strings.HasSuffix(source.path, "_test.go") {
			continue
		}
		for _, decl := range source.ast.Decls {
			group, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range group.Specs {
				if typ, ok := spec.(*ast.TypeSpec); ok && ast.IsExported(typ.Name.Name) {
					if typesByPackage[source.owner] == nil {
						typesByPackage[source.owner] = map[string]bool{}
					}
					typesByPackage[source.owner][typ.Name.Name] = true
				}
			}
		}
	}
	for _, source := range sources {
		if strings.HasSuffix(source.path, "_test.go") {
			continue
		}
		for name, kind := range exported(source.ast, typesByPackage[source.owner]) {
			apis[apiKey{path: source.owner, name: name}] = apiSymbol{Kind: kind, File: source.path}
		}
	}

	for _, source := range sources {
		owner := source.owner
		ast.Inspect(source.ast, func(node ast.Node) bool {
			if composite, ok := node.(*ast.CompositeLit); ok {
				if typ, ok := composite.Type.(*ast.SelectorExpr); ok {
					if importName, ok := typ.X.(*ast.Ident); ok {
						imported := source.imports[importName.Name]
						if crossPackage(imported, owner, source.ast.Name.Name, byPath, module) {
							for _, element := range composite.Elts {
								if pair, ok := element.(*ast.KeyValueExpr); ok {
									if field, ok := pair.Key.(*ast.Ident); ok {
										increment(refs, apis, apiKey{path: imported, name: typ.Sel.Name + "." + field.Name})
									}
								}
							}
						}
					}
				}
			}
			selector, ok := node.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if importName, ok := selector.X.(*ast.Ident); ok {
				imported := source.imports[importName.Name]
				if crossPackage(imported, owner, source.ast.Name.Name, byPath, module) {
					increment(refs, apis, apiKey{path: imported, name: selector.Sel.Name})
				}
			}
			// Receiver type is not resolved here; match member names as evidence only.
			externalTest := byPath[owner].Name != source.ast.Name.Name
			for key, api := range apis {
				if (key.path != owner || externalTest) && (api.Kind == "method" || api.Kind == "field") && strings.HasSuffix(key.name, "."+selector.Sel.Name) {
					refs[key]++
				}
			}
			return true
		})
	}
	return refs, apis, filesByPackage, nil
}

func crossPackage(imported, owner, packageName string, packages map[string]listedPackage, module string) bool {
	if imported == "" || (imported != module && !strings.HasPrefix(imported, module+"/")) {
		return false
	}
	if imported != owner {
		return true
	}
	return packages[owner].Name != packageName
}

func increment(refs map[apiKey]int, apis map[apiKey]apiSymbol, key apiKey) {
	if _, exists := apis[key]; exists {
		refs[key]++
	}
}

func exported(file *ast.File, exportedTypes map[string]bool) map[string]string {
	out := map[string]string{}
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil && ast.IsExported(d.Name.Name) {
				out[d.Name.Name] = "function"
			} else if d.Recv != nil && ast.IsExported(d.Name.Name) && len(d.Recv.List) > 0 {
				if recv := receiverName(d.Recv.List[0].Type); exportedTypes[recv] {
					out[recv+"."+d.Name.Name] = "method"
				}
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					if !ast.IsExported(s.Name.Name) {
						continue
					}
					out[s.Name.Name] = "type"
					switch body := s.Type.(type) {
					case *ast.StructType:
						for _, field := range body.Fields.List {
							for _, name := range field.Names {
								if ast.IsExported(name.Name) {
									out[s.Name.Name+"."+name.Name] = "field"
								}
							}
						}
					case *ast.InterfaceType:
						for _, field := range body.Methods.List {
							for _, name := range field.Names {
								if ast.IsExported(name.Name) {
									out[s.Name.Name+"."+name.Name] = "method"
								}
							}
						}
					}
				case *ast.ValueSpec:
					for _, name := range s.Names {
						if ast.IsExported(name.Name) {
							out[name.Name] = strings.ToLower(d.Tok.String())
						}
					}
				}
			}
		}
	}
	return out
}

func receiverName(expr ast.Expr) string {
	switch value := expr.(type) {
	case *ast.Ident:
		return value.Name
	case *ast.StarExpr:
		return receiverName(value.X)
	case *ast.IndexExpr:
		return receiverName(value.X)
	case *ast.IndexListExpr:
		return receiverName(value.X)
	default:
		return ""
	}
}

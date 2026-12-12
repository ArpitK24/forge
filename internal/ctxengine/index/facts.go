package index

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path"

	"github.com/ArpitK24/forge/internal/ctxengine/graph"
	"github.com/ArpitK24/forge/internal/ctxengine/symbols"
)

// Facts are aligned with chunks and contain no database IDs. M2.1 uses
// a narrow same-package Go call producer to exercise the storage contract.
// Imports, selectors, methods and Python resolution belong to M2.2.
type symbolFacts struct {
	key  string
	refs []reference
}
type reference struct {
	key        string
	kind       graph.Kind
	line, col  int
	confidence float64
}

func extractFacts(filename string, src []byte, chunks []Chunk) []symbolFacts {
	facts := make([]symbolFacts, len(chunks))
	for i, c := range chunks {
		if c.IsSymbol() {
			facts[i].key = "symbol:" + c.SymbolID(filename)
		}
	}
	if symbols.Language(filename) != "go" {
		return facts
	}
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, filename, src, parser.SkipObjectResolution)
	if err != nil {
		return facts
	}
	prefix := "go:func:" + path.Dir(filename) + ":" + f.Name.Name + ":"
	byName := map[string]int{}
	for i, c := range chunks {
		if c.Kind == string(symbols.KindFunc) {
			facts[i].key = prefix + c.Name
			if _, duplicate := byName[c.Name]; duplicate {
				// Multiple init functions share a lexical ID. Never attribute calls to the wrong one.
				byName[c.Name] = -1
			} else {
				byName[c.Name] = i
			}
		}
	}
	for _, imp := range f.Imports {
		if imp.Name != nil && imp.Name.Name == "." {
			return facts
		}
	}
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil {
			continue
		}
		i, ok := byName[fn.Name.Name]
		if !ok || i < 0 {
			continue
		}
		// Prefer missing a call to linking a locally bound function value.
		// Conservatively exclude the name throughout the whole function.
		bound := map[string]bool{}
		var calls []*ast.Ident
		ast.Inspect(fn, func(n ast.Node) bool {
			switch v := n.(type) {
			case *ast.Field:
				for _, id := range v.Names {
					bound[id.Name] = true
				}
			case *ast.ValueSpec:
				for _, id := range v.Names {
					bound[id.Name] = true
				}
			case *ast.TypeSpec:
				bound[v.Name.Name] = true
			case *ast.AssignStmt:
				if v.Tok == token.DEFINE {
					for _, lhs := range v.Lhs {
						if id, ok := lhs.(*ast.Ident); ok {
							bound[id.Name] = true
						}
					}
				}
			case *ast.RangeStmt:
				if v.Tok == token.DEFINE {
					for _, lhs := range []ast.Expr{v.Key, v.Value} {
						if id, ok := lhs.(*ast.Ident); ok {
							bound[id.Name] = true
						}
					}
				}
			case *ast.CallExpr:
				if id, ok := v.Fun.(*ast.Ident); ok {
					calls = append(calls, id)
				}
			}
			return true
		})
		for _, id := range calls {
			if bound[id.Name] {
				continue
			}
			pos := fs.PositionFor(id.Pos(), false)
			facts[i].refs = append(facts[i].refs, reference{prefix + id.Name, graph.Calls, pos.Line, pos.Column, 1})
		}
	}
	return facts
}

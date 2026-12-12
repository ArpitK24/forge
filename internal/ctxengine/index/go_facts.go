package index

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"strconv"
	"strings"

	"github.com/ArpitK24/forge/internal/ctxengine/graph"
)

func goFacts(filename string, src []byte, chunks []Chunk, facts []symbolFacts) {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, filename, src, parser.SkipObjectResolution)
	if err != nil {
		return
	}
	dir := path.Dir(filename)
	prefix := "go:" + dir + ":" + f.Name.Name + ":"
	byName := map[string]int{}
	for i, c := range chunks {
		if !c.IsSymbol() {
			continue
		}
		facts[i].key = prefix + c.Name
		if f.Name.Name != "main" && !strings.HasSuffix(filename, "_test.go") && ast.IsExported(strings.SplitN(c.Name, ".", 2)[0]) {
			facts[i].export = ":" + c.Name
			if dir != "." {
				facts[i].export = "/" + dir + facts[i].export
			}
		}
		if _, dup := byName[c.Name]; dup {
			byName[c.Name] = -1
		} else {
			byName[c.Name] = i
		}
	}
	imports := map[string]string{}
	for _, imp := range f.Imports {
		pkg, err := strconv.Unquote(imp.Path.Value)
		if err != nil || path.Clean(pkg) != pkg {
			continue
		}
		alias := path.Base(pkg)
		if imp.Name != nil {
			alias = imp.Name.Name
		}
		if alias == "." {
			return
		}
		if alias == "_" {
			continue
		}
		if _, dup := imports[alias]; dup {
			pkg = ""
		}
		imports[alias] = pkg
	}
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		name := fn.Name.Name
		if fn.Recv != nil && len(fn.Recv.List) == 1 {
			recv := baseType(fn.Recv.List[0].Type)
			if id, ok := recv.(*ast.Ident); ok {
				name = id.Name + "." + name
			} else {
				continue
			}
		}
		i, ok := byName[name]
		if !ok || i < 0 {
			continue
		}
		goUses(fs, fn, prefix, imports, &facts[i])
	}
}

func baseType(x ast.Expr) ast.Expr {
	for {
		switch v := x.(type) {
		case *ast.StarExpr:
			x = v.X
		case *ast.ParenExpr:
			x = v.X
		case *ast.IndexExpr:
			x = v.X
		case *ast.IndexListExpr:
			x = v.X
		default:
			return x
		}
	}
}

// A repeated binding is ambiguous across scopes. Discard its type rather
// than guessing which declaration is visible at a particular use.
func localTypes(fn *ast.FuncDecl) map[string]ast.Expr {
	types := map[string]ast.Expr{}
	bind := func(x ast.Expr, typ ast.Expr) {
		if id, ok := x.(*ast.Ident); ok {
			if _, exists := types[id.Name]; exists {
				typ = nil
			}
			types[id.Name] = typ
		}
	}
	ast.Inspect(fn, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.Field:
			for _, id := range v.Names {
				bind(id, v.Type)
			}
		case *ast.ValueSpec:
			for _, id := range v.Names {
				bind(id, v.Type)
			}
		case *ast.TypeSpec:
			bind(v.Name, nil)
		case *ast.AssignStmt:
			if v.Tok == token.DEFINE {
				for i, lhs := range v.Lhs {
					var typ ast.Expr
					if len(v.Lhs) == len(v.Rhs) {
						rhs := v.Rhs[i]
						if u, ok := rhs.(*ast.UnaryExpr); ok && u.Op == token.AND {
							rhs = u.X
						}
						if lit, ok := rhs.(*ast.CompositeLit); ok {
							typ = lit.Type
						}
					}
					bind(lhs, typ)
				}
			}
		case *ast.RangeStmt:
			if v.Tok == token.DEFINE {
				bind(v.Key, nil)
				bind(v.Value, nil)
			}
		}
		return true
	})
	return types
}

func goUses(fs *token.FileSet, fn *ast.FuncDecl, prefix string, imports map[string]string, out *symbolFacts) {
	locals := localTypes(fn)
	selector := func(sel *ast.SelectorExpr) (string, bool) {
		id, ok := sel.X.(*ast.Ident)
		if !ok {
			return "", false
		}
		member := sel.Sel.Name
		if typ, local := locals[id.Name]; local {
			switch t := baseType(typ).(type) {
			case *ast.Ident:
				return prefix + t.Name + "." + member, false
			case *ast.SelectorExpr:
				pkg, ok := t.X.(*ast.Ident)
				if !ok {
					return "", false
				}
				id = pkg
				member = t.Sel.Name + "." + member
			default:
				return "", false
			}
		}
		if pkg, ok := imports[id.Name]; ok {
			if pkg != "" && ast.IsExported(sel.Sel.Name) {
				return "import:" + pkg + ":" + member, true
			}
			return "", true
		}
		return "", false
	}
	called := map[*ast.SelectorExpr]bool{}
	ast.Inspect(fn, func(n ast.Node) bool {
		var x ast.Expr
		kind := graph.Calls
		switch v := n.(type) {
		case *ast.CallExpr:
			x = v.Fun
			if sel, ok := x.(*ast.SelectorExpr); ok {
				called[sel] = true
			}
		case *ast.SelectorExpr:
			if called[v] {
				return true
			}
			x = v
			kind = graph.References
		default:
			return true
		}
		site := x.Pos()
		switch v := x.(type) {
		case *ast.SelectorExpr:
			site = v.Sel.Pos()
		case *ast.Ident: // Keep the source identifier location.
		default:
			site = n.(*ast.CallExpr).Lparen
		}
		pos := fs.PositionFor(site, false)
		switch v := x.(type) {
		case *ast.Ident:
			if _, local := locals[v.Name]; !local {
				out.use(prefix+v.Name, kind, pos.Line, pos.Column, false)
			}
		case *ast.SelectorExpr:
			key, imported := selector(v)
			out.use(key, kind, pos.Line, pos.Column, imported)
		default:
			out.use("", kind, pos.Line, pos.Column, false)
		}
		return true
	})
}

package lint

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Paths are repo-relative and slash-separated; every entry must say why the
// colours there are legitimate.
type exception struct {
	path   string
	reason string
}

var exceptions = []exception{
	{
		path: "gallery",
		// Demo application, not library API: its window background and
		// sample swatch palette are the demo's subject matter, and its
		// hand-built light theme predates a tokens-based constructor.
		reason: "demo app; illustrative backgrounds and sample palettes",
	},
	{
		path: "button/gallery",
		// Same as gallery/: a nested demo module whose page background
		// and row fills exist only to showcase the button variants.
		reason: "demo app; illustrative backgrounds",
	},
}

// Every colour a component paints comes from theme/tokens, because a hex
// literal in component code silently forks the palette.
//
// Files are matched on the AST, so this file's own prose does not trip the
// lint.
//
// Three shapes are deliberately not flagged:
//
//   - _test.go files, wholesale. Golden tests and fixtures paint specific
//     throwaway colours by nature; listing every fixture would bloat the
//     allow-list without adding protection, since test colours never ship.
//   - The empty literal color.NRGBA{}. The zero value expresses "unset"
//     or "fully transparent", not a colour choice.
//   - Literals with at least one non-literal element (variable, named
//     constant, call, field access). Those construct or derive a colour
//     at runtime — blends, lerps, tints of token colours — rather than
//     hard-coding one.
//
// Any remaining hard-coded colour in library source must be allow-listed
// in exceptions below with a reason, or migrated to a token.
//
// theme is exempt by not carrying this test: theme/tokens and theme/color
// are where literal colours legitimately live. If this lint ever lands in
// theme, those two packages are its allow-list.
func TestNoLiteralColors(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatalf("locating module root: %v", err)
	}

	var offenders []string
	fset := token.NewFileSet()
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "testdata", "vendor", "node_modules":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			rel = path
		}
		rel = filepath.ToSlash(rel)
		if allowed(rel) {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		names, dot := colorImportNames(f)
		if len(names) == 0 && !dot {
			return nil
		}
		ast.Inspect(f, func(n ast.Node) bool {
			cl, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			switch {
			case isNRGBA(cl.Type, names, dot):
				if len(cl.Elts) > 0 && allBasicLits(cl) {
					offenders = append(offenders,
						fmt.Sprintf("%s:%d", rel, fset.Position(cl.Pos()).Line))
				}
			case isNRGBASlice(cl.Type, names, dot):
				for _, e := range cl.Elts {
					inner, ok := e.(*ast.CompositeLit)
					if ok && inner.Type == nil && len(inner.Elts) > 0 && allBasicLits(inner) {
						offenders = append(offenders,
							fmt.Sprintf("%s:%d", rel, fset.Position(inner.Pos()).Line))
					}
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("walking %s: %v", root, err)
	}

	if len(offenders) > 0 {
		t.Errorf("hard-coded colour literals in library source "+
			"(design colours come from theme tokens; "+
			"fix, or allow-list with a reason in internal/lint/noliteralcolor_test.go):\n  %s",
			strings.Join(offenders, "\n  "))
	}
}

func allowed(rel string) bool {
	for _, e := range exceptions {
		if rel == e.path || strings.HasPrefix(rel, e.path+"/") {
			return true
		}
	}
	return false
}

func colorImportNames(f *ast.File) (names map[string]bool, dot bool) {
	names = map[string]bool{}
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil || p != "image/color" {
			continue
		}
		switch {
		case imp.Name == nil:
			names["color"] = true
		case imp.Name.Name == ".":
			dot = true
		case imp.Name.Name == "_":
			// blank import: no reachable name
		default:
			names[imp.Name.Name] = true
		}
	}
	return names, dot
}

func isNRGBA(expr ast.Expr, names map[string]bool, dot bool) bool {
	switch t := expr.(type) {
	case *ast.SelectorExpr:
		id, ok := t.X.(*ast.Ident)
		return ok && names[id.Name] && t.Sel.Name == "NRGBA"
	case *ast.Ident:
		return dot && t.Name == "NRGBA"
	}
	return false
}

// The element literals of such a slice may omit their type.
func isNRGBASlice(expr ast.Expr, names map[string]bool, dot bool) bool {
	arr, ok := expr.(*ast.ArrayType)
	return ok && isNRGBA(arr.Elt, names, dot)
}

func allBasicLits(cl *ast.CompositeLit) bool {
	for _, e := range cl.Elts {
		if kv, ok := e.(*ast.KeyValueExpr); ok {
			e = kv.Value
		}
		if _, ok := e.(*ast.BasicLit); !ok {
			return false
		}
	}
	return true
}

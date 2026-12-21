//go:build gosetta

package gosetta

import (
	"go/ast"
	"go/parser"
	"go/token"
	"sort"
	"strings"
)

// qualifyModelNames qualifies references in the generated walker before its
// imports are assembled. Selector names and keyed literal fields stay local.
func qualifyModelNames(source, prefix string, names map[string]bool) string {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "generated.go", source, 0)
	if err != nil {
		// The stage writer reports syntax errors when it formats the output.
		return source
	}
	keys := make(map[token.Pos]bool)
	ast.Inspect(file, func(node ast.Node) bool {
		if pair, ok := node.(*ast.KeyValueExpr); ok {
			keys[pair.Key.Pos()] = true
		}
		return true
	})
	var offsets []int
	for _, ident := range file.Unresolved {
		if names[ident.Name] && !keys[ident.Pos()] {
			offsets = append(offsets, fset.Position(ident.Pos()).Offset)
		}
	}
	sort.Ints(offsets)
	var out strings.Builder
	last := 0
	for _, offset := range offsets {
		out.WriteString(source[last:offset])
		out.WriteString(prefix)
		last = offset
	}
	out.WriteString(source[last:])
	return out.String()
}

package generator

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strings"
)

// measureRecursion adds the termination directives that go-lean requires for
// each function in a call cycle. Generated walkers take the visited node first.
//
// A fold step is entered with an element of the list, and calls the walker with
// the same element. Its measure must lie between those of the list's owner and
// the walker, so cycles with steps use doubled measures.
func measureRecursion(source string) string {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "generated.go", source, parser.ParseComments)
	if err != nil {
		// The stage writer reports syntax errors when it formats the output.
		return source
	}
	functions := map[string]*ast.FuncDecl{}
	var names []string
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil {
			functions[fn.Name.Name] = fn
			names = append(names, fn.Name.Name)
		}
	}
	calls, steps := map[string][]string{}, map[string]bool{}
	for _, name := range names {
		called, foreign := map[*ast.Ident]bool{}, map[*ast.Ident]bool{}
		ast.Inspect(functions[name].Body, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.SelectorExpr:
				foreign[node.Sel] = true
			case *ast.CallExpr:
				if callee, ok := node.Fun.(*ast.Ident); ok {
					called[callee] = true
				}
			case *ast.Ident:
				if functions[node.Name] != nil && !foreign[node] {
					calls[name] = append(calls[name], node.Name)
					steps[node.Name] = steps[node.Name] || !called[node]
				}
			}
			return true
		})
	}
	reachable := map[string]map[string]bool{}
	for _, name := range names {
		reached := map[string]bool{}
		for pending := slices.Clone(calls[name]); len(pending) != 0; {
			next := pending[len(pending)-1]
			pending = pending[:len(pending)-1]
			if !reached[next] {
				reached[next] = true
				pending = append(pending, calls[next]...)
			}
		}
		reachable[name] = reached
	}
	var out strings.Builder
	last := 0
	for _, name := range names {
		fn := functions[name]
		if !reachable[name][name] || strings.Contains(docText(fn.Doc), "//golean:termination:") {
			continue
		}
		doubled := slices.ContainsFunc(names, func(other string) bool {
			return steps[other] && reachable[name][other] && reachable[other][name]
		})
		measure := "sizeOf " + fn.Type.Params.List[0].Names[0].Name
		if doubled {
			measure = "2 * " + measure
			if steps[name] {
				measure += " + 1"
			}
		}
		offset := fset.Position(fn.Pos()).Offset
		out.WriteString(source[last:offset])
		fmt.Fprintf(&out, "//golean:termination:by %s\n", measure)
		last = offset
	}
	out.WriteString(source[last:])
	return out.String()
}

// docText returns the raw comments, since CommentGroup.Text drops directives.
func docText(doc *ast.CommentGroup) string {
	var text strings.Builder
	if doc != nil {
		for _, comment := range doc.List {
			text.WriteString(comment.Text + "\n")
		}
	}
	return text.String()
}

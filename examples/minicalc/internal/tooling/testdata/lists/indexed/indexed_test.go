package indexed_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/bindings"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/indexed/all"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/indexed/compiler"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/indexed/counts"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/indexed/first"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/lengths"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/opaque/lengths/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/syntax/parser"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/uses"
)

func value[T any](t *testing.T, result lean.Result[T, build.Diagnostics]) T {
	t.Helper()
	if result.IsErr() {
		t.Fatal(messages(result.Error()))
	}
	return result.Value().Get()
}

func messages(failure lean.Option[build.Diagnostics]) string {
	return strings.Join(lean.FoldList(failure.Get(), nil, func(d build.Diagnostic, all []string) []string { return append(all, d.Message) }), ", ")
}

func check(t *testing.T, source string) (firstFailure, allFailures lean.Result[lengthsmodel.Program, build.Diagnostics]) {
	t.Helper()
	program := value(t, parser.Parse(lean.ByteArrayFromBytes([]byte(source))))
	tree := value(t, resolved.Run(program, value(t, bindings.Run(program))))
	used := value(t, counts.Run(value(t, uses.Run(tree))))
	measured := value(t, lengths.Run(tree))
	return first.Run(measured.Program, measured.Index, used), all.Run(measured.Program, measured.Index, used)
}

func TestChecksReadIndexes(t *testing.T) {
	first, all := check(t, "fn f() { let a; let name; if 1 { print a ,| (7, [a, a]); } else { let other; }; }")
	if got := messages(first.Error()); got != "unused name" {
		t.Errorf("fail-fast: got %q", got)
	}
	if got := messages(all.Error()); got != "unused name, short, seven, short, short, unused other" {
		t.Errorf("collecting: got %q", got)
	}
	first, all = check(t, "fn f() { let a; let name; print name; }")
	if first.IsErr() || !reflect.DeepEqual(first, all) {
		t.Errorf("got %v and %v", first, all)
	}
}

func TestTransformReadsIndexes(t *testing.T) {
	compile := func(source string) lengthsmodel.Program {
		return value(t, compiler.Run(build.Settings{}, lean.ByteArrayFromBytes([]byte(source))))
	}
	texts := func(program lengthsmodel.Program) string {
		var all []string
		lean.FoldList(program.Case().(lengthsmodel.ProgramNode).Decls, 0, func(decl lengthsmodel.Decl, _ int) int {
			return lean.FoldList(decl.Case().(lengthsmodel.FnDecl).Body, 0, func(stmt lengthsmodel.Stmt, _ int) int {
				if node, ok := stmt.Case().(lengthsmodel.Print); ok {
					lean.FoldList(node.Values, 0, func(expr lengthsmodel.Expr, _ int) int {
						switch node := expr.Case().(type) {
						case lengthsmodel.Number:
							all = append(all, node.Text)
						case lengthsmodel.Variable:
							all = append(all, node.Name)
						}
						return 0
					})
				}
				return 0
			})
		})
		return strings.Join(all, " ")
	}
	if got := texts(compile("fn f() { let once; let twice; let two; print once ,| twice ,| twice ,| two; }")); got != "1 twice twice two" {
		t.Errorf("got %s", got)
	}
}

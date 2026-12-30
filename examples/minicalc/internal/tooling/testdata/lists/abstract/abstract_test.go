package abstract_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/abstract/compiler"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/abstract/loop"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/abstract/maybe"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/bindings"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/syntax/parser"
)

var optimized = build.Settings{OptimizationLevel: 2}

func value[T any](t *testing.T, result lean.Result[T, build.Diagnostics]) T {
	t.Helper()
	if !result.IsOk() {
		t.Fatal(failure(result))
	}
	var zero T
	return result.Value().UnwrapOr(zero)
}

func failure[T any](result lean.Result[T, build.Diagnostics]) string {
	var all []string
	lean.FoldList(result.Error().UnwrapOr(build.Diagnostics{}), 0, func(d build.Diagnostic, _ int) int {
		span := d.Span.UnwrapOr(build.SourceSpan{})
		all = append(all, fmt.Sprintf("%s@%d-%d", d.Message, span.Start, span.End))
		return 0
	})
	return strings.Join(all, ", ")
}

func resolve(t *testing.T, source string) resolvedmodel.Program {
	t.Helper()
	program := value(t, parser.Parse(lean.ByteArrayFromBytes([]byte(source))))
	return value(t, resolved.Run(program, value(t, bindings.Run(program))))
}

// numbers returns the text of the numbers in the print statement.
func numbers(program resolvedmodel.Program) string {
	var all []string
	lean.FoldList(program.Case().(resolvedmodel.ProgramNode).Decls, 0, func(decl resolvedmodel.Decl, _ int) int {
		return lean.FoldList(decl.Case().(resolvedmodel.FnDecl).Body, 0, func(stmt resolvedmodel.Stmt, _ int) int {
			if node, ok := stmt.Case().(resolvedmodel.Print); ok {
				lean.FoldList(node.Values, 0, func(expr resolvedmodel.Expr, _ int) int {
					switch node := expr.Case().(type) {
					case resolvedmodel.Number:
						all = append(all, node.Text)
					case resolvedmodel.Variable:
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

const source = "fn f() { let name; let n; print name ,| n ,| 1234; }"

func TestTransformReadsIndex(t *testing.T) {
	program := resolve(t, source)
	if got := numbers(value(t, maybe.Run(optimized, program))); got != "4 n 123" {
		t.Errorf("optional pipeline: got %s", got)
	}
	if got := numbers(value(t, loop.Run(optimized, program))); got != "4 n 1" {
		t.Errorf("fixed-point pipeline: got %s", got)
	}
	for name, run := range map[string]func(build.Settings, resolvedmodel.Program) lean.Result[resolvedmodel.Program, build.Diagnostics]{"optional": maybe.Run, "fixed point": loop.Run} {
		if got := value(t, run(build.Settings{}, program)); !reflect.DeepEqual(got, program) {
			t.Errorf("%s: a skipped pipeline changed the program", name)
		}
	}
}

func TestLoweringReadsTableAndIndex(t *testing.T) {
	module := value(t, compiler.Run(optimized, lean.ByteArrayFromBytes([]byte("type a = int fn f() { let name; }"))))
	first := lean.FoldList(module.Decls, ir.Decl{}, func(decl, _ ir.Decl) ir.Decl { return decl })
	if got := first.Case().(ir.Alias).Name; got != "name:4:2" {
		t.Errorf("got %s", got)
	}
}

func TestAbstractFailure(t *testing.T) {
	result := compiler.Run(optimized, lean.ByteArrayFromBytes([]byte("fn f() { let _a; }")))
	if got := failure(result); got != "reserved name@9-15" {
		t.Errorf("got %q", got)
	}
}

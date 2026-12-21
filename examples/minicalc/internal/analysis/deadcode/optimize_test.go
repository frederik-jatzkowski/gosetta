package deadcode_test

import (
	"reflect"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/optir"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
)

func TestOptimizeReplacesDeadBindingWithNoop(t *testing.T) {
	dead, live := symbolsmodel.Key{ID: 0}, symbolsmodel.Key{ID: 1}
	statements := lean.Cons(optir.MakeLet(dead, optir.MakeLiteral(99)),
		lean.Cons(optir.MakeLet(live, optir.MakeLiteral(2)), lean.List[optir.Stmt]{}))
	program := optir.MakeProgram(statements, optir.MakeReference(live))
	result := deadcode.Run(build.DefaultSettings(), program)
	if result.IsErr() {
		t.Fatal(result.Error().UnwrapOr(build.Diagnostics{}))
	}
	optimized := result.Value().UnwrapOr(optir.Program{})
	got := lean.FoldList(optimized.Statements, []optir.Stmt(nil), func(stmt optir.Stmt, out []optir.Stmt) []optir.Stmt {
		return append(out, stmt)
	})
	if len(got) != 2 {
		t.Fatalf("got %d statements, want 2", len(got))
	}
	if _, ok := got[0].Case().(optir.Noop); !ok {
		t.Fatalf("dead binding is %T, want Noop", got[0].Case())
	}
	if node, ok := got[1].Case().(optir.Let); !ok || node.DefKey != live {
		t.Fatalf("live binding changed: %v", got[1].Case())
	}
	skipped := deadcode.Run(build.Settings{OptimizationLevel: 1}, program)
	if skipped.IsErr() || !reflect.DeepEqual(skipped.Value().UnwrapOr(optir.Program{}), program) {
		t.Fatalf("disabled optimization changed the input: %v", skipped)
	}
}

package optional_test

import (
	"reflect"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/first"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional/listprojection"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional/repeat"
	"github.com/frederik-jatzkowski/gosetta/pkg/transform"
)

func TestOptionalProjectionPreservesEarlierFieldsAndOrder(t *testing.T) {
	first, second := symbolsmodel.Key{ID: 2}, symbolsmodel.Key{ID: 5}
	resolved := func(typeName string, firstValue int64) resolvedmodel.Program {
		binding := func(key symbolsmodel.Key, name string, value int64) resolvedmodel.Stmt {
			return resolvedmodel.NewStmtLetStmt(resolvedmodel.LetStmt{
				DefKey: key, Name: name, TypeName: typeName,
				Init: resolvedmodel.NewExprIntLit(resolvedmodel.IntLit{Value: value}),
			})
		}
		return resolvedmodel.NewProgramProgramNode(resolvedmodel.ProgramNode{
			Statements: resolvedmodel.NewStatementsMoreStatements(resolvedmodel.MoreStatements{
				Head: binding(first, "first", firstValue),
				Tail: resolvedmodel.NewStatementsMoreStatements(resolvedmodel.MoreStatements{
					Head: binding(second, "second", 9),
					Tail: resolvedmodel.NewStatementsEmptyStatements(resolvedmodel.EmptyStatements{}),
				}),
			}),
			Final: resolvedmodel.NewExprVarExpr(resolvedmodel.VarExpr{Name: "second", DefKey: second}),
		})
	}
	input := resolved("int", 4)
	result := optional.Run(build.DefaultSettings(), input)
	if result.IsErr() || !reflect.DeepEqual(result.Value().UnwrapOr(resolvedmodel.Program{}), resolved("int", 17)) {
		t.Fatalf("enabled driver failed to retain the rewrite after projection: %v", result)
	}

	invalid := resolved("invalid", 4)
	if result := optional.Run(build.DefaultSettings(), invalid); !result.IsErr() {
		t.Fatal("enabled driver accepted an invalid type")
	}
	skipped := optional.Run(build.Settings{OptimizationLevel: 1}, invalid)
	if skipped.IsErr() || !reflect.DeepEqual(skipped.Value().UnwrapOr(resolvedmodel.Program{}), invalid) {
		t.Fatalf("skipped driver failed to return the input: %v", skipped)
	}

	var zero transform.Step[resolvedmodel.Program]
	folded := repeat.RunTracked(build.DefaultSettings(), input)
	if step := folded.Value().UnwrapOr(zero); folded.IsErr() || !step.Changed || !reflect.DeepEqual(step.Value, resolved("int", 23)) {
		t.Fatalf("nested rewrite did not reach its fixed point: %v", folded)
	}
	stable := repeat.RunTracked(build.DefaultSettings(), resolved("int", 23))
	if step := stable.Value().UnwrapOr(zero); stable.IsErr() || step.Changed || !reflect.DeepEqual(step.Value, resolved("int", 23)) {
		t.Fatalf("stable input reported a rewrite: %v", stable)
	}
	skippedRound := repeat.RunTracked(build.Settings{OptimizationLevel: 1}, invalid)
	if step := skippedRound.Value().UnwrapOr(zero); skippedRound.IsErr() || step.Changed || !reflect.DeepEqual(step.Value, invalid) {
		t.Fatalf("skipped nested pipeline reported a rewrite: %v", skippedRound)
	}
	if result := repeat.RunTracked(build.DefaultSettings(), invalid); !result.IsErr() {
		t.Fatal("fixed-point pipeline did not propagate a nested diagnostic")
	}
}

func TestOptionalProjectionPreservesListFields(t *testing.T) {
	input := first.MakeProgram(lean.Cons(first.MakeDeclare("a"),
		lean.Cons(first.MakeDeclare("b"),
			lean.Cons(first.MakeReference("a"),
				lean.Cons(first.MakeReference("b"), lean.List[first.Entry]{})))))
	result := listprojection.Run(build.DefaultSettings(), input)
	if result.IsErr() || !reflect.DeepEqual(result.Value().UnwrapOr(first.Program{}), input) {
		t.Fatalf("list projection did not preserve the input: %v", result)
	}
}

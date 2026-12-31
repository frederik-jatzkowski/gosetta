package optional_test

import (
	"reflect"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/numbered/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/first"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional/listprojection"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional/oneround"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional/repeat"
)

func TestOptionalProjectionPreservesEarlierFieldsAndOrder(t *testing.T) {
	first, second := symbolsmodel.Key{ID: 2}, symbolsmodel.Key{ID: 5}
	resolved := func(typeName string, firstValue int64) numberedmodel.Program {
		binding := func(key symbolsmodel.Key, name string, value int64) numberedmodel.Stmt {
			return numberedmodel.NewStmtLetStmt(numberedmodel.LetStmt{
				DefKey: key, Name: name, TypeName: typeName,
				Init: numberedmodel.NewExprIntLit(numberedmodel.IntLit{Value: value}),
			})
		}
		return numberedmodel.NewProgramProgramNode(numberedmodel.ProgramNode{
			Statements: numberedmodel.NewStatementsMoreStatements(numberedmodel.MoreStatements{
				Head: binding(first, "first", firstValue),
				Tail: numberedmodel.NewStatementsMoreStatements(numberedmodel.MoreStatements{
					Head: binding(second, "second", 9),
					Tail: numberedmodel.NewStatementsEmptyStatements(numberedmodel.EmptyStatements{}),
				}),
			}),
			Final: numberedmodel.NewExprVarExpr(numberedmodel.VarExpr{Name: "second", DefKey: second}),
		})
	}
	input := resolved("int", 4)
	result := optional.Run(build.DefaultSettings(), input)
	if result.IsErr() || !reflect.DeepEqual(result.Value().UnwrapOr(numberedmodel.Program{}), resolved("int", 17)) {
		t.Fatalf("enabled driver failed to retain the rewrite after projection: %v", result)
	}

	invalid := resolved("invalid", 4)
	if result := optional.Run(build.DefaultSettings(), invalid); !result.IsErr() {
		t.Fatal("enabled driver accepted an invalid type")
	}
	skipped := optional.Run(build.Settings{OptimizationLevel: 1}, invalid)
	if skipped.IsErr() || !reflect.DeepEqual(skipped.Value().UnwrapOr(numberedmodel.Program{}), invalid) {
		t.Fatalf("skipped driver failed to return the input: %v", skipped)
	}

	var zero repeat.Step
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

func TestFixedPointRounds(t *testing.T) {
	program := func(final numberedmodel.Expr) numberedmodel.Program {
		return numberedmodel.NewProgramProgramNode(numberedmodel.ProgramNode{
			Statements: numberedmodel.NewStatementsEmptyStatements(numberedmodel.EmptyStatements{}), Final: final,
		})
	}
	literal := func(value int64) numberedmodel.Program {
		return program(numberedmodel.NewExprIntLit(numberedmodel.IntLit{Value: value}))
	}
	missing := program(numberedmodel.NewExprVarExpr(numberedmodel.VarExpr{Name: "missing", DefKey: symbolsmodel.Key{ID: 99}}))
	noRounds, rounds := build.Settings{OptimizationLevel: 0}, build.DefaultSettings()
	for _, test := range []struct {
		name        string
		settings    build.Settings
		input, want numberedmodel.Program
		changed     bool
	}{
		{"limit of zero runs no stage", noRounds, missing, missing, false},
		{"limit stops before the fixed point", rounds, literal(4), literal(17), true},
		{"limit stops before a later failure", rounds, literal(99), missing, true},
		{"stable input", rounds, literal(23), literal(23), false},
	} {
		result := oneround.RunTracked(test.settings, test.input)
		if want := (oneround.Step{Value: test.want, Changed: test.changed}); !reflect.DeepEqual(result, lean.Ok[oneround.Step, build.Diagnostics](want)) {
			t.Errorf("%s: got %v", test.name, result)
		}
	}
	for _, input := range []numberedmodel.Program{missing, literal(99)} {
		result := repeat.RunTracked(rounds, input)
		if want := build.SingleDiagnostic("inferred", "attribute", "missing index"); !reflect.DeepEqual(result, lean.Err[repeat.Step](want)) {
			t.Errorf("got %v", result)
		}
	}
}

func TestRewriteSpans(t *testing.T) {
	span := func(start, end uint) lean.Option[build.SourceSpan] {
		return lean.Some(build.SourceSpan{Start: start, End: end})
	}
	literal := func(value int64, start, end uint) numberedmodel.Expr {
		return numberedmodel.NewExprIntLit(numberedmodel.IntLit{Value: value, Span: span(start, end)})
	}
	program := func(final numberedmodel.Expr) numberedmodel.Program {
		return numberedmodel.NewProgramProgramNode(numberedmodel.ProgramNode{
			Statements: numberedmodel.NewStatementsEmptyStatements(numberedmodel.EmptyStatements{}),
			Final:      final, Span: span(0, 9),
		})
	}
	for _, test := range []struct {
		name        string
		input, want numberedmodel.Expr
	}{
		{"new node inherits", literal(4, 2, 3), literal(17, 2, 3)},
		{"existing child keeps its span", numberedmodel.NewExprGroupExpr(numberedmodel.GroupExpr{Inner: literal(1, 3, 4), Span: span(2, 5)}), literal(1, 3, 4)},
	} {
		result := optional.Run(build.DefaultSettings(), program(test.input))
		if result.IsErr() || !reflect.DeepEqual(result.Value().UnwrapOr(numberedmodel.Program{}), program(test.want)) {
			t.Errorf("%s: got %v", test.name, result)
		}
	}
}

func TestOptionalProjectionPreservesListFields(t *testing.T) {
	input := first.MakeProgram(lean.Cons(first.MakeDeclare("a"),
		lean.Cons(first.MakeDeclare("b"),
			lean.Cons(first.MakeReference("a", lean.Some(build.SourceSpan{Start: 3, End: 4})),
				lean.Cons(first.MakeReference("b", lean.None[build.SourceSpan]()), lean.List[first.Entry]{})))))
	result := listprojection.Run(build.DefaultSettings(), input)
	if result.IsErr() || !reflect.DeepEqual(result.Value().UnwrapOr(first.Program{}), input) {
		t.Fatalf("list projection did not preserve the input: %v", result)
	}
}

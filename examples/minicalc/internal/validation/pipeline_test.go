package validation_test

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/numbered/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
	"github.com/frederik-jatzkowski/gosetta/internal/diagnosticstest"

	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/numbered"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax/parser"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/types"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/validation"
)

func TestResolveRejectsInvisibleReferences(t *testing.T) {
	for _, source := range []string{"missing", "let x: int = x; x", "let x: int = y; let y: int = 1; x"} {
		t.Run(source, func(t *testing.T) {
			parsed := parse(t, source)
			table := must(t, symbols.Run(parsed))
			requireFailure(t, resolved.Run(parsed, table), "resolved", "")
		})
	}
}

func TestAttributePassesKeepSpans(t *testing.T) {
	const source = "let x: int = 1; (x)"
	annotated := must(t, declared.Run(resolve(t, source)))
	program := must(t, inferred.Run(annotated.Program, annotated.Index))
	node := program.Case().(inferredmodel.ProgramNode)
	let := node.Statements.Case().(inferredmodel.MoreStatements).Head.Case().(inferredmodel.LetStmt)
	group := node.Final.Case().(inferredmodel.GroupExpr)
	for _, test := range []struct {
		span lean.Option[build.SourceSpan]
		want string
	}{
		{node.Span, source},
		{let.Span, "let x: int = 1;"},
		{let.Init.Case().(inferredmodel.IntLit).Span, "1"},
		{group.Span, "(x)"},
		{group.Inner.Case().(inferredmodel.VarExpr).Span, "x"},
	} {
		span := test.span.UnwrapOr(build.SourceSpan{})
		if got := source[span.Start:span.End]; got != test.want {
			t.Errorf("span covers %q, want %q", got, test.want)
		}
	}
}

func TestGeneratedAttributeDiagnostics(t *testing.T) {
	check := func(result lean.Option[build.Diagnostics], code, message string, start, end uint) {
		t.Helper()
		failure := diagnosticstest.First(result.UnwrapOr(build.Diagnostics{}))
		if failure.Code != code || failure.Message != message || failure.Span.UnwrapOr(build.SourceSpan{}) != (build.SourceSpan{Start: start, End: end}) {
			t.Errorf("got %+v, want %s at %d..%d with message %s", failure, code, start, end, message)
		}
	}
	parsed := parse(t, "let x: int = 1; y")
	check(resolved.Run(parsed, must(t, symbols.Run(parsed))).Error(), "attribute.unresolved_name", `unresolved name "y"`, 16, 17)
	check(resolved.Run(parsed, symbolsmodel.DefTable{}).Error(), "attribute.missing_declaration", "missing declaration", 0, 15)

	input := resolve(t, "let x: int = 1; x").Case().(numberedmodel.ProgramNode)
	statements := input.Statements.Case().(numberedmodel.MoreStatements)
	statements.Tail = input.Statements
	input.Statements = numberedmodel.NewStatementsMoreStatements(statements)
	check(declared.Run(numberedmodel.NewProgramProgramNode(input)).Error(), "attribute.duplicate_key", "duplicate attribute key", 0, 15)
}

func TestIntegerConversion(t *testing.T) {
	program := resolve(t, "007 + 9223372036854775807").Case().(numberedmodel.ProgramNode)
	sum := program.Final.Case().(numberedmodel.AddExpr)
	left, right := sum.Left.Case().(numberedmodel.IntLit), sum.Right.Case().(numberedmodel.IntLit)
	if left.Text != "007" || left.Value != 7 || right.Value != 9223372036854775807 {
		t.Errorf("got %+v and %+v", left, right)
	}
	parsed := parse(t, "1 + 9223372036854775808")
	result := numbered.Run(must(t, resolved.Run(parsed, must(t, symbols.Run(parsed)))))
	requireFailure(t, result, "numbered", "does not fit in 64 bits")
	failure := diagnosticstest.First(result.Error().UnwrapOr(build.Diagnostics{}))
	if span := failure.Span.UnwrapOr(build.SourceSpan{}); span != (build.SourceSpan{Start: 4, End: 23}) {
		t.Errorf("got span %+v", span)
	}
}

func TestAttributeIndexFailures(t *testing.T) {
	input := resolve(t, "let x: int = 1; x")
	declarations := must(t, declared.Run(input))
	requireFailure(t, inferred.Run(declarations.Program, declaredmodel.AttributeIndex{}), "inferred", "")

	node := input.Case().(numberedmodel.ProgramNode)
	statements := node.Statements.Case().(numberedmodel.MoreStatements)
	duplicate := numberedmodel.NewStatementsMoreStatements(numberedmodel.MoreStatements{Head: statements.Head, Tail: node.Statements})
	requireFailure(t, declared.Run(numberedmodel.NewProgramProgramNode(numberedmodel.ProgramNode{Statements: duplicate, Final: node.Final})), "declared", "duplicate")
}

func TestValidationRejectsInitializerMismatch(t *testing.T) {
	literal := inferredmodel.NewExprIntLit(inferredmodel.IntLit{InferredType: types.Int})
	statement := inferredmodel.NewStmtLetStmt(inferredmodel.LetStmt{DeclaredType: 0, Init: literal})
	statements := inferredmodel.NewStatementsMoreStatements(inferredmodel.MoreStatements{Head: statement})
	program := inferredmodel.NewProgramProgramNode(inferredmodel.ProgramNode{Statements: statements, Final: literal})
	requireFailure(t, validation.Run(program), "validation", "initializer")
}

func TestInferenceReportsTheFirstChildFailure(t *testing.T) {
	const invalidType types.Type = 2
	index := declaredmodel.AttributeIndex{
		Values: lean.OrderedMap[uint32, uint8]{}.Insert(0, invalidType),
	}
	literal := declaredmodel.NewExprIntLit(declaredmodel.IntLit{Value: 1})
	wrongType := declaredmodel.NewExprVarExpr(declaredmodel.VarExpr{DefKey: symbolsmodel.Key{ID: 0}})
	missing := declaredmodel.NewExprVarExpr(declaredmodel.VarExpr{DefKey: symbolsmodel.Key{ID: 1}})
	arithmetic := declaredmodel.NewExprAddExpr(declaredmodel.AddExpr{Left: wrongType, Right: literal})
	for _, test := range []struct {
		left, right declaredmodel.Expr
		message     string
	}{
		{arithmetic, missing, "arithmetic operands"},
		{missing, arithmetic, "missing index"},
	} {
		final := declaredmodel.NewExprAddExpr(declaredmodel.AddExpr{Left: test.left, Right: test.right})
		program := declaredmodel.NewProgramProgramNode(declaredmodel.ProgramNode{Final: final})
		requireFailure(t, inferred.Run(program, index), "inferred", test.message)
	}
}

func parse(t *testing.T, source string) syntax.Program {
	t.Helper()
	return must(t, parser.Parse(lean.ByteArrayFromBytes([]byte(source))))
}

func resolve(t *testing.T, source string) numberedmodel.Program {
	t.Helper()
	program := parse(t, source)
	return must(t, numbered.Run(must(t, resolved.Run(program, must(t, symbols.Run(program))))))
}

func must[T any](t *testing.T, result lean.Result[T, build.Diagnostics]) T {
	t.Helper()
	if err := result.Error(); err.IsSome() {
		var zero build.Diagnostics
		t.Fatal(err.UnwrapOr(zero))
	}
	var zero T
	return result.Value().UnwrapOr(zero)
}

func requireFailure[T any](t *testing.T, result lean.Result[T, build.Diagnostics], stage, message string) {
	t.Helper()
	var zero build.Diagnostics
	err := diagnosticstest.First(result.Error().UnwrapOr(zero))
	if err.Stage != stage || !strings.Contains(err.Message, message) {
		t.Fatalf("got %v, want %s error containing %q", err, stage, message)
	}
}

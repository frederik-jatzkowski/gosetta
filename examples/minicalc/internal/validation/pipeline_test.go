package validation_test

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
	"github.com/frederik-jatzkowski/gosetta/internal/diagnosticstest"

	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred"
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

	input := resolve(t, "let x: int = 1; x").Case().(resolvedmodel.ProgramNode)
	statements := input.Statements.Case().(resolvedmodel.MoreStatements)
	statements.Tail = input.Statements
	input.Statements = resolvedmodel.NewStatementsMoreStatements(statements)
	check(declared.Run(resolvedmodel.NewProgramProgramNode(input)).Error(), "attribute.duplicate_key", "duplicate attribute key", 0, 15)
}

func TestAttributeIndexFailures(t *testing.T) {
	input := resolve(t, "let x: int = 1; x")
	declarations := must(t, declared.Run(input))
	requireFailure(t, inferred.Run(declarations.Program, declaredmodel.AttributeIndex{}), "inferred", "")

	node := input.Case().(resolvedmodel.ProgramNode)
	statements := node.Statements.Case().(resolvedmodel.MoreStatements)
	duplicate := resolvedmodel.NewStatementsMoreStatements(resolvedmodel.MoreStatements{Head: statements.Head, Tail: node.Statements})
	requireFailure(t, declared.Run(resolvedmodel.NewProgramProgramNode(resolvedmodel.ProgramNode{Statements: duplicate, Final: node.Final})), "declared", "duplicate")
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

func resolve(t *testing.T, source string) resolvedmodel.Program {
	t.Helper()
	program := parse(t, source)
	return must(t, resolved.Run(program, must(t, symbols.Run(program))))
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

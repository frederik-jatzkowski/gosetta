package validation_test

import (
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

func TestAttributesThroughValidation(t *testing.T) {
	input := resolve(t, "let x: int = 10; let y: int = (x + 20); y * 2")
	program := input.Case().(resolved.ProgramNode)
	first := program.Statements.Case().(resolved.MoreStatements)
	second := first.Tail.Case().(resolved.MoreStatements)
	x := first.Head.Case().(resolved.LetStmt).DefKey
	y := second.Head.Case().(resolved.LetStmt).DefKey
	xUse := second.Head.Case().(resolved.LetStmt).Init.Case().(resolved.GroupExpr).Inner.Case().(resolved.AddExpr).Left.Case().(resolved.VarExpr)
	yUse := program.Final.Case().(resolved.MulExpr).Left.Case().(resolved.VarExpr)
	if x == y || xUse.DefKey != x || yUse.DefKey != y {
		t.Fatalf("declarations %v and %v, references %v and %v", x, y, xUse.DefKey, yUse.DefKey)
	}

	declarations := must(t, declared.Run(input))
	declaration := declarations.Program.Case().(declared.ProgramNode).Statements.Case().(declared.MoreStatements).Head.Case().(declared.LetStmt)
	if declaration.DeclaredType != types.Int || declarations.Index.Lookup(x).UnwrapOr(0) != types.Int || declarations.Index.Lookup(y).UnwrapOr(0) != types.Int {
		t.Fatal("missing declared type")
	}
	annotated := must(t, inferred.Run(declarations.Program, declarations.Index))
	checked := must(t, validation.Run(annotated)).Case().(inferred.ProgramNode)
	node := checked.Statements.Case().(inferred.MoreStatements).Tail.Case().(inferred.MoreStatements).Head.Case().(inferred.LetStmt)
	group := node.Init.Case().(inferred.GroupExpr)
	add := group.Inner.Case().(inferred.AddExpr)
	product := checked.Final.Case().(inferred.MulExpr)
	for _, typ := range []types.Type{node.DeclaredType, group.InferredType, add.InferredType, inferred.TypeOf(add.Left), inferred.TypeOf(add.Right), product.InferredType, inferred.TypeOf(product.Left), inferred.TypeOf(product.Right)} {
		if typ != types.Int {
			t.Fatalf("type = %v, want int", typ)
		}
	}
}

func TestResolveRejectsInvisibleReferences(t *testing.T) {
	for _, source := range []string{"missing", "let x: int = x; x", "let x: int = y; let y: int = 1; x"} {
		t.Run(source, func(t *testing.T) {
			parsed := parse(t, source)
			table := must(t, symbols.Run(parsed))
			requireFailure(t, resolved.Run(parsed, table), "resolved", "")
		})
	}
}

func TestAttributeIndexFailures(t *testing.T) {
	input := resolve(t, "let x: int = 1; x")
	declarations := must(t, declared.Run(input))
	requireFailure(t, inferred.Run(declarations.Program, declared.AttributeIndex{}), "inferred", "")

	node := input.Case().(resolved.ProgramNode)
	statements := node.Statements.Case().(resolved.MoreStatements)
	duplicate := resolved.NewStatementsMoreStatements(resolved.MoreStatements{Head: statements.Head, Tail: node.Statements})
	requireFailure(t, declared.Run(resolved.NewProgramProgramNode(resolved.ProgramNode{Statements: duplicate, Final: node.Final})), "declared", "duplicate")
}

func TestValidationRejectsInitializerMismatch(t *testing.T) {
	literal := inferred.NewExprIntLit(inferred.IntLit{InferredType: types.Int})
	statement := inferred.NewStmtLetStmt(inferred.LetStmt{DeclaredType: 0, Init: literal})
	statements := inferred.NewStatementsMoreStatements(inferred.MoreStatements{Head: statement})
	program := inferred.NewProgramProgramNode(inferred.ProgramNode{Statements: statements, Final: literal})
	requireFailure(t, validation.Run(program), "validation", "initializer")
}

func TestInferenceReportsTheFirstChildFailure(t *testing.T) {
	const invalidType types.Type = 2
	index := declared.AttributeIndex{
		Values: lean.OrderedMap[uint32, uint8]{}.Insert(0, invalidType),
	}
	literal := declared.NewExprIntLit(declared.IntLit{Value: 1})
	wrongType := declared.NewExprVarExpr(declared.VarExpr{DefKey: symbols.Key{ID: 0}})
	missing := declared.NewExprVarExpr(declared.VarExpr{DefKey: symbols.Key{ID: 1}})
	arithmetic := declared.NewExprAddExpr(declared.AddExpr{Left: wrongType, Right: literal})
	for _, test := range []struct {
		left, right declared.Expr
		message     string
	}{
		{arithmetic, missing, "arithmetic operands"},
		{missing, arithmetic, "missing index"},
	} {
		final := declared.NewExprAddExpr(declared.AddExpr{Left: test.left, Right: test.right})
		program := declared.NewProgramProgramNode(declared.ProgramNode{Final: final})
		requireFailure(t, inferred.Run(program, index), "inferred", test.message)
	}
}

func parse(t *testing.T, source string) syntax.Program {
	t.Helper()
	return must(t, parser.Parse(lean.ByteArrayFromBytes([]byte(source))))
}

func resolve(t *testing.T, source string) resolved.Program {
	t.Helper()
	program := parse(t, source)
	return must(t, resolved.Run(program, must(t, symbols.Run(program))))
}

func must[T any, E ~struct{ Stage, Message string }](t *testing.T, result lean.Result[T, E]) T {
	t.Helper()
	if err := result.Error(); err.IsSome() {
		var zero E
		t.Fatal(err.UnwrapOr(zero))
	}
	var zero T
	return result.Value().UnwrapOr(zero)
}

func requireFailure[T any, E ~struct{ Stage, Message string }](t *testing.T, result lean.Result[T, E], stage, message string) {
	t.Helper()
	var zero E
	err := syntax.CompileError(result.Error().UnwrapOr(zero))
	if err.Stage != stage || !strings.Contains(err.Message, message) {
		t.Fatalf("got %v, want %s error containing %q", err, stage, message)
	}
}

package typed

import (
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax/parser"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/types"
)

func TestAnnotateOperandsAndResult(t *testing.T) {
	parsed := parser.Parse(lean.ByteArrayFromBytes([]byte("eq add 255 1 0")))
	if parsed.IsErr() {
		t.Fatal(parsed.Error().UnwrapOr(syntax.CompileError{}))
	}
	checked := Run(parsed.Value().UnwrapOr(syntax.Program{}))
	if checked.IsErr() {
		t.Fatal(checked.Error().UnwrapOr(syntax.CompileError{}))
	}
	root := checked.Value().UnwrapOr(Program{}).Case().(ProgramNode)
	eq := root.Expression.Case().(EqExpr)
	add := eq.Left.Case().(AddExpr)
	if eq.InferredType != types.Bool || add.InferredType != types.U8 ||
		add.Left.Case().(IntLit).InferredType != types.U8 ||
		add.Right.Case().(IntLit).InferredType != types.U8 ||
		eq.Right.Case().(IntLit).InferredType != types.U8 {
		t.Fatal("expected Bool on eq and U8 on all its descendants")
	}
}

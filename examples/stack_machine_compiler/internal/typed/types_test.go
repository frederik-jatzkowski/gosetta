package typed

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed/model"

	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/numbered"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/numbered/model"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax/parser"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/types"
)

func TestAnnotateOperandsAndResult(t *testing.T) {
	parsed := parser.Parse(lean.ByteArrayFromBytes([]byte("eq add 255 1 0")))
	if parsed.IsErr() {
		t.Fatal(parsed.Error().UnwrapOr(build.Diagnostics{}))
	}
	converted := numbered.Run(parsed.Value().UnwrapOr(syntax.Program{}))
	if converted.IsErr() {
		t.Fatal(converted.Error().UnwrapOr(build.Diagnostics{}))
	}
	checked := Run(converted.Value().UnwrapOr(numberedmodel.Program{}))
	if checked.IsErr() {
		t.Fatal(checked.Error().UnwrapOr(build.Diagnostics{}))
	}
	root := checked.Value().UnwrapOr(typedmodel.Program{}).Case().(typedmodel.ProgramNode)
	eq := root.Expression.Case().(typedmodel.EqExpr)
	add := eq.Left.Case().(typedmodel.AddExpr)
	if eq.InferredType != types.Bool || add.InferredType != types.U8 ||
		add.Left.Case().(typedmodel.IntLit).InferredType != types.U8 ||
		add.Right.Case().(typedmodel.IntLit).InferredType != types.U8 ||
		eq.Right.Case().(typedmodel.IntLit).InferredType != types.U8 {
		t.Fatal("expected Bool on eq and U8 on all its descendants")
	}
}

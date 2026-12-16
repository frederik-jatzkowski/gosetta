package model

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/lowered"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed"
)

// CompileAST resolves expression types and lowers the annotated AST.
//
//golean:export
func CompileAST(program syntax.Program) lean.Result[ir.Program, syntax.CompileError] {
	checked := typed.Run(program)
	if checked.IsErr() {
		failure := checked.Error().UnwrapOr(typed.CompileError{Stage: "typed", Message: "missing error"})
		return lean.Err[ir.Program](syntax.CompileError{Stage: failure.Stage, Message: failure.Message})
	}
	result := lowered.Run(checked.Value().UnwrapOr(typed.Program{}), lowered.Context{})
	if result.IsErr() {
		failure := result.Error().UnwrapOr(lowered.CompileError{Stage: "lowered", Message: "missing error"})
		return lean.Err[ir.Program](syntax.CompileError{Stage: failure.Stage, Message: failure.Message})
	}
	return lean.Ok[ir.Program, syntax.CompileError](result.Value().UnwrapOr(ir.Program{Ops: lean.List[ir.Op]{}}))
}

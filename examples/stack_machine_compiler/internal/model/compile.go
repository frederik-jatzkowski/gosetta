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
		return lean.Err[ir.Program](checked.Error().UnwrapOr(syntax.CompileError{Stage: "typed", Message: "missing error"}))
	}
	return lowered.Run(checked.Value().UnwrapOr(typed.Program{}))
}

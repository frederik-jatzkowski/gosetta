//golean:verify:import examples.stack_machine_compiler.internal.typed.pass_gen
//golean:verify:import examples.stack_machine_compiler.internal.lowered.pass_gen
//golean:verify:import examples.stack_machine_compiler.internal.constfold.pass_gen
package model

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/constfold"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/lowered"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/lowered/model"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed/model"
)

// CompileAST resolves expression types, folds constants, and lowers the annotated AST.
//
//golean:abstract typed.Run
//golean:abstract lowered.Run
//golean:abstract constfold.Apply
//golean:verify typeErrorStopsCompilation : ∀ program failure, dependency0.operation program = .error failure → CompileAST dependency0 dependency1 dependency2 program = .error (.mk failure.«field:Stage» failure.«field:Message»)
func CompileAST(program syntax.Program) lean.Result[ir.Program, syntax.CompileError] {
	checked := typed.Run(program)
	if checked.IsErr() {
		failure := checked.Error().UnwrapOr(typedmodel.CompileError{Stage: "typed", Message: "missing error"})
		return lean.Err[ir.Program](syntax.CompileError{Stage: failure.Stage, Message: failure.Message})
	}
	programToLower := constfold.Apply(checked.Value().UnwrapOr(typedmodel.Program{}))
	result := lowered.Run(programToLower, loweredmodel.Context{})
	if result.IsErr() {
		failure := result.Error().UnwrapOr(loweredmodel.CompileError{Stage: "lowered", Message: "missing error"})
		return lean.Err[ir.Program](syntax.CompileError{Stage: failure.Stage, Message: failure.Message})
	}
	return lean.Ok[ir.Program, syntax.CompileError](result.Value().UnwrapOr(ir.Program{Ops: lean.List[ir.Op]{}}))
}

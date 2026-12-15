//golean:verify:import examples.stack_machine_compiler.internal.syntax.Termination
package typed

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/types"
)

func inferLiteral(value int64) lean.Result[types.Type, syntax.CompileError] {
	if value < 0 || value > 255 {
		return typeError("integer literal must be between 0 and 255")
	}
	return lean.Ok[types.Type, syntax.CompileError](types.U8)
}

func inferArithmetic(left, right types.Type) lean.Result[types.Type, syntax.CompileError] {
	return binaryType(left, right, types.U8, types.U8, "arithmetic operands must be U8")
}

func inferComparison(left, right types.Type) lean.Result[types.Type, syntax.CompileError] {
	return binaryType(left, right, types.U8, types.Bool, "comparison operands must be U8")
}

func inferAnd(left, right types.Type) lean.Result[types.Type, syntax.CompileError] {
	return binaryType(left, right, types.Bool, types.Bool, "and operands must be Bool")
}

func inferNot(operand types.Type) lean.Result[types.Type, syntax.CompileError] {
	if operand != types.Bool {
		return typeError("not operand must be Bool")
	}
	return lean.Ok[types.Type, syntax.CompileError](types.Bool)
}

func binaryType(left, right, required, result types.Type, message string) lean.Result[types.Type, syntax.CompileError] {
	if left != required || right != required {
		return typeError(message)
	}
	return lean.Ok[types.Type, syntax.CompileError](result)
}

func typeError(message string) lean.Result[types.Type, syntax.CompileError] {
	return lean.Err[types.Type](syntax.CompileError{Stage: "typed", Message: message})
}

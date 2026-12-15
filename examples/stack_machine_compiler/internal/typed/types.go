//golean:verify:import examples.stack_machine_compiler.internal.syntax.Termination
package typed

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/types"
)

func inferIntLit(node IntLit) lean.Result[types.Type, syntax.CompileError] {
	if node.Value < 0 || node.Value > 255 {
		return typeError("integer literal must be between 0 and 255")
	}
	return lean.Ok[types.Type, syntax.CompileError](types.U8)
}

func arithmeticType(left, right types.Type) lean.Result[types.Type, syntax.CompileError] {
	return binaryType(left, right, types.U8, types.U8, "arithmetic operands must be U8")
}

func comparisonType(left, right types.Type) lean.Result[types.Type, syntax.CompileError] {
	return binaryType(left, right, types.U8, types.Bool, "comparison operands must be U8")
}

func inferAndExpr(node AndExpr) lean.Result[types.Type, syntax.CompileError] {
	return binaryType(TypeOf(node.Left), TypeOf(node.Right), types.Bool, types.Bool, "and operands must be Bool")
}

func inferNotExpr(node NotExpr) lean.Result[types.Type, syntax.CompileError] {
	if TypeOf(node.Operand) != types.Bool {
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

func inferAddExpr(node AddExpr) lean.Result[types.Type, syntax.CompileError] {
	return arithmeticType(TypeOf(node.Left), TypeOf(node.Right))
}

func inferSubExpr(node SubExpr) lean.Result[types.Type, syntax.CompileError] {
	return arithmeticType(TypeOf(node.Left), TypeOf(node.Right))
}

func inferEqExpr(node EqExpr) lean.Result[types.Type, syntax.CompileError] {
	return comparisonType(TypeOf(node.Left), TypeOf(node.Right))
}

func inferLtExpr(node LtExpr) lean.Result[types.Type, syntax.CompileError] {
	return comparisonType(TypeOf(node.Left), TypeOf(node.Right))
}

func TypeOf(expr Expr) types.Type {
	switch node := expr.Case().(type) {
	case IntLit:
		return node.InferredType
	case TrueLit:
		return node.InferredType
	case FalseLit:
		return node.InferredType
	case AddExpr:
		return node.InferredType
	case SubExpr:
		return node.InferredType
	case EqExpr:
		return node.InferredType
	case LtExpr:
		return node.InferredType
	case AndExpr:
		return node.InferredType
	case NotExpr:
		return node.InferredType
	}
	return 0
}

package typedmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/build"

	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/types"
)

//golean:export
func InferIntLit(node IntLit) lean.Result[types.Type, build.Diagnostics] {
	if node.Value < 0 || node.Value > 255 {
		return typeError("integer literal must be between 0 and 255")
	}
	return lean.Ok[types.Type, build.Diagnostics](types.U8)
}

func arithmeticType(left, right types.Type) lean.Result[types.Type, build.Diagnostics] {
	return binaryType(left, right, types.U8, types.U8, "arithmetic operands must be U8")
}

func comparisonType(left, right types.Type) lean.Result[types.Type, build.Diagnostics] {
	return binaryType(left, right, types.U8, types.Bool, "comparison operands must be U8")
}

//golean:export
func InferAndExpr(node AndExpr) lean.Result[types.Type, build.Diagnostics] {
	return binaryType(TypeOf(node.Left), TypeOf(node.Right), types.Bool, types.Bool, "and operands must be Bool")
}

//golean:export
func InferNotExpr(node NotExpr) lean.Result[types.Type, build.Diagnostics] {
	if !types.IsBool(TypeOf(node.Operand)) {
		return typeError("not operand must be Bool")
	}
	return lean.Ok[types.Type, build.Diagnostics](types.Bool)
}

func binaryType(left, right, required, result types.Type, message string) lean.Result[types.Type, build.Diagnostics] {
	if left != required || right != required {
		return typeError(message)
	}
	return lean.Ok[types.Type, build.Diagnostics](result)
}

func typeError(message string) lean.Result[types.Type, build.Diagnostics] {
	return lean.Err[types.Type](build.SingleDiagnostic("typed", "typed.failure", message))
}

//golean:export
func InferAddExpr(node AddExpr) lean.Result[types.Type, build.Diagnostics] {
	return arithmeticType(TypeOf(node.Left), TypeOf(node.Right))
}

//golean:export
func InferSubExpr(node SubExpr) lean.Result[types.Type, build.Diagnostics] {
	return arithmeticType(TypeOf(node.Left), TypeOf(node.Right))
}

//golean:export
func InferEqExpr(node EqExpr) lean.Result[types.Type, build.Diagnostics] {
	return comparisonType(TypeOf(node.Left), TypeOf(node.Right))
}

//golean:export
func InferLtExpr(node LtExpr) lean.Result[types.Type, build.Diagnostics] {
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

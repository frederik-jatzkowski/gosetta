package inferred

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/types"
)

func inferArithmetic(left, right types.Type) lean.Result[types.Type, syntax.CompileError] {
	if left == types.Int && right == types.Int {
		return lean.Ok[types.Type, syntax.CompileError](types.Int)
	}
	return lean.Err[types.Type](syntax.CompileError{Stage: "inferred", Message: "arithmetic operands must be int"})
}

// TypeOf returns the inferred type attached to the expression.
//
//golean:export
func TypeOf(expr Expr) types.Type {
	switch node := expr.Case().(type) {
	case IntLit:
		return node.InferredType
	case VarExpr:
		return node.InferredType
	case AddExpr:
		return node.InferredType
	case MulExpr:
		return node.InferredType
	case GroupExpr:
		return node.InferredType
	}
	return 0
}

func inferAddExpr(node AddExpr) lean.Result[types.Type, syntax.CompileError] {
	return inferArithmetic(TypeOf(node.Left), TypeOf(node.Right))
}

func inferMulExpr(node MulExpr) lean.Result[types.Type, syntax.CompileError] {
	return inferArithmetic(TypeOf(node.Left), TypeOf(node.Right))
}

package inferredmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared/model"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/types"
)

func inferArithmetic(left, right types.Type) lean.Result[types.Type, build.Diagnostics] {
	if left == types.Int && right == types.Int {
		return lean.Ok[types.Type, build.Diagnostics](types.Int)
	}
	return lean.Err[types.Type](build.SingleDiagnostic("inferred", "inferred.failure", "arithmetic operands must be int"))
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

//golean:export
func InferAddExpr(node AddExpr) lean.Result[types.Type, build.Diagnostics] {
	return inferArithmetic(TypeOf(node.Left), TypeOf(node.Right))
}

//golean:export
func InferMulExpr(node MulExpr) lean.Result[types.Type, build.Diagnostics] {
	return inferArithmetic(TypeOf(node.Left), TypeOf(node.Right))
}

//golean:export
func InferGroupExpr(node GroupExpr) lean.Result[types.Type, build.Diagnostics] {
	return lean.Ok[types.Type, build.Diagnostics](TypeOf(node.Inner))
}

//golean:export
func InferVarExpr(node VarExpr, declaredTypes declaredmodel.AttributeIndex) lean.Result[types.Type, build.Diagnostics] {
	result := declaredTypes.Lookup(node.DefKey)
	if !result.IsSome() {
		return lean.Err[types.Type](build.SingleDiagnostic("inferred", "attribute", "missing index"))
	}
	return lean.Ok[types.Type, build.Diagnostics](result.UnwrapOr(types.Int))
}

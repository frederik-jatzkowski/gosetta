package constfoldmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed/model"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/types"
)

// FoldExpr folds an addition of two byte literals.
//
//golean:export
func FoldExpr(expr typedmodel.Expr) lean.Option[typedmodel.Expr] {
	switch node := expr.Case().(type) {
	case typedmodel.AddExpr:
		left := byteLiteral(node.Left)
		right := byteLiteral(node.Right)
		if left < 0 || right < 0 {
			return lean.None[typedmodel.Expr]()
		}
		sum := left + right
		if sum > 255 {
			return byteExpr(sum - 256)
		}
		return byteExpr(sum)
	case typedmodel.IntLit:
		return lean.None[typedmodel.Expr]()
	case typedmodel.TrueLit:
		return lean.None[typedmodel.Expr]()
	case typedmodel.FalseLit:
		return lean.None[typedmodel.Expr]()
	case typedmodel.SubExpr:
		return lean.None[typedmodel.Expr]()
	case typedmodel.EqExpr:
		return lean.None[typedmodel.Expr]()
	case typedmodel.LtExpr:
		return lean.None[typedmodel.Expr]()
	case typedmodel.AndExpr:
		return lean.None[typedmodel.Expr]()
	case typedmodel.NotExpr:
		return lean.None[typedmodel.Expr]()
	}
	return lean.None[typedmodel.Expr]()
}

func byteLiteral(expr typedmodel.Expr) int64 {
	switch node := expr.Case().(type) {
	case typedmodel.IntLit:
		if node.Value >= 0 && node.Value <= 255 {
			return node.Value
		}
		return -1
	case typedmodel.TrueLit:
		return -1
	case typedmodel.FalseLit:
		return -1
	case typedmodel.AddExpr:
		return -1
	case typedmodel.SubExpr:
		return -1
	case typedmodel.EqExpr:
		return -1
	case typedmodel.LtExpr:
		return -1
	case typedmodel.AndExpr:
		return -1
	case typedmodel.NotExpr:
		return -1
	}
	return -1
}

// byteExpr creates a literal without source text.
func byteExpr(value int64) lean.Option[typedmodel.Expr] {
	return lean.Some(typedmodel.NewExprIntLit(typedmodel.IntLit{Text: "", Value: value, InferredType: types.U8, Span: lean.None[build.SourceSpan]()}))
}

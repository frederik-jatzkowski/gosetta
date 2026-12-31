package rewritemodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
)

//golean:export
func RewriteLiteral(expr inferredmodel.Expr) lean.Option[inferredmodel.Expr] {
	switch node := expr.Case().(type) {
	case inferredmodel.IntLit:
		if node.Value == 4 {
			return lean.Some(inferredmodel.NewExprIntLit(inferredmodel.IntLit{Text: node.Text, Value: 17, InferredType: node.InferredType, Span: lean.None[build.SourceSpan]()}))
		}
		if node.Value == 17 {
			return lean.Some(inferredmodel.NewExprIntLit(inferredmodel.IntLit{Text: node.Text, Value: 23, InferredType: node.InferredType, Span: lean.None[build.SourceSpan]()}))
		}
		if node.Value == 99 {
			// The next round reports the variable without a declaration.
			return lean.Some(inferredmodel.NewExprVarExpr(inferredmodel.VarExpr{Name: "missing", DefKey: symbolsmodel.Key{ID: 99}, InferredType: node.InferredType, Span: lean.None[build.SourceSpan]()}))
		}
	case inferredmodel.VarExpr:
	case inferredmodel.AddExpr:
	case inferredmodel.MulExpr:
	case inferredmodel.GroupExpr:
		return lean.Some(node.Inner)
	}
	return lean.None[inferredmodel.Expr]()
}

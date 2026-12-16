//go:build gosetta

package inferred

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/types"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec describes the inferred pass.
func Spec() *gosetta.AttrSpec {
	declaredTypes := gosetta.NewAttrPassFactory[types.Type](resolved.Spec(), "DeclaredType").Index(declared.Spec(), "declared")

	f := gosetta.NewAttrPassFactory[types.Type](declared.Spec(), "InferredType")
	return f.Pass(
		f.For[declared.IntLit]().Use(types.Int),
		f.For[declared.VarExpr]().FromIndex(declaredTypes, declared.VarExpr.UseDefKey),
		f.For[declared.GroupExpr]().FromChild(declared.GroupExpr.UseInner),
		f.For[declared.AddExpr]().ComputeResult(inferAddExpr),
		f.For[declared.MulExpr]().ComputeResult(inferMulExpr),
	)
}

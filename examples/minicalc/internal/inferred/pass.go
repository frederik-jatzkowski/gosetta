//go:build gosetta

package inferred

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared/model"
	inferredmodel "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/types"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec describes the inferred pass.
func Spec() *gosetta.AttrSpec {
	declaredTypes := gosetta.NewAttrPassFactory[types.Type](resolved.Spec(), "DeclaredType").Index(declared.Spec(), "declared")

	f := gosetta.NewAttrPassFactory[types.Type](declared.Spec(), "InferredType")
	return f.Pass(
		f.For[declaredmodel.IntLit]().Use(types.Int),
		f.For[declaredmodel.VarExpr]().FromIndex(declaredTypes, declaredmodel.VarExpr.UseDefKey),
		f.For[declaredmodel.GroupExpr]().FromChild(declaredmodel.GroupExpr.UseInner),
		f.For[declaredmodel.AddExpr]().ComputeResult(inferredmodel.InferAddExpr),
		f.For[declaredmodel.MulExpr]().ComputeResult(inferredmodel.InferMulExpr),
	)
}

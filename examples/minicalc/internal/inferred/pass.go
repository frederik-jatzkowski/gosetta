//go:build gosetta

package inferred

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared/model"
	inferredmodel "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred/tree"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/types"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec describes the inferred pass.
func Spec() *gosetta.AttrSpec {

	upstream := declared.Spec()
	f := gosetta.Attributes().PassFactory(inferredtree.Spec(), upstream)
	declaredTypes := f.IndexFrom(upstream)
	return f.Pass(f.Indices(declaredTypes), f.Rules(
		f.For[declaredmodel.IntLit]().Use(types.Int),
		f.For[declaredmodel.VarExpr]().Compute(inferredmodel.InferVarExpr, declaredTypes),
		f.For[declaredmodel.GroupExpr]().Compute(inferredmodel.InferGroupExpr),
		f.For[declaredmodel.AddExpr]().Compute(inferredmodel.InferAddExpr),
		f.For[declaredmodel.MulExpr]().Compute(inferredmodel.InferMulExpr),
	))
}

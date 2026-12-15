//go:build gosetta

package inferred

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/types"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec describes the inferred pass.
func Spec() *gosetta.AttrSpec {
	declaredTypes := declared.Spec().Index("declared")

	return gosetta.NewAttrPass(declared.Spec()).
		Attribute[types.Type]("InferredType").
		Rule[declared.IntLit]().Use(types.Int).EndRule().
		Rule[declared.VarExpr]().FromIndex(declaredTypes, declared.VarExpr.UseDefKey).EndRule().
		Rule[declared.GroupExpr]().FromChild(declared.GroupExpr.UseInner).EndRule().
		Rule[declared.AddExpr]().Compute(inferArithmetic,
		gosetta.ChildAttribute(declared.AddExpr.UseLeft),
		gosetta.ChildAttribute(declared.AddExpr.UseRight)).EndRule().
		Rule[declared.MulExpr]().Compute(inferArithmetic,
		gosetta.ChildAttribute(declared.MulExpr.UseLeft),
		gosetta.ChildAttribute(declared.MulExpr.UseRight)).EndRule()
}

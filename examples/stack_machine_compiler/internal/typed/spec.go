//go:build gosetta

package typed

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/types"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec attaches a resolved type to each expression.
func Spec() *gosetta.AttrSpec {
	return gosetta.NewAttrPass(syntax.Spec()).Attribute[types.Type]("InferredType").
		Rule[syntax.IntLit]().Compute(inferLiteral, syntax.IntLit.UseValue).EndRule().
		Rule[syntax.TrueLit]().Use(types.Bool).EndRule().
		Rule[syntax.FalseLit]().Use(types.Bool).EndRule().
		Rule[syntax.AddExpr]().Compute(inferArithmetic, gosetta.ChildAttribute(syntax.AddExpr.UseLeft), gosetta.ChildAttribute(syntax.AddExpr.UseRight)).EndRule().
		Rule[syntax.SubExpr]().Compute(inferArithmetic, gosetta.ChildAttribute(syntax.SubExpr.UseLeft), gosetta.ChildAttribute(syntax.SubExpr.UseRight)).EndRule().
		Rule[syntax.EqExpr]().Compute(inferComparison, gosetta.ChildAttribute(syntax.EqExpr.UseLeft), gosetta.ChildAttribute(syntax.EqExpr.UseRight)).EndRule().
		Rule[syntax.LtExpr]().Compute(inferComparison, gosetta.ChildAttribute(syntax.LtExpr.UseLeft), gosetta.ChildAttribute(syntax.LtExpr.UseRight)).EndRule().
		Rule[syntax.AndExpr]().Compute(inferAnd, gosetta.ChildAttribute(syntax.AndExpr.UseLeft), gosetta.ChildAttribute(syntax.AndExpr.UseRight)).EndRule().
		Rule[syntax.NotExpr]().Compute(inferNot, gosetta.ChildAttribute(syntax.NotExpr.UseOperand)).EndRule()
}

func Stage() gosetta.Stage {
	return gosetta.Stage{Name: "typed", Package: "typed", Builder: Spec(), DependsOn: []string{"syntax"}, LeanEnums: true}
}

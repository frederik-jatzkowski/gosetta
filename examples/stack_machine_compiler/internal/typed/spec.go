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
		Rule[syntax.IntLit]().Compute(inferIntLit).EndRule().
		Rule[syntax.TrueLit]().Use(types.Bool).EndRule().
		Rule[syntax.FalseLit]().Use(types.Bool).EndRule().
		Rule[syntax.AddExpr]().Compute(inferAddExpr).EndRule().
		Rule[syntax.SubExpr]().Compute(inferSubExpr).EndRule().
		Rule[syntax.EqExpr]().Compute(inferEqExpr).EndRule().
		Rule[syntax.LtExpr]().Compute(inferLtExpr).EndRule().
		Rule[syntax.AndExpr]().Compute(inferAndExpr).EndRule().
		Rule[syntax.NotExpr]().Compute(inferNotExpr).EndRule()
}

func Stage() gosetta.Stage {
	return gosetta.Stage{Name: "typed", Package: "typed", Builder: Spec(), DependsOn: []string{"syntax"}, LeanEnums: true}
}

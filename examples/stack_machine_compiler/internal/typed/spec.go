//go:build gosetta

package typed

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/types"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec attaches a resolved type to each expression.
func Spec() *gosetta.AttrSpec {
	f := gosetta.NewAttrPassFactory[types.Type](syntax.Spec(), "InferredType")
	return f.Pass(
		f.For[syntax.IntLit]().ComputeResult(inferIntLit),
		f.For[syntax.TrueLit]().Use(types.Bool),
		f.For[syntax.FalseLit]().Use(types.Bool),
		f.For[syntax.AddExpr]().ComputeResult(inferAddExpr),
		f.For[syntax.SubExpr]().ComputeResult(inferSubExpr),
		f.For[syntax.EqExpr]().ComputeResult(inferEqExpr),
		f.For[syntax.LtExpr]().ComputeResult(inferLtExpr),
		f.For[syntax.AndExpr]().ComputeResult(inferAndExpr),
		f.For[syntax.NotExpr]().ComputeResult(inferNotExpr),
	)
}

func Stage() gosetta.Stage {
	return gosetta.Stage{Name: "typed", Package: "typed", Builder: Spec(), DependsOn: []string{"syntax"}, LeanEnums: true}
}

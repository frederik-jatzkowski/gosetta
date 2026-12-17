//go:build gosetta

package typed

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed/model"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/types"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec attaches a resolved type to each expression.
func Spec() *gosetta.AttrSpec {
	f := gosetta.NewAttrPassFactory[types.Type](syntax.Spec(), "InferredType")
	return f.Pass(
		f.For[syntax.IntLit]().ComputeResult(typedmodel.InferIntLit),
		f.For[syntax.TrueLit]().Use(types.Bool),
		f.For[syntax.FalseLit]().Use(types.Bool),
		f.For[syntax.AddExpr]().ComputeResult(typedmodel.InferAddExpr),
		f.For[syntax.SubExpr]().ComputeResult(typedmodel.InferSubExpr),
		f.For[syntax.EqExpr]().ComputeResult(typedmodel.InferEqExpr),
		f.For[syntax.LtExpr]().ComputeResult(typedmodel.InferLtExpr),
		f.For[syntax.AndExpr]().ComputeResult(typedmodel.InferAndExpr),
		f.For[syntax.NotExpr]().ComputeResult(typedmodel.InferNotExpr),
	)
}

func Stage() gosetta.Stage {
	return gosetta.Stage{Name: "typed", Package: "typed", Builder: Spec(), DependsOn: []string{"syntax"}}
}

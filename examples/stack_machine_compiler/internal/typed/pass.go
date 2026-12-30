//go:build gosetta

package typed

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/numbered"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/numbered/model"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed/model"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed/tree"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/types"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec attaches a resolved type to each expression.
func Spec() *gosetta.AttrSpec {
	f := gosetta.Attributes().PassFactory(typedtree.Spec(), numbered.Spec())
	return f.Pass(f.Indices(), f.Rules(
		f.For[numberedmodel.IntLit]().Compute(typedmodel.InferIntLit),
		f.For[numberedmodel.TrueLit]().Use(types.Bool),
		f.For[numberedmodel.FalseLit]().Use(types.Bool),
		f.For[numberedmodel.AddExpr]().Compute(typedmodel.InferAddExpr),
		f.For[numberedmodel.SubExpr]().Compute(typedmodel.InferSubExpr),
		f.For[numberedmodel.EqExpr]().Compute(typedmodel.InferEqExpr),
		f.For[numberedmodel.LtExpr]().Compute(typedmodel.InferLtExpr),
		f.For[numberedmodel.AndExpr]().Compute(typedmodel.InferAndExpr),
		f.For[numberedmodel.NotExpr]().Compute(typedmodel.InferNotExpr),
	))
}

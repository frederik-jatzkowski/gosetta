//go:build gosetta

package typed

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed/model"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed/tree"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/types"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec attaches a resolved type to each expression.
func Spec() *gosetta.AttrSpec {
	f := gosetta.Attributes().PassFactory(typedtree.Spec(), syntax.Spec())
	return f.Pass(f.Indices(), f.Rules(
		f.For[syntax.IntLit]().Compute(typedmodel.InferIntLit),
		f.For[syntax.TrueLit]().Use(types.Bool),
		f.For[syntax.FalseLit]().Use(types.Bool),
		f.For[syntax.AddExpr]().Compute(typedmodel.InferAddExpr),
		f.For[syntax.SubExpr]().Compute(typedmodel.InferSubExpr),
		f.For[syntax.EqExpr]().Compute(typedmodel.InferEqExpr),
		f.For[syntax.LtExpr]().Compute(typedmodel.InferLtExpr),
		f.For[syntax.AndExpr]().Compute(typedmodel.InferAndExpr),
		f.For[syntax.NotExpr]().Compute(typedmodel.InferNotExpr),
	))
}

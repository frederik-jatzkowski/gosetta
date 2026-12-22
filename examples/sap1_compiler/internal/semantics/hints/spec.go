//go:build gosetta

package hints

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/hints/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/hints/tree"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/resolved/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrSpec {
	f := gosetta.Attributes().PassFactory(hintstree.Spec(), resolved.Spec())
	return f.Pass(f.Indices(), f.Rules(
		f.For[resolvedmodel.IntLit]().Compute(hintsmodel.OfIntLit),
		f.For[resolvedmodel.OversizeIntLit]().Compute(hintsmodel.OfOversizeIntLit),
		f.For[resolvedmodel.Add]().Compute(hintsmodel.OfAdd),
		f.For[resolvedmodel.Sub]().Compute(hintsmodel.OfSub),
		f.For[resolvedmodel.TrueLit]().Compute(hintsmodel.OfTrueLit),
		f.For[resolvedmodel.FalseLit]().Compute(hintsmodel.OfFalseLit),
		f.For[resolvedmodel.Equal]().Compute(hintsmodel.OfEqual),
		f.For[resolvedmodel.NotEqual]().Compute(hintsmodel.OfNotEqual),
		f.For[resolvedmodel.Less]().Compute(hintsmodel.OfLess),
		f.For[resolvedmodel.AndBinary]().Compute(hintsmodel.OfAndBinary),
		f.For[resolvedmodel.Negate]().Compute(hintsmodel.OfNegate),
		f.For[resolvedmodel.Expression]().Compute(hintsmodel.OfExpression),
		f.For[resolvedmodel.AndBase]().Compute(hintsmodel.OfAndBase),
		f.For[resolvedmodel.CmpBase]().Compute(hintsmodel.OfCmpBase),
		f.For[resolvedmodel.AddBase]().Compute(hintsmodel.OfAddBase),
		f.For[resolvedmodel.UnaryBase]().Compute(hintsmodel.OfUnaryBase),
		f.For[resolvedmodel.Group]().Compute(hintsmodel.OfGroup),
		f.For[resolvedmodel.VarExpr]().Compute(hintsmodel.OfVarExpr),
	))
}

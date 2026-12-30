//go:build gosetta

package hints

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/hints/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/hints/tree"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/numbered"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/numbered/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrSpec {
	f := gosetta.Attributes().PassFactory(hintstree.Spec(), numbered.Spec())
	return f.Pass(f.Indices(), f.Rules(
		f.For[numberedmodel.IntLit]().Compute(hintsmodel.OfIntLit),
		f.For[numberedmodel.Add]().Compute(hintsmodel.OfAdd),
		f.For[numberedmodel.Sub]().Compute(hintsmodel.OfSub),
		f.For[numberedmodel.TrueLit]().Compute(hintsmodel.OfTrueLit),
		f.For[numberedmodel.FalseLit]().Compute(hintsmodel.OfFalseLit),
		f.For[numberedmodel.Equal]().Compute(hintsmodel.OfEqual),
		f.For[numberedmodel.NotEqual]().Compute(hintsmodel.OfNotEqual),
		f.For[numberedmodel.Less]().Compute(hintsmodel.OfLess),
		f.For[numberedmodel.AndBinary]().Compute(hintsmodel.OfAndBinary),
		f.For[numberedmodel.Negate]().Compute(hintsmodel.OfNegate),
		f.For[numberedmodel.Expression]().Compute(hintsmodel.OfExpression),
		f.For[numberedmodel.AndBase]().Compute(hintsmodel.OfAndBase),
		f.For[numberedmodel.CmpBase]().Compute(hintsmodel.OfCmpBase),
		f.For[numberedmodel.AddBase]().Compute(hintsmodel.OfAddBase),
		f.For[numberedmodel.UnaryBase]().Compute(hintsmodel.OfUnaryBase),
		f.For[numberedmodel.Group]().Compute(hintsmodel.OfGroup),
		f.For[numberedmodel.VarExpr]().Compute(hintsmodel.OfVarExpr),
	))
}

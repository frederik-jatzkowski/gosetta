//go:build gosetta

package hintstree

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/hints/hint"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/numbered/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/numbered/tree"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrTreeSpec[hint.Hint] {
	f := gosetta.Attributes().TreeFactory[hint.Hint]()
	return f.From(numberedtree.Spec(), "Hint",
		f.On[numberedmodel.IntLit](),
		f.On[numberedmodel.Add](),
		f.On[numberedmodel.Sub](),
		f.On[numberedmodel.TrueLit](),
		f.On[numberedmodel.FalseLit](),
		f.On[numberedmodel.Equal](),
		f.On[numberedmodel.NotEqual](),
		f.On[numberedmodel.Less](),
		f.On[numberedmodel.AndBinary](),
		f.On[numberedmodel.Negate](),
		f.On[numberedmodel.Expression](),
		f.On[numberedmodel.AndBase](),
		f.On[numberedmodel.CmpBase](),
		f.On[numberedmodel.AddBase](),
		f.On[numberedmodel.UnaryBase](),
		f.On[numberedmodel.Group](),
		f.On[numberedmodel.VarExpr](),
	)
}

//go:build gosetta

package hintstree

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/hints/hint"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/resolved/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/resolved/tree"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrTreeSpec[hint.Hint] {
	f := gosetta.Attributes().TreeFactory[hint.Hint]()
	return f.From(resolvedtree.Spec(), "Hint",
		f.On[resolvedmodel.IntLit](),
		f.On[resolvedmodel.OversizeIntLit](),
		f.On[resolvedmodel.Add](),
		f.On[resolvedmodel.Sub](),
		f.On[resolvedmodel.TrueLit](),
		f.On[resolvedmodel.FalseLit](),
		f.On[resolvedmodel.Equal](),
		f.On[resolvedmodel.NotEqual](),
		f.On[resolvedmodel.Less](),
		f.On[resolvedmodel.AndBinary](),
		f.On[resolvedmodel.Negate](),
		f.On[resolvedmodel.Expression](),
		f.On[resolvedmodel.AndBase](),
		f.On[resolvedmodel.CmpBase](),
		f.On[resolvedmodel.AddBase](),
		f.On[resolvedmodel.UnaryBase](),
		f.On[resolvedmodel.Group](),
		f.On[resolvedmodel.VarExpr](),
	)
}

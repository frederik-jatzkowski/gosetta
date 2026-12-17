//go:build gosetta

package resolved

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec describes the resolved pass.
func Spec() *gosetta.AttrSpec {
	bindings := gosetta.NewDefPassFactory(syntax.Spec()).Table(symbols.Spec(), "symbols")

	f := gosetta.NewAttrPassFactory[symbolsmodel.Key](syntax.Spec(), "DefKey")
	return f.Pass(
		f.For[syntax.LetStmt]().FromDeclaration(bindings),
		f.For[syntax.VarExpr]().FromReference(bindings, syntax.VarExpr.UseName),
	)
}

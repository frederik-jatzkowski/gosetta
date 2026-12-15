//go:build gosetta

package resolved

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec describes the resolved pass.
func Spec() *gosetta.AttrSpec {
	bindings := symbols.Spec().Table("symbols")

	return gosetta.NewAttrPass(syntax.Spec()).
		Attribute[symbols.Key]("DefKey").
		Rule[syntax.LetStmt]().FromDeclaration(bindings).EndRule().
		Rule[syntax.VarExpr]().FromReference(bindings, syntax.VarExpr.UseName).EndRule()
}

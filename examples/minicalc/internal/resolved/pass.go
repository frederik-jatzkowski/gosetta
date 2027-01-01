//go:build gosetta

package resolved

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved/tree"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec describes the resolved pass.
func Spec() *gosetta.AttrSpec {
	bindings := symbols.Spec()

	f := gosetta.Attributes().PassFactory(resolvedtree.Spec(), syntax.Spec())
	return f.Pass(f.Rules(
		f.For[syntax.LetStmt]().FromDeclaration(bindings),
		f.For[syntax.VarExpr]().FromReference(bindings, "variables", syntax.VarExpr.UseName),
	))
}

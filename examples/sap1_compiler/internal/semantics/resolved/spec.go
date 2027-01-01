//go:build gosetta

package resolved

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/frontend/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/resolved/tree"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/symbols"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrSpec {
	bindings := symbols.Spec()
	f := gosetta.Attributes().PassFactory(resolvedtree.Spec(), syntax.Spec())
	return f.Pass(f.Rules(
		f.For[syntax.LetStmt]().FromDeclaration(bindings),
		f.For[syntax.AssignStmt]().FromReference(bindings, "variables", syntax.AssignStmt.UseName),
		f.For[syntax.VarExpr]().FromReference(bindings, "variables", syntax.VarExpr.UseName),
	))
}

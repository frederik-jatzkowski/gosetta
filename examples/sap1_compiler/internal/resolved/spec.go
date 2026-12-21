//go:build gosetta

package resolved

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/resolved/tree"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/symbols"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrSpec {
	bindings := symbols.Spec()
	f := gosetta.Attributes().PassFactory(resolvedtree.Spec(), syntax.Spec())
	return f.Pass(f.Indices(), f.Rules(
		f.For[syntax.LetStmt]().FromDeclaration(bindings),
		f.For[syntax.AssignStmt]().FromReference(bindings, syntax.AssignStmt.UseName),
		f.For[syntax.VarExpr]().FromReference(bindings, syntax.VarExpr.UseName),
	))
}

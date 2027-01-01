//go:build gosetta

package symbols

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/frontend/syntax"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.DefSpec {
	f := gosetta.Passes().DefinitionFactory(syntax.Spec())
	return f.Pass(f.Namespace("variables",
		f.Declarations(
			f.Declare(syntax.LetStmt.UseName, f.VisibleAfter[syntax.LetStmt]()),
		),
		f.Scopes(
			f.IndependentScope[syntax.ProgramNode](),
			f.ShadowingScope[syntax.BlockNode](),
		),
	))
}

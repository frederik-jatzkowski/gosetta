//go:build gosetta

package symbols

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec defines program-scope declaration collection.
func Spec() *gosetta.DefSpec {
	f := gosetta.Passes().DefinitionFactory(syntax.Spec())
	return f.Pass(f.Namespace("variables",
		f.Declarations(
			f.Declare(syntax.HoistedStmt.UseName, f.VisibleIn[syntax.Block]()),
			f.Declare(syntax.LetStmt.UseName, f.VisibleAfter[syntax.MoreStatements]()),
		),
		f.Scopes(
			f.IndependentScope[syntax.ProgramNode](),
			f.ShadowingScope[syntax.Block](),
			f.IndependentScope[syntax.IsolatedBlock](),
		),
	))
}

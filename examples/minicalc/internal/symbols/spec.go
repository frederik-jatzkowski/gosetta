//go:build gosetta

package symbols

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec defines program-scope declaration collection.
func Spec() *gosetta.DefSpec {
	return gosetta.NewDefPass(syntax.Spec()).
		IndependentScope[syntax.ProgramNode]().
		Declare[syntax.LetStmt](syntax.LetStmt.UseName).
		VisibleAfter[syntax.LetStmt]().EndDeclare()
}

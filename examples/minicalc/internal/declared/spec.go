//go:build gosetta

package declared

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/types"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec describes the declared pass.
func Spec() *gosetta.AttrSpec {
	return gosetta.NewAttrPass(resolved.Spec()).
		Attribute[types.Type]("DeclaredType").
		Rule[resolved.LetStmt]().
		Compute(inferDeclaredType).
		IndexBy(resolved.LetStmt.UseDefKey).EndRule()
}

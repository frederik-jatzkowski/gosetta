//go:build gosetta

package declared

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/types"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec describes the declared pass.
func Spec() *gosetta.AttrSpec {
	f := gosetta.NewAttrPassFactory[types.Type](resolved.Spec(), "DeclaredType")
	return f.Pass(
		f.For[resolvedmodel.LetStmt]().ComputeResult(declaredmodel.InferDeclaredType).IndexBy(resolvedmodel.LetStmt.UseDefKey),
	)
}

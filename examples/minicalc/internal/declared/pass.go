//go:build gosetta

package declared

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared/tree"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved/model"

	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec describes the declared pass.
func Spec() *gosetta.AttrSpec {
	f := gosetta.Attributes().PassFactory(declaredtree.Spec(), resolved.Spec())
	return f.Pass(f.Indices(), f.Rules(
		f.For[resolvedmodel.LetStmt]().Compute(declaredmodel.InferDeclaredType).IndexBy(resolvedmodel.LetStmt.UseDefKey),
	))
}

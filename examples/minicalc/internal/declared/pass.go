//go:build gosetta

package declared

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared/tree"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/numbered"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/numbered/model"

	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec describes the declared pass.
func Spec() *gosetta.AttrSpec {
	f := gosetta.Attributes().PassFactory(declaredtree.Spec(), numbered.Spec())
	return f.Pass(f.Indices(), f.Rules(
		f.For[numberedmodel.LetStmt]().Compute(declaredmodel.InferDeclaredType).IndexBy(numberedmodel.LetStmt.UseDefKey),
	))
}

//go:build gosetta

package annotated

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated/tree"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/bindings"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/first"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrSpec {
	table := bindings.Spec()
	f := gosetta.Attributes().PassFactory(annotatedtree.Spec(), first.Spec())
	return f.Pass(f.Indices(), f.Rules(
		f.For[first.Declare]().FromDeclaration(table),
		f.For[first.Reference]().FromReference(table, first.Reference.UseName),
		f.For[first.Program]().Compute(annotatedmodel.CheckRebuilt),
	))
}

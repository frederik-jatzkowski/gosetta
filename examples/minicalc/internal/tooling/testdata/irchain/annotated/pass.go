//go:build gosetta

package annotated

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/bindings"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/bindings/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/first"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrSpec {
	table := gosetta.NewDefPassFactory(first.Spec()).Table(bindings.Spec(), "tooling/testdata/irchain/bindings")
	f := gosetta.NewAttrPassFactory[bindingsmodel.Key](first.Spec(), "Key")
	return f.Pass(
		f.For[first.Declare]().FromDeclaration(table),
		f.For[first.Reference]().FromReference(table, first.Reference.UseName),
		f.For[first.Program]().Compute(annotatedmodel.CheckRebuilt),
	)
}

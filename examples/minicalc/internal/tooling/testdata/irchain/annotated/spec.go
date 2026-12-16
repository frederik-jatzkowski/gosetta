//go:build gosetta

package annotated

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/bindings"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/first"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrSpec {
	table := bindings.Spec().Table("tooling/testdata/irchain/bindings")
	return gosetta.NewAttrPass(first.Spec()).Attribute[bindings.Key]("Key").
		Rule[first.Declare]().FromDeclaration(table).EndRule().
		Rule[first.Reference]().FromReference(table, first.Reference.UseName).EndRule().
		Rule[first.Program]().Compute(checkRebuilt).EndRule()
}

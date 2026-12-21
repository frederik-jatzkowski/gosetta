//go:build gosetta

package annotatedtree

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/bindings/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/first"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrTreeSpec[bindingsmodel.Key] {
	f := gosetta.Attributes().TreeFactory[bindingsmodel.Key]()
	return f.From(first.Spec(), "Key",
		f.On[first.Declare](),
		f.On[first.Reference](),
		f.On[first.Program](),
	)
}

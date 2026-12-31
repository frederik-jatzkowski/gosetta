//go:build gosetta

package markedtree

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/ir"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Tree() *gosetta.AttrTreeSpec[uint32] {
	f := gosetta.Attributes().TreeFactory[uint32]()
	return f.From(ir.Spec(), "Mark", f.On[ir.Constant](), f.On[ir.Item]())
}

// Marked is not called Spec, since main.go renders it into the parent package.
func Marked() *gosetta.AttrSpec {
	f := gosetta.Attributes().PassFactory(Tree(), ir.Spec())
	return f.Pass(f.Indices(), f.Rules(
		f.For[ir.Constant]().Use(1),
		f.For[ir.Item]().Use(2),
	))
}

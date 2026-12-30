//go:build gosetta

package numberedtree

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved/tree"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrTreeSpec[uint64] {
	f := gosetta.Attributes().TreeFactory[uint64]()
	return f.From(resolvedtree.Spec(), "Value", f.On[resolvedmodel.Number]())
}

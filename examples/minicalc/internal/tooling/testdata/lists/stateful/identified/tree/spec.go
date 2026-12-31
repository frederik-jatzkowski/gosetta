//go:build gosetta

package identifiedtree

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/slots/tree"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrTreeSpec[uint64] {
	f := gosetta.Attributes().TreeFactory[uint64]()
	return f.From(slotstree.Spec(), "ID", f.OnAll())
}

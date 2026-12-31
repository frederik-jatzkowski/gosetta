//go:build gosetta

package ticketstree

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved/tree"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrTreeSpec[string] {
	f := gosetta.Attributes().TreeFactory[string]()
	return f.From(resolvedtree.Spec(), "Ticket", f.On[resolvedmodel.Number]())
}

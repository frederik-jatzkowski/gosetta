//go:build gosetta

package uses

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/usegraph"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/uses/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.GraphProjectionSpec {
	f := gosetta.Graphs().ProjectionFactory(resolved.Spec(), usegraph.Spec())
	return f.Pass(
		f.VerticesFrom("Binding", usesmodel.Bindings),
		f.EdgesFrom("Reads", usesmodel.Reads),
		f.RootsFrom("Uses", usesmodel.Uses),
	)
}

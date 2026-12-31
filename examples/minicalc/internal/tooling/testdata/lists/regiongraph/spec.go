//go:build gosetta

package regiongraph

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/regiongraph/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec connects two vertex families whose keys have named scalar types.
func Spec() *gosetta.GraphIRSpec {
	f := gosetta.Graphs().IRFactory(build.Types())
	region := f.Vertex("Region", f.Field[regiongraphmodel.Name]("Name"))
	block := f.Vertex("Block", f.Field[regiongraphmodel.BlockID]("ID"), f.Field[int64]("Weight"))
	return f.Spec(
		f.Vertices(region, block),
		f.Edges(f.Edge("Contains", region, block), f.Edge("Successor", block, block)),
		f.Roots(f.RootSet("Entry", block)),
	)
}

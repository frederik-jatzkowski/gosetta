//go:build gosetta

package graph

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.GraphIRSpec {
	f := gosetta.Graphs().IRFactory(build.Types())
	point := f.Vertex("Point", f.Field[uint64]("ID"), f.Field[uint]("Kind"), f.Field[uint]("Slot"), f.Field[int64]("Value"))
	cell := f.Vertex("Cell", f.Field[uint64]("ID"), f.Field[uint]("Slot"), f.Field[int64]("Value"))
	return f.Spec(f.Vertices(point, cell), f.Edges(f.Edge("Successor", point, point)), f.Roots(f.RootSet("Entry", point)))
}

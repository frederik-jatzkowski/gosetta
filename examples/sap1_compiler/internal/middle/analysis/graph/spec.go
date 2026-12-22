//go:build gosetta

package graph

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.GraphIRSpec {
	f := gosetta.Graphs().IRFactory(build.Types())
	block := f.Vertex("Block", f.Field[uint64]("ID"))
	return f.Spec(f.Vertices(block), f.Edges(f.Edge("Successor", block, block)), f.Roots(f.RootSet("Entry", block)))
}

//go:build gosetta

package project

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/optimize/redundantstores/internal/graph"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/optimize/redundantstores/internal/project/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.GraphProjectionSpec {
	f := gosetta.Graphs().ProjectionFactory(machine.Spec(), graph.Spec())
	return f.Pass(
		f.VerticesFrom("Point", projectmodel.Points),
		f.VerticesFrom("Cell", projectmodel.Cells),
		f.EdgesFrom("Successor", projectmodel.Successors),
		f.RootsFrom("Entry", projectmodel.Entry),
	)
}

//go:build gosetta

package project

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/graph"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/project/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.GraphProjectionSpec {
	f := gosetta.Graphs().ProjectionFactory(ssa.Spec(), graph.Spec())
	return f.Pass(
		f.VerticesFrom("Block", projectmodel.Blocks),
		f.EdgesFrom("Successor", projectmodel.Successors),
		f.RootsFrom("Entry", projectmodel.Entry),
	)
}

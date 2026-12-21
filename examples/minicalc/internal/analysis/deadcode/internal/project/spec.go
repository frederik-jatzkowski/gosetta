//go:build gosetta

package project

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/project/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/optir"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec projects a resolved MiniCalc tree into a binding dependency graph.
func Spec() *gosetta.GraphProjectionSpec {
	f := gosetta.NewGraphProjectionPassFactory(optir.Spec(), defgraph.Spec())
	return f.Pass(
		f.VerticesFrom("Binding", projectmodel.Bindings),
		f.EdgesFrom("Reads", projectmodel.InitializerReads),
		f.RootsFrom("ResultUses", projectmodel.FinalUses),
	)
}

// Stage returns the projection stage.

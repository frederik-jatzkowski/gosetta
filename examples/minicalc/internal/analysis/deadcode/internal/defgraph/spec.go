//go:build gosetta

package defgraph

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec declares the MiniCalc binding dependency graph.
func Spec() *gosetta.GraphIRSpec {
	f := gosetta.NewGraphIRFactory()
	binding := f.Vertex("Binding", f.Field[symbolsmodel.Key]("DefKey"))

	return f.Spec(
		f.Vertices(binding),
		f.Edges(f.Edge("Reads", binding, binding)),
		f.Roots(f.RootSet("ResultUses", binding)),
	)
}

// Stage returns the graph schema stage.
func Stage() gosetta.Stage {
	return gosetta.Stage{
		Name:      "analysis/deadcode/internal/defgraph",
		Package:   "defgraph",
		Builder:   Spec(),
		DependsOn: []string{"symbols"},
	}
}

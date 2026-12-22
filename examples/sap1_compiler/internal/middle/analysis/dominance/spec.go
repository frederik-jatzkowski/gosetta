//go:build gosetta

package dominance

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/dominance/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/graph"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.GraphAnalysisSpec {
	return gosetta.Graphs().AnalysisFactory(graph.Spec()).Pass(dominancemodel.Compute)
}

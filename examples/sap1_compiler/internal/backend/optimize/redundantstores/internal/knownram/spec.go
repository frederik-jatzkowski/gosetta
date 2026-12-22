//go:build gosetta

package knownram

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/optimize/redundantstores/internal/graph"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/optimize/redundantstores/internal/knownram/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.GraphAnalysisSpec {
	return gosetta.Graphs().AnalysisFactory(graph.Spec()).Pass(knownrammodel.Compute)
}

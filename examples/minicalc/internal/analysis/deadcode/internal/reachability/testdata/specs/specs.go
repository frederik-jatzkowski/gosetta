//go:build gosetta

package specs

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/reachability/algorithm"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/reachability/check"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/reachability/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func ExplicitTypes() *gosetta.GraphAnalysisSpec {
	return gosetta.Graphs().AnalysisFactory(defgraph.Spec()).Pass[defgraph.Graph, reachabilitymodel.Entry](algorithm.Compute)
}

func InferredTypes() *gosetta.GraphAnalysisSpec {
	return gosetta.Graphs().AnalysisFactory(defgraph.Spec()).Pass(check.RootFacts)
}

func FromBool(bool) lean.List[reachabilitymodel.Entry] { return lean.List[reachabilitymodel.Entry]{} }

// want "analysis input"
func WrongInput() *gosetta.GraphAnalysisSpec {
	return gosetta.Graphs().AnalysisFactory(defgraph.Spec()).Pass(FromBool)
}

func Numbers(defgraph.Graph) lean.List[uint32] { return lean.List[uint32]{} }

// want "analysis entry"
func WrongEntry() *gosetta.GraphAnalysisSpec {
	return gosetta.Graphs().AnalysisFactory(defgraph.Spec()).Pass(Numbers)
}

//go:build gosetta

package reachability

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/reachability/algorithm"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.GraphAnalysisSpec {
	f := gosetta.NewGraphAnalysisPassFactory(defgraph.Spec())
	return f.Pass(algorithm.Compute)
}

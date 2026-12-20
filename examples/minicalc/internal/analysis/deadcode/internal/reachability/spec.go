//go:build gosetta

package reachability

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/reachability/algorithm"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.GraphAnalysisSpec {
	f := gosetta.NewGraphAnalysisPassFactory(defgraph.Spec(), defgraph.Stage().Name)
	return f.Pass(algorithm.Compute)
}

func Stage() gosetta.Stage {
	return gosetta.Stage{
		Name: "analysis/deadcode/internal/reachability", Package: "reachability",
		DependsOn: []string{defgraph.Stage().Name}, Builder: Spec(),
	}
}

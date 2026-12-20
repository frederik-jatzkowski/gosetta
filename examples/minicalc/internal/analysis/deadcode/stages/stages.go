//go:build gosetta

package stages

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/deadlet"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/project"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/reachability"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/structured"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// ProjectionStages returns the graph, projection, analysis, and their prerequisites.
func ProjectionStages() []gosetta.Stage {
	return append(structured.Stages(), defgraph.Stage(), project.Stage(), reachability.Stage())
}

func OptimizationStages() []gosetta.Stage {
	return append(ProjectionStages(), deadlet.Stage())
}

//go:build gosetta

package deadcode

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// GraphStage returns the schema stage for MiniCalc's binding dependency graph.
func GraphStage() gosetta.Stage { return defgraph.Stage() }

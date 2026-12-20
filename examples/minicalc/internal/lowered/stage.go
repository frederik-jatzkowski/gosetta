//go:build gosetta

package lowered

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/stages"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/ir"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Stages returns the lowering stage and its prerequisites.
func Stages() []gosetta.Stage {
	return append(stages.OptimizationStages(), ir.Stage(), gosetta.Stage{
		Name: "lowered", Package: "lowered",
		DependsOn: []string{"optir", "analysis/deadcode/internal/deadlet", "ir", "syntax"},
		Builder:   Spec(),
	})
}

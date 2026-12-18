//go:build gosetta

package deadcode

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/project"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// ProjectionStages returns the projection and its prerequisites.
func ProjectionStages() []gosetta.Stage {
	return append(inferred.Stages(), GraphStage(), project.Stage())
}

//go:build gosetta

package lowered

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/validation"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Stages returns the lowering stage and its prerequisites.
func Stages() []gosetta.Stage {
	return append(validation.Stages(), ir.Stage(), gosetta.Stage{
		Name: "lowered", Package: "lowered",
		DependsOn: []string{"inferred", "validation", "ir", "syntax"},
		Builder:   Spec(),
	})
}

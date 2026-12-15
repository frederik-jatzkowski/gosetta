//go:build gosetta

package validation

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Stages returns this pass and its prerequisites.
func Stages() []gosetta.Stage {
	return append(inferred.Stages(), gosetta.Stage{
		Name: "validation", Package: "validation", DependsOn: []string{"inferred", "syntax"},
		Builder: Spec(),
	})
}

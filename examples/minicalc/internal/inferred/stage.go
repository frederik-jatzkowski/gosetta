//go:build gosetta

package inferred

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Stages returns this pass and its prerequisites.
func Stages() []gosetta.Stage {
	return append(declared.Stages(), gosetta.Stage{
		Name: "inferred", Package: "inferred", DependsOn: []string{"declared", "syntax"},
		Builder: Spec(), LeanEnums: true,
	})
}

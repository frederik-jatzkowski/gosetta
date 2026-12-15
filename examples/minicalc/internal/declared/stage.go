//go:build gosetta

package declared

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Stages returns this pass and its prerequisites.
func Stages() []gosetta.Stage {
	return append(resolved.Stages(), gosetta.Stage{
		Name: "declared", Package: "declared", DependsOn: []string{"resolved", "syntax"},
		Builder: Spec(), LeanEnums: true,
	})
}

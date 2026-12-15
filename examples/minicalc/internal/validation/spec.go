//go:build gosetta

package validation

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec describes the validation pass.
func Spec() *gosetta.ValidationSpec {
	return gosetta.NewValidationPass(inferred.Spec()).
		On[inferred.LetStmt]().Check(checkInitializer)
}

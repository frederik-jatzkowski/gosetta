//go:build gosetta

package validation

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/validation/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec describes the validation pass.
func Spec() *gosetta.ValidationSpec {
	f := gosetta.NewValidationPassFactory[validationmodel.CompileError](inferred.Spec())
	return f.Pass(
		f.Check(validationmodel.CheckInitializer),
	)
}

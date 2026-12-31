//go:build gosetta

package validate

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/dominance"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssacheck/internal/validate/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.ValidationSpec {
	f := gosetta.Passes().ValidationFactory(ssa.Spec())
	return f.Pass(f.Check(validatemodel.CheckProgram, dominance.Spec()))
}

//go:build gosetta

package construct

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/construct/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/sites"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/sites/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[constructmodel.Context](sites.Spec(), ssa.Spec())
	return f.Pass(constructmodel.InitialContext,
		f.For[sitesmodel.Program]().Compute(constructmodel.LowerProgram),
	)
}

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
		f.For[sitesmodel.Block]().Call(constructmodel.Unreachable),
		f.For[sitesmodel.Let]().Call(constructmodel.Unreachable),
		f.For[sitesmodel.Assign]().Call(constructmodel.Unreachable),
		f.For[sitesmodel.Print]().Call(constructmodel.Unreachable),
		f.For[sitesmodel.If]().Call(constructmodel.Unreachable),
		f.For[sitesmodel.While]().Call(constructmodel.Unreachable),
		f.For[sitesmodel.Return]().Call(constructmodel.Unreachable),
		f.For[sitesmodel.Integer]().Call(constructmodel.Unreachable),
		f.For[sitesmodel.Boolean]().Call(constructmodel.Unreachable),
		f.For[sitesmodel.Reference]().Call(constructmodel.Unreachable),
		f.For[sitesmodel.Add]().Call(constructmodel.Unreachable),
		f.For[sitesmodel.Sub]().Call(constructmodel.Unreachable),
		f.For[sitesmodel.Equal]().Call(constructmodel.Unreachable),
		f.For[sitesmodel.NotEqual]().Call(constructmodel.Unreachable),
		f.For[sitesmodel.Less]().Call(constructmodel.Unreachable),
		f.For[sitesmodel.And]().Call(constructmodel.Unreachable),
		f.For[sitesmodel.Not]().Call(constructmodel.Unreachable),
	)
}

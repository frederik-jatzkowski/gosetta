//go:build gosetta

package sites

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/sites/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/sites/tree"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typedir"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.AttrSpec {
	f := gosetta.Attributes().PassFactory(sitestree.Spec(), typedir.Spec())
	return f.Pass(f.Indices(), f.Rules(
		f.For[typedir.Program]().Compute(sitesmodel.WidthProgram),
		f.For[typedir.Let]().Compute(sitesmodel.WidthLet),
		f.For[typedir.Assign]().Compute(sitesmodel.WidthAssign),
		f.For[typedir.Print]().Compute(sitesmodel.WidthPrint),
		f.For[typedir.If]().Compute(sitesmodel.WidthIf),
		f.For[typedir.While]().Compute(sitesmodel.WidthWhile),
		f.For[typedir.Return]().Use(1),
		f.For[typedir.Integer]().Use(1),
		f.For[typedir.Boolean]().Use(1),
		f.For[typedir.Reference]().Use(1),
		f.For[typedir.Add]().Compute(sitesmodel.WidthAdd),
		f.For[typedir.Sub]().Compute(sitesmodel.WidthSub),
		f.For[typedir.Equal]().Compute(sitesmodel.WidthEqual),
		f.For[typedir.NotEqual]().Compute(sitesmodel.WidthNotEqual),
		f.For[typedir.Less]().Compute(sitesmodel.WidthLess),
		f.For[typedir.And]().Compute(sitesmodel.WidthAnd),
		f.For[typedir.Not]().Compute(sitesmodel.WidthNot),
	))
}

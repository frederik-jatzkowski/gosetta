//go:build gosetta

package lowered

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/lowered/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/numbered"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/numbered/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[loweredmodel.Context](numbered.Spec(), ir.Spec())
	program, alias, fn := f.For[numberedmodel.ProgramNode](), f.For[numberedmodel.TypeDecl](), f.For[numberedmodel.FnDecl]()
	param, result := f.For[numberedmodel.ParamNode](), f.For[numberedmodel.ResultNode]()
	scalar, composite, item := f.For[numberedmodel.ScalarType](), f.For[numberedmodel.CompositeType](), f.For[numberedmodel.ItemNode]()
	let, branch, output, mark := f.For[numberedmodel.Let](), f.For[numberedmodel.If](), f.For[numberedmodel.Print](), f.For[numberedmodel.Mark]()
	initializer, alternative, label := f.For[numberedmodel.InitializerNode](), f.For[numberedmodel.AlternativeNode](), f.For[numberedmodel.LabelNode]()
	number, variable, tuple := f.For[numberedmodel.Number](), f.For[numberedmodel.Variable](), f.For[numberedmodel.Tuple]()
	cell, rest := f.For[numberedmodel.Cell](), f.For[numberedmodel.RestNode]()

	return f.Pass(loweredmodel.InitialContext,
		program.Build(ir.MakeModule, program.Child[lean.List[ir.Decl]](numberedmodel.ProgramNode.UseDecls)),
		alias.Build(ir.MakeAlias, alias.Field(numberedmodel.TypeDecl.UseName), alias.Child[ir.Type](numberedmodel.TypeDecl.UseType)),
		fn.Build(ir.MakeFunction, fn.Field(numberedmodel.FnDecl.UseName),
			fn.Child[lean.List[ir.Param]](numberedmodel.FnDecl.UseParams),
			fn.Child[lean.Option[ir.Type]](numberedmodel.FnDecl.UseResult),
			fn.Splice[ir.Op](numberedmodel.FnDecl.UseBody)),
		param.Build(ir.MakeParam, param.Field(numberedmodel.ParamNode.UseName), param.Child[ir.Type](numberedmodel.ParamNode.UseType)),
		result.Child[ir.Type](numberedmodel.ResultNode.UseType),

		scalar.Compute(loweredmodel.LowerScalar),
		composite.Build(ir.MakeComposite, composite.Child[lean.List[ir.Item], lean.List[numberedmodel.Item]](numberedmodel.CompositeType.UseItems)),
		item.Build(ir.MakeItem, item.Field(numberedmodel.ItemNode.UseName), item.Child[ir.Type](numberedmodel.ItemNode.UseType)),

		let.Sequence(let.Emit(loweredmodel.EmitDeclare),
			let.WithContext(let.Splice[ir.Op](numberedmodel.Let.UseInit), loweredmodel.EnterLet)),
		initializer.Call(loweredmodel.Assign, initializer.Child[ir.Value](numberedmodel.InitializerNode.UseValue)),
		branch.Sequence(branch.Emit(loweredmodel.EmitBranch),
			branch.Splice[ir.Op](numberedmodel.If.UseBody), branch.Splice[ir.Op](numberedmodel.If.UseElse)),
		alternative.Splice[ir.Op](numberedmodel.AlternativeNode.UseBody),
		output.Call(loweredmodel.Output, output.Child[lean.List[ir.Value]](numberedmodel.Print.UseValues)),
		mark.Call(loweredmodel.Labels, mark.Child[lean.List[string]](numberedmodel.Mark.UseLabels)),
		label.Field(numberedmodel.LabelNode.UseName),

		number.Compute(loweredmodel.LowerNumber),
		variable.Compute(loweredmodel.LowerVariable),
		tuple.Build(ir.MakeGroup, tuple.Child[lean.List[ir.Value]](numberedmodel.Tuple.UseValues)),
		cell.Build(ir.MakePair, cell.Child[ir.Value](numberedmodel.Cell.UseFirst), cell.Child[lean.Option[ir.Value]](numberedmodel.Cell.UseRest)),
		rest.Child[ir.Value](numberedmodel.RestNode.UseValue),
	)
}

//go:build gosetta

package lowered

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/lowered/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/resolved/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[loweredmodel.Context](resolved.Spec(), ir.Spec())
	program, alias, fn := f.For[resolvedmodel.ProgramNode](), f.For[resolvedmodel.TypeDecl](), f.For[resolvedmodel.FnDecl]()
	param, result := f.For[resolvedmodel.ParamNode](), f.For[resolvedmodel.ResultNode]()
	scalar, composite, item := f.For[resolvedmodel.ScalarType](), f.For[resolvedmodel.CompositeType](), f.For[resolvedmodel.ItemNode]()
	let, branch, output, mark := f.For[resolvedmodel.Let](), f.For[resolvedmodel.If](), f.For[resolvedmodel.Print](), f.For[resolvedmodel.Mark]()
	initializer, alternative, label := f.For[resolvedmodel.InitializerNode](), f.For[resolvedmodel.AlternativeNode](), f.For[resolvedmodel.LabelNode]()
	number, variable, tuple := f.For[resolvedmodel.Number](), f.For[resolvedmodel.Variable](), f.For[resolvedmodel.Tuple]()
	cell, rest := f.For[resolvedmodel.Cell](), f.For[resolvedmodel.RestNode]()

	return f.Pass(loweredmodel.InitialContext,
		program.Build(ir.MakeModule, program.Child[lean.List[ir.Decl]](resolvedmodel.ProgramNode.UseDecls)),
		alias.Build(ir.MakeAlias, alias.Field(resolvedmodel.TypeDecl.UseName), alias.Child[ir.Type](resolvedmodel.TypeDecl.UseType)),
		fn.Build(ir.MakeFunction, fn.Field(resolvedmodel.FnDecl.UseName),
			fn.Child[lean.List[ir.Param]](resolvedmodel.FnDecl.UseParams),
			fn.Child[lean.Option[ir.Type]](resolvedmodel.FnDecl.UseResult),
			fn.Splice[ir.Op](resolvedmodel.FnDecl.UseBody)),
		param.Build(ir.MakeParam, param.Field(resolvedmodel.ParamNode.UseName), param.Child[ir.Type](resolvedmodel.ParamNode.UseType)),
		result.Child[ir.Type](resolvedmodel.ResultNode.UseType),

		scalar.Compute(loweredmodel.LowerScalar),
		composite.Build(ir.MakeComposite, composite.Child[lean.List[ir.Item], lean.List[resolvedmodel.Item]](resolvedmodel.CompositeType.UseItems)),
		item.Build(ir.MakeItem, item.Field(resolvedmodel.ItemNode.UseName), item.Child[ir.Type](resolvedmodel.ItemNode.UseType)),

		let.Sequence(let.Emit(loweredmodel.EmitDeclare),
			let.WithContext(let.Splice[ir.Op](resolvedmodel.Let.UseInit), loweredmodel.EnterLet)),
		initializer.Call(loweredmodel.Assign, initializer.Child[ir.Value](resolvedmodel.InitializerNode.UseValue)),
		branch.Sequence(branch.Emit(loweredmodel.EmitBranch),
			branch.Splice[ir.Op](resolvedmodel.If.UseBody), branch.Splice[ir.Op](resolvedmodel.If.UseElse)),
		alternative.Splice[ir.Op](resolvedmodel.AlternativeNode.UseBody),
		output.Call(loweredmodel.Output, output.Child[lean.List[ir.Value]](resolvedmodel.Print.UseValues)),
		mark.Call(loweredmodel.Labels, mark.Child[lean.List[string]](resolvedmodel.Mark.UseLabels)),
		label.Field(resolvedmodel.LabelNode.UseName),

		number.Compute(loweredmodel.LowerNumber),
		variable.Compute(loweredmodel.LowerVariable),
		tuple.Build(ir.MakeGroup, tuple.Child[lean.List[ir.Value]](resolvedmodel.Tuple.UseValues)),
		cell.Build(ir.MakePair, cell.Child[ir.Value](resolvedmodel.Cell.UseFirst), cell.Child[lean.Option[ir.Value]](resolvedmodel.Cell.UseRest)),
		rest.Child[ir.Value](resolvedmodel.RestNode.UseValue),
		f.For[resolvedmodel.CommaSeparator]().Sequence[ir.Op](),
		f.For[resolvedmodel.SemicolonSeparator]().Sequence[ir.Op](),
	)
}

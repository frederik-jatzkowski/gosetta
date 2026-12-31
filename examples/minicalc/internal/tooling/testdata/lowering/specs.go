//go:build gosetta

package lowering

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/desugar/core"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/desugar/mapping"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/desugar/surface"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/second"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/lowered/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/numbered"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/numbered/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Desugaring() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[int64](surface.BlockGrammar(), core.Schema())
	group, unless := f.For[surface.Group](), f.For[surface.Unless]()
	block, pair := f.For[surface.Block](), f.For[surface.Pair]()
	item := f.For[surface.Item]()
	return f.Pass(mapping.InitialContext,
		group.WithContext(group.Child[core.Expr](surface.Group.UseInner), mapping.EnterGroup),
		unless.Build(mapping.MakeUnless,
			unless.Child[core.Expr](surface.Unless.UseCondition),
			unless.WithContext(unless.Child[core.Expr](surface.Unless.UseBody), mapping.EnterUnless),
		),
		f.For[surface.Literal]().Compute(mapping.LowerValue),
		block.Build(core.MakeBlock, block.Sequence(block.WithContext(block.Child[lean.List[core.Expr]](surface.Block.UseItems), mapping.EnterBlock))),
		item.Sequence(item.Emit(mapping.EmitItem)),
		pair.Sequence(
			pair.WithContext(pair.Child[lean.List[core.Expr]](surface.Pair.UseLeft), mapping.EnterPair),
			pair.Child[lean.List[core.Expr]](surface.Pair.UseRight),
		),
	)
}

// want "Group"
func ConflictingResult() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[int64](surface.Grammar(), core.Schema())
	literal := f.For[surface.Literal]()
	return f.Pass(mapping.InitialContext,
		literal.Build(mapping.MakeValue, literal.Field(surface.Literal.UseText)),
		f.For[surface.Group]().Compute(mapping.ReturningScalar),
		f.For[surface.Unless]().Child[core.Expr](surface.Unless.UseBody),
	)
}

// want "missing lowering rule"
func MissingRule() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[int64](surface.Grammar(), core.Schema())
	literal, group := f.For[surface.Literal](), f.For[surface.Group]()
	value := literal.Build(mapping.MakeValue, literal.Field(surface.Literal.UseText))
	forward := group.Child[core.Expr](surface.Group.UseInner)
	return f.Pass(mapping.InitialContext, value, forward)
}

// want "duplicate lowering rule"
func DuplicateRule() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[int64](surface.Grammar(), core.Schema())
	literal, group := f.For[surface.Literal](), f.For[surface.Group]()
	value := literal.Build(mapping.MakeValue, literal.Field(surface.Literal.UseText))
	forward := group.Child[core.Expr](surface.Group.UseInner)
	return f.Pass(mapping.InitialContext, value, forward, value)
}

// want "already has a context override"
func DuplicateContext() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[int64](surface.Grammar(), core.Schema())
	literal, group := f.For[surface.Literal](), f.For[surface.Group]()
	value := literal.Build(mapping.MakeValue, literal.Field(surface.Literal.UseText))
	forward := group.Child[core.Expr](surface.Group.UseInner)
	unless := f.For[surface.Unless]()
	return f.Pass(mapping.InitialContext, value, forward,
		unless.WithContext(unless.WithContext(unless.Child[core.Expr](surface.Unless.UseBody), mapping.EnterUnless), mapping.EnterUnless))
}

// want "string"
func BuildSignature() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[int64](surface.Grammar(), core.Schema())
	literal, group := f.For[surface.Literal](), f.For[surface.Group]()
	value := literal.Build(mapping.MakeValue, literal.Field(surface.Literal.UseText))
	forward := group.Child[core.Expr](surface.Group.UseInner)
	unless := f.For[surface.Unless]()
	return f.Pass(mapping.InitialContext, value, forward,
		unless.Build(mapping.WrongBuildSignature, unless.Child[core.Expr](surface.Unless.UseCondition), unless.Child[core.Expr](surface.Unless.UseBody)))
}

// want "missing lowering rule for ProgramNode"
func UnreachedRoot() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[loweredmodel.Context](numbered.Spec(), ir.Spec())
	return f.Pass(loweredmodel.InitialContext, f.For[numberedmodel.ScalarType]().Compute(loweredmodel.LowerScalar))
}

// want "missing lowering rule for TypeDecl, reached through ProgramNode.Decls"
func UnreachedList() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[loweredmodel.Context](numbered.Spec(), ir.Spec())
	program := f.For[numberedmodel.ProgramNode]()
	module := program.Build(ir.MakeModule, program.Child[lean.List[ir.Decl]](numberedmodel.ProgramNode.UseDecls))
	return f.Pass(loweredmodel.InitialContext, module)
}

// want "missing lowering rule for ResultNode, reached through FnDecl.Result"
func UnreachedOptional() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[loweredmodel.Context](numbered.Spec(), ir.Spec())
	program := f.For[numberedmodel.ProgramNode]()
	module := program.Build(ir.MakeModule, program.Child[lean.List[ir.Decl]](numberedmodel.ProgramNode.UseDecls))
	alias, fn := f.For[numberedmodel.TypeDecl](), f.For[numberedmodel.FnDecl]()
	return f.Pass(loweredmodel.InitialContext, module,
		alias.Build(ir.MakeAlias, alias.Field(numberedmodel.TypeDecl.UseName), alias.Call(loweredmodel.LowerScalar)),
		fn.Child[lean.Option[ir.Type]](numberedmodel.FnDecl.UseResult))
}

// want "unused lowering rule for ScalarType: no Child or Splice reaches it"
func UnusedRule() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[loweredmodel.Context](numbered.Spec(), ir.Spec())
	program := f.For[numberedmodel.ProgramNode]()
	return f.Pass(loweredmodel.InitialContext, program.Compute(EmptyModule), f.For[numberedmodel.ScalarType]().Compute(loweredmodel.LowerScalar))
}

func EmptyModule(loweredmodel.Context, numberedmodel.ProgramNode) lean.Result[ir.Module, build.Diagnostics] {
	return lean.Ok[ir.Module, build.Diagnostics](ir.MakeModule(lean.List[ir.Decl]{}))
}

func RuleOrder() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[int64](surface.UnusedSortGrammar(), core.Schema())
	literal := f.For[surface.Literal]()
	value := literal.Build(mapping.MakeValue, literal.Field(surface.Literal.UseText))
	group := f.For[surface.Group]().Child[core.Expr](surface.Group.UseInner)
	unless := f.For[surface.Unless]().Child[core.Expr](surface.Unless.UseBody)
	return f.Pass(mapping.InitialContext, value, group, unless)
}

func OtherRuleOrder() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[int64](surface.UnusedSortGrammar(), core.Schema())
	literal := f.For[surface.Literal]()
	value := literal.Build(mapping.MakeValue, literal.Field(surface.Literal.UseText))
	group := f.For[surface.Group]().Child[core.Expr](surface.Group.UseInner)
	unless := f.For[surface.Unless]().Child[core.Expr](surface.Unless.UseBody)
	return f.Pass(mapping.InitialContext, unless, group, value)
}

func InitialRecordContext(annotatedmodel.Program) struct{} { return struct{}{} }

// want "string"
func IncompatibleListResult() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[struct{}](annotated.Spec(), second.Spec())
	program, declaration, reference := f.For[annotatedmodel.Program](), f.For[annotatedmodel.Declare](), f.For[annotatedmodel.Reference]()
	return f.Pass(InitialRecordContext,
		program.Build(second.MakeProgram, program.Child[lean.List[string]](annotatedmodel.Program.UseEntries)),
		declaration.Field(annotatedmodel.Declare.UseName),
		reference.Field(annotatedmodel.Reference.UseName),
	)
}

func NestedBuildAndCall() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[int64](surface.Grammar(), core.Schema())
	literal, group, unless := f.For[surface.Literal](), f.For[surface.Group](), f.For[surface.Unless]()
	return f.Pass(mapping.InitialContext,
		literal.Build(core.MakeNot,
			literal.Build(core.MakeValue, literal.Call(mapping.LiteralWithDependencies,
				literal.TableValue(symbols.Spec()),
				literal.IndexValue(declared.Spec()),
				literal.Field(surface.Literal.UseText),
			)),
		),
		group.Child[core.Expr](surface.Group.UseInner),
		unless.Child[core.Expr](surface.Unless.UseBody),
	)
}

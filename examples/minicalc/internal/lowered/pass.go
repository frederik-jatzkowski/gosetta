//go:build gosetta

package lowered

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred/model"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/ir"
	loweredmodel "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/lowered/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec maps the validated MiniCalc tree into stack IR.
func Spec() *gosetta.LowerSpec {
	f := gosetta.NewLowerPassFactory[loweredmodel.Context, loweredmodel.CompileError](inferred.Spec(), ir.Spec())
	programNode := f.For[inferredmodel.ProgramNode]()
	emptyStatements := f.For[inferredmodel.EmptyStatements]()
	moreStatements := f.For[inferredmodel.MoreStatements]()
	letStmt := f.For[inferredmodel.LetStmt]()
	intLit := f.For[inferredmodel.IntLit]()
	varExpr := f.For[inferredmodel.VarExpr]()
	addExpr := f.For[inferredmodel.AddExpr]()
	mulExpr := f.For[inferredmodel.MulExpr]()
	groupExpr := f.For[inferredmodel.GroupExpr]()
	return f.Pass(
		programNode.Build(ir.MakeProgram, programNode.Sequence(
			programNode.Child[lean.List[ir.Op]](inferredmodel.ProgramNode.UseStatements),
			programNode.Child[lean.List[ir.Op]](inferredmodel.ProgramNode.UseFinal),
			programNode.Emit(loweredmodel.EmitHalt),
		)),
		emptyStatements.Sequence[ir.Op](),
		moreStatements.Sequence(
			moreStatements.Child[lean.List[ir.Op]](inferredmodel.MoreStatements.UseHead),
			moreStatements.Child[lean.List[ir.Op]](inferredmodel.MoreStatements.UseTail),
		),
		letStmt.Sequence(letStmt.Child[lean.List[ir.Op]](inferredmodel.LetStmt.UseInit), letStmt.Emit(loweredmodel.StoreSlot)),
		intLit.Sequence(intLit.Emit(loweredmodel.EmitPush)),
		varExpr.Sequence(varExpr.Emit(loweredmodel.LoadSlot)),
		addExpr.Sequence(
			addExpr.Child[lean.List[ir.Op]](inferredmodel.AddExpr.UseLeft),
			addExpr.Child[lean.List[ir.Op]](inferredmodel.AddExpr.UseRight),
			addExpr.Emit(loweredmodel.EmitAdd),
		),
		mulExpr.Sequence(
			mulExpr.Child[lean.List[ir.Op]](inferredmodel.MulExpr.UseLeft),
			mulExpr.Child[lean.List[ir.Op]](inferredmodel.MulExpr.UseRight),
			mulExpr.Emit(loweredmodel.EmitMul),
		),
		groupExpr.Child[lean.List[ir.Op]](inferredmodel.GroupExpr.UseInner),
	)
}

//go:build gosetta

package lowered

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/ir"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec maps the validated MiniCalc tree into stack IR.
func Spec() *gosetta.LowerSpec {
	f := gosetta.NewLowerPassFactory[Context, CompileError](inferred.Spec(), ir.Spec())
	programNode := f.For[inferred.ProgramNode]()
	emptyStatements := f.For[inferred.EmptyStatements]()
	moreStatements := f.For[inferred.MoreStatements]()
	letStmt := f.For[inferred.LetStmt]()
	intLit := f.For[inferred.IntLit]()
	varExpr := f.For[inferred.VarExpr]()
	addExpr := f.For[inferred.AddExpr]()
	mulExpr := f.For[inferred.MulExpr]()
	groupExpr := f.For[inferred.GroupExpr]()
	return f.Pass(
		programNode.Build(ir.MakeProgram, programNode.Sequence(
			programNode.Child[lean.List[ir.Op]](inferred.ProgramNode.UseStatements),
			programNode.Child[lean.List[ir.Op]](inferred.ProgramNode.UseFinal),
			programNode.Emit(emitHalt),
		)),
		emptyStatements.Sequence[ir.Op](),
		moreStatements.Sequence(
			moreStatements.Child[lean.List[ir.Op]](inferred.MoreStatements.UseHead),
			moreStatements.Child[lean.List[ir.Op]](inferred.MoreStatements.UseTail),
		),
		letStmt.Sequence(letStmt.Child[lean.List[ir.Op]](inferred.LetStmt.UseInit), letStmt.Emit(storeSlot)),
		intLit.Sequence(intLit.Emit(emitPush)),
		varExpr.Sequence(varExpr.Emit(loadSlot)),
		addExpr.Sequence(
			addExpr.Child[lean.List[ir.Op]](inferred.AddExpr.UseLeft),
			addExpr.Child[lean.List[ir.Op]](inferred.AddExpr.UseRight),
			addExpr.Emit(emitAdd),
		),
		mulExpr.Sequence(
			mulExpr.Child[lean.List[ir.Op]](inferred.MulExpr.UseLeft),
			mulExpr.Child[lean.List[ir.Op]](inferred.MulExpr.UseRight),
			mulExpr.Emit(emitMul),
		),
		groupExpr.Child[lean.List[ir.Op]](inferred.GroupExpr.UseInner),
	)
}

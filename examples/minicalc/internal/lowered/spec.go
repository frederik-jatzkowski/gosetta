//go:build gosetta

package lowered

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/ir"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec maps the validated MiniCalc tree into stack IR.
func Spec() *gosetta.LowerSpec {
	return gosetta.NewLowerPass[struct{}](inferred.Spec(), ir.Spec()).
		Rule[inferred.ProgramNode]().Build(ir.MakeProgram).Sequence().
		Child(inferred.ProgramNode.UseStatements).
		Child(inferred.ProgramNode.UseFinal).
		Emit(emitHalt).
		EndSequence().EndBuild().
		EndRule().
		Rule[inferred.EmptyStatements]().
		Sequence().EndSequence().
		EndRule().
		Rule[inferred.MoreStatements]().
		Sequence().
		Child(inferred.MoreStatements.UseHead).
		Child(inferred.MoreStatements.UseTail).
		EndSequence().
		EndRule().
		Rule[inferred.LetStmt]().
		Sequence().
		Child(inferred.LetStmt.UseInit).
		Emit(storeSlot).
		EndSequence().
		EndRule().
		Rule[inferred.IntLit]().
		Sequence().
		Emit(emitPush).
		EndSequence().
		EndRule().
		Rule[inferred.VarExpr]().
		Sequence().
		Emit(loadSlot).
		EndSequence().
		EndRule().
		Rule[inferred.AddExpr]().
		Sequence().
		Child(inferred.AddExpr.UseLeft).
		Child(inferred.AddExpr.UseRight).
		Emit(emitAdd).
		EndSequence().
		EndRule().
		Rule[inferred.MulExpr]().
		Sequence().
		Child(inferred.MulExpr.UseLeft).
		Child(inferred.MulExpr.UseRight).
		Emit(emitMul).
		EndSequence().
		EndRule().
		Rule[inferred.GroupExpr]().
		Return(gosetta.LoweredChild(inferred.GroupExpr.UseInner)).
		EndRule()
}

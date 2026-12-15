//go:build gosetta

package lowered

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/ir"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec maps the validated MiniCalc tree into stack IR.
func Spec() *gosetta.LowerSpec {
	return gosetta.NewLowerPass(inferred.Spec(), ir.Spec()).
		On[inferred.ProgramNode]().
		Sequence().
		Child(inferred.ProgramNode.UseStatements).
		Child(inferred.ProgramNode.UseFinal).
		Emit(ir.MakeHalt).
		EndSequence().
		Build(ir.MakeProgram).
		EndRule().
		On[inferred.EmptyStatements]().
		Sequence().EndSequence().
		EndRule().
		On[inferred.MoreStatements]().
		Sequence().
		Child(inferred.MoreStatements.UseHead).
		Child(inferred.MoreStatements.UseTail).
		EndSequence().
		EndRule().
		On[inferred.LetStmt]().
		Sequence().
		Child(inferred.LetStmt.UseInit).
		Emit(storeSlot, gosetta.Field(inferred.LetStmt.UseDefKey)).
		EndSequence().
		EndRule().
		On[inferred.IntLit]().
		Sequence().
		Emit(ir.MakePush, gosetta.Field(inferred.IntLit.UseValue)).
		EndSequence().
		EndRule().
		On[inferred.VarExpr]().
		Sequence().
		Emit(loadSlot, gosetta.Field(inferred.VarExpr.UseDefKey)).
		EndSequence().
		EndRule().
		On[inferred.AddExpr]().
		Sequence().
		Child(inferred.AddExpr.UseLeft).
		Child(inferred.AddExpr.UseRight).
		Emit(ir.MakeAdd).
		EndSequence().
		EndRule().
		On[inferred.MulExpr]().
		Sequence().
		Child(inferred.MulExpr.UseLeft).
		Child(inferred.MulExpr.UseRight).
		Emit(ir.MakeMul).
		EndSequence().
		EndRule().
		On[inferred.GroupExpr]().
		Return(gosetta.LoweredChild(inferred.GroupExpr.UseInner)).
		EndRule()
}

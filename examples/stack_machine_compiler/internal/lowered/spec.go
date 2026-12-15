//go:build gosetta

package lowered

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec emits binary operands right before left for the VM's pop order.
func Spec() *gosetta.LowerSpec {
	return gosetta.NewLowerPass[struct{}](typed.Spec(), ir.Spec()).
		Rule[typed.ProgramNode]().Build(ir.MakeProgram).Sequence().Child(typed.ProgramNode.UseExpression).Emit(emitHalt).EndSequence().EndBuild().EndRule().
		Rule[typed.IntLit]().Sequence().Emit(emitU8).EndSequence().EndRule().
		Rule[typed.TrueLit]().Sequence().Emit(emitTrue).EndSequence().EndRule().
		Rule[typed.FalseLit]().Sequence().Emit(emitFalse).EndSequence().EndRule().
		Rule[typed.AddExpr]().Sequence().Child(typed.AddExpr.UseRight).Child(typed.AddExpr.UseLeft).Emit(emitAdd).EndSequence().EndRule().
		Rule[typed.SubExpr]().Sequence().Child(typed.SubExpr.UseRight).Child(typed.SubExpr.UseLeft).Emit(emitSub).EndSequence().EndRule().
		Rule[typed.EqExpr]().Sequence().Child(typed.EqExpr.UseRight).Child(typed.EqExpr.UseLeft).Emit(emitEq).EndSequence().EndRule().
		Rule[typed.LtExpr]().Sequence().Child(typed.LtExpr.UseRight).Child(typed.LtExpr.UseLeft).Emit(emitLt).EndSequence().EndRule().
		Rule[typed.AndExpr]().Sequence().Child(typed.AndExpr.UseRight).Child(typed.AndExpr.UseLeft).Emit(emitAnd).EndSequence().EndRule().
		Rule[typed.NotExpr]().Sequence().Child(typed.NotExpr.UseOperand).Emit(emitNot).EndSequence().EndRule()
}

func Stage() gosetta.Stage {
	return gosetta.Stage{Name: "lowered", Package: "lowered", Builder: Spec(), DependsOn: []string{"typed", "ir", "syntax"}}
}

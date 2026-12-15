//go:build gosetta

package lowered

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec emits binary operands right before left for the VM's pop order.
func Spec() *gosetta.LowerSpec {
	return gosetta.NewLowerPass(typed.Spec(), ir.Spec()).
		Rule[typed.ProgramNode]().Sequence().Child(typed.ProgramNode.UseExpression).Emit(ir.MakeHalt).EndSequence().Build(ir.MakeProgram).EndRule().
		Rule[typed.IntLit]().Sequence().Emit(pushU8, gosetta.Field(typed.IntLit.UseValue)).EndSequence().EndRule().
		Rule[typed.TrueLit]().Sequence().Emit(pushTrue).EndSequence().EndRule().
		Rule[typed.FalseLit]().Sequence().Emit(pushFalse).EndSequence().EndRule().
		Rule[typed.AddExpr]().Sequence().Child(typed.AddExpr.UseRight).Child(typed.AddExpr.UseLeft).Emit(ir.MakeAdd).EndSequence().EndRule().
		Rule[typed.SubExpr]().Sequence().Child(typed.SubExpr.UseRight).Child(typed.SubExpr.UseLeft).Emit(ir.MakeSub).EndSequence().EndRule().
		Rule[typed.EqExpr]().Sequence().Child(typed.EqExpr.UseRight).Child(typed.EqExpr.UseLeft).Emit(ir.MakeEq).EndSequence().EndRule().
		Rule[typed.LtExpr]().Sequence().Child(typed.LtExpr.UseRight).Child(typed.LtExpr.UseLeft).Emit(ir.MakeLt).EndSequence().EndRule().
		Rule[typed.AndExpr]().Sequence().Child(typed.AndExpr.UseRight).Child(typed.AndExpr.UseLeft).Emit(ir.MakeAnd).EndSequence().EndRule().
		Rule[typed.NotExpr]().Sequence().Child(typed.NotExpr.UseOperand).Emit(ir.MakeNot).EndSequence().EndRule()
}

func Stage() gosetta.Stage {
	return gosetta.Stage{Name: "lowered", Package: "lowered", Builder: Spec(), DependsOn: []string{"typed", "ir", "syntax"}}
}

//go:build gosetta

package lowered

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Spec emits binary operands right before left for the VM's pop order.
func Spec() *gosetta.LowerSpec {
	f := gosetta.NewLowerPassFactory[Context, CompileError](typed.Spec(), ir.Spec())
	programNode := f.For[typed.ProgramNode]()
	intLit := f.For[typed.IntLit]()
	trueLit := f.For[typed.TrueLit]()
	falseLit := f.For[typed.FalseLit]()
	addExpr := f.For[typed.AddExpr]()
	subExpr := f.For[typed.SubExpr]()
	eqExpr := f.For[typed.EqExpr]()
	ltExpr := f.For[typed.LtExpr]()
	andExpr := f.For[typed.AndExpr]()
	notExpr := f.For[typed.NotExpr]()
	return f.Pass(
		programNode.Build(ir.MakeProgram, programNode.Sequence(
			programNode.Child[lean.List[ir.Op]](typed.ProgramNode.UseExpression),
			programNode.Emit(emitHalt),
		)),
		intLit.Sequence(intLit.Emit(emitU8)),
		trueLit.Sequence(trueLit.Emit(emitTrue)),
		falseLit.Sequence(falseLit.Emit(emitFalse)),
		addExpr.Sequence(
			addExpr.Child[lean.List[ir.Op]](typed.AddExpr.UseRight),
			addExpr.Child[lean.List[ir.Op]](typed.AddExpr.UseLeft),
			addExpr.Emit(emitAdd),
		),
		subExpr.Sequence(
			subExpr.Child[lean.List[ir.Op]](typed.SubExpr.UseRight),
			subExpr.Child[lean.List[ir.Op]](typed.SubExpr.UseLeft),
			subExpr.Emit(emitSub),
		),
		eqExpr.Sequence(
			eqExpr.Child[lean.List[ir.Op]](typed.EqExpr.UseRight),
			eqExpr.Child[lean.List[ir.Op]](typed.EqExpr.UseLeft),
			eqExpr.Emit(emitEq),
		),
		ltExpr.Sequence(
			ltExpr.Child[lean.List[ir.Op]](typed.LtExpr.UseRight),
			ltExpr.Child[lean.List[ir.Op]](typed.LtExpr.UseLeft),
			ltExpr.Emit(emitLt),
		),
		andExpr.Sequence(
			andExpr.Child[lean.List[ir.Op]](typed.AndExpr.UseRight),
			andExpr.Child[lean.List[ir.Op]](typed.AndExpr.UseLeft),
			andExpr.Emit(emitAnd),
		),
		notExpr.Sequence(notExpr.Child[lean.List[ir.Op]](typed.NotExpr.UseOperand), notExpr.Emit(emitNot)),
	)
}

func Stage() gosetta.Stage {
	return gosetta.Stage{Name: "lowered", Package: "lowered", Builder: Spec(), DependsOn: []string{"typed", "ir", "syntax"}}
}
